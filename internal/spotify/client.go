package spotify

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	authorizeURL        = "https://accounts.spotify.com/authorize"
	tokenURL            = "https://accounts.spotify.com/api/token"
	currentlyPlayingURL = "https://api.spotify.com/v1/me/player/currently-playing"
	profileURL          = "https://api.spotify.com/v1/me"
	scope               = "user-read-currently-playing"

	requestTimeout   = 10 * time.Second
	maximumRedirects = 3
	maximumJSONBytes = 1 << 20
	// A 300 px cover is about 30 kB and Spotify's largest about 300 kB
	maximumCoverBytes = 2 << 20

	// longestPause keeps a nonsensical Retry-After from silencing the display for good.
	longestPause = 24 * time.Hour

	// preferredCoverWidth suits both the panel's 128 px record and the dashboard.
	preferredCoverWidth = 300
)

// statusError is an answer from Spotify that is not the one asked for.
type statusError struct {
	request string
	status  int
	// reason is the error code of the accounts service, such as invalid_grant.
	reason     string
	retryAfter time.Duration
}

func (e *statusError) Error() string {
	return fmt.Sprintf("%s: Spotify answered %d %s", e.request, e.status, e.reason)
}

type tokens struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
}

// playback is what an account is listening to. The cover URL is empty for a track without album art.
type playback struct {
	title, artist, album string
	coverURL             string
	isPlaying            bool
}

// client speaks to Spotify. It holds no state of its own.
type client struct {
	credentials Credentials
	http        *http.Client
}

func newClient(credentials Credentials, transport http.RoundTripper) *client {
	return &client{credentials, &http.Client{
		Transport: transport,
		Timeout:   requestTimeout,
		CheckRedirect: func(request *http.Request, via []*http.Request) error {
			if request.URL.Scheme != "https" {
				return errors.New("redirected away from https")
			}
			if len(via) > maximumRedirects {
				return errors.New("redirected too often")
			}
			return nil
		},
	}}
}

func (c *client) authorizeURL(state string) string {
	return authorizeURL + "?" + url.Values{
		"response_type": {"code"},
		"client_id":     {c.credentials.ClientID},
		"scope":         {scope},
		"redirect_uri":  {c.credentials.RedirectURI},
		"state":         {state},
	}.Encode()
}

func (c *client) exchangeCode(ctx context.Context, code string) (tokens, error) {
	return c.requestTokens(ctx, "exchange the login code", url.Values{
		"grant_type":   {"authorization_code"},
		"code":         {code},
		"redirect_uri": {c.credentials.RedirectURI},
	})
}

func (c *client) refreshAccess(ctx context.Context, refreshToken string) (tokens, error) {
	return c.requestTokens(ctx, "refresh the access token", url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
	})
}

func (c *client) requestTokens(ctx context.Context, what string, grant url.Values) (tokens, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, tokenURL, strings.NewReader(grant.Encode()))
	if err != nil {
		return tokens{}, err
	}
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.SetBasicAuth(c.credentials.ClientID, c.credentials.ClientSecret)

	var granted tokens
	if _, err := c.getJSON(what, request, &granted); err != nil {
		return tokens{}, err
	}
	if granted.AccessToken == "" {
		return tokens{}, fmt.Errorf("%s: the answer holds no access token", what)
	}
	return granted, nil
}

// currentlyPlaying returns nil when no track is playing. A podcast episode counts as none: Spotify only
// describes episodes to apps that ask for them.
func (c *client) currentlyPlaying(ctx context.Context, accessToken string) (*playback, error) {
	var answer struct {
		IsPlaying bool `json:"is_playing"`
		Item      *struct {
			Type    string `json:"type"`
			Name    string `json:"name"`
			Artists []struct {
				Name string `json:"name"`
			} `json:"artists"`
			Album struct {
				Name   string       `json:"name"`
				Images []coverImage `json:"images"`
			} `json:"album"`
		} `json:"item"`
	}
	status, err := c.getWithToken(ctx, "ask what is playing", currentlyPlayingURL, accessToken, &answer)
	if err != nil {
		return nil, err
	}
	// 204 is Spotify's answer when nothing is playing
	if status == http.StatusNoContent || answer.Item == nil || answer.Item.Type != "track" {
		return nil, nil
	}

	artists := make([]string, len(answer.Item.Artists))
	for index, artist := range answer.Item.Artists {
		artists[index] = artist.Name
	}
	return &playback{
		title:     answer.Item.Name,
		artist:    strings.Join(artists, ", "),
		album:     answer.Item.Album.Name,
		coverURL:  chooseCover(answer.Item.Album.Images),
		isPlaying: answer.IsPlaying,
	}, nil
}

func (c *client) accountName(ctx context.Context, accessToken string) (string, error) {
	var profile struct {
		ID          string `json:"id"`
		DisplayName string `json:"display_name"`
	}
	if _, err := c.getWithToken(ctx, "ask for the account's name", profileURL, accessToken, &profile); err != nil {
		return "", err
	}
	// An account that never chose a display name only has its ID
	if profile.DisplayName != "" {
		return profile.DisplayName, nil
	}
	if profile.ID == "" {
		return "", errors.New("ask for the account's name: the answer holds none")
	}
	return profile.ID, nil
}

func (c *client) cover(ctx context.Context, address string) ([]byte, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	_, content, err := c.do("fetch the album cover", request, maximumCoverBytes)
	return content, err
}

func (c *client) getWithToken(ctx context.Context, what, address, accessToken string, answer any) (int, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return 0, err
	}
	request.Header.Set("Authorization", "Bearer "+accessToken)
	return c.getJSON(what, request, answer)
}

// getJSON decodes the answer to a request. With status 204 there is nothing to decode.
func (c *client) getJSON(what string, request *http.Request, answer any) (status int, err error) {
	status, content, err := c.do(what, request, maximumJSONBytes)
	if err != nil || status == http.StatusNoContent {
		return status, err
	}
	if err := json.Unmarshal(content, answer); err != nil {
		return status, fmt.Errorf("%s: the answer makes no sense: %w", what, err)
	}
	return status, nil
}

func (c *client) do(what string, request *http.Request, maximumBytes int64) (status int, content []byte, err error) {
	response, err := c.http.Do(request)
	if err != nil {
		// A connection the Wi-Fi has dropped silently would otherwise be used again for minutes
		c.http.CloseIdleConnections()
		return 0, nil, fmt.Errorf("%s: %w", what, err)
	}
	defer response.Body.Close()

	content, err = io.ReadAll(io.LimitReader(response.Body, maximumBytes+1))
	if err != nil {
		c.http.CloseIdleConnections()
		return 0, nil, fmt.Errorf("%s: %w", what, err)
	}
	if response.StatusCode != http.StatusOK && response.StatusCode != http.StatusNoContent {
		return 0, nil, &statusError{
			request:    what,
			status:     response.StatusCode,
			reason:     accountsError(content),
			retryAfter: parseRetryAfter(response.Header.Get("Retry-After")),
		}
	}
	if int64(len(content)) > maximumBytes {
		return 0, nil, fmt.Errorf("%s: the answer is larger than %d bytes", what, maximumBytes)
	}
	return response.StatusCode, content, nil
}

// accountsError returns the error code in an answer of the accounts service, and "" for any other answer.
func accountsError(content []byte) string {
	var answer struct {
		Error string `json:"error"`
	}
	if json.Unmarshal(content, &answer) != nil {
		return ""
	}
	return answer.Error
}

func parseRetryAfter(header string) time.Duration {
	seconds, err := strconv.Atoi(header)
	if err != nil || seconds < 0 {
		return 0
	}
	return time.Duration(min(seconds, int(longestPause/time.Second))) * time.Second
}

type coverImage struct {
	URL string `json:"url"`
	// Width is 0 when Spotify does not know it.
	Width int `json:"width"`
}

// chooseCover returns the address of the image nearest the preferred width, or "" when there is none.
func chooseCover(images []coverImage) string {
	best, bestDistance := "", 0
	for _, image := range images {
		if !strings.HasPrefix(image.URL, "https://") {
			continue
		}
		distance := max(image.Width-preferredCoverWidth, preferredCoverWidth-image.Width)
		if best == "" || distance < bestDistance {
			best, bestDistance = image.URL, distance
		}
	}
	return best
}
