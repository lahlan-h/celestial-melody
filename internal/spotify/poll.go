package spotify

import (
	"context"
	"errors"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const (
	playingInterval = 3 * time.Second
	// Spotify counts requests against a quota it does not publish, so a silent account is asked less often.
	idleInterval = 6 * time.Second

	firstRetry   = 3 * time.Second
	longestRetry = time.Minute

	// One missed poll is Wi-Fi or Spotify dropping out for a moment; this many in a row is worth saying.
	missesBeforeTrouble = 3

	// knownFor is how long the last known track counts without an answer from Spotify. After that nobody can
	// say that it still plays, and it must not hold the display.
	knownFor = 10 * time.Minute
)

const (
	unreachableMessage    = "Can't reach Spotify. The display will keep trying."
	loginRefusedMessage   = "Spotify isn't accepting this display's login. Unlink Spotify, then link it again."
	accountRefusedMessage = "Spotify won't let the display see what this account plays. Whoever set up the display " +
		"may need to add the account to its Spotify app."
	appRefusedMessage = "Spotify doesn't recognise this display's app. Whoever set up the display needs to correct " +
		"its Spotify details."
	slowDownMessage = "Spotify has asked the display to wait. It will try again by itself."
)

// errSuperseded says that the login a request was made for is no longer the current one.
var errSuperseded = errors.New("the login has been replaced or forgotten")

// login is one link to an account, with what is known of it. Only Run's goroutine reads and writes the
// access token and the retry times; the rest is guarded by Service.mu.
type login struct {
	refreshToken string
	// saved is false while the card does not hold this refresh token.
	saved   bool
	account string
	playing *playback
	// answeredAt is when Spotify last said what is playing.
	answeredAt time.Time
	// art is the last cover fetched. It may belong to an earlier track.
	art     *art
	misses  int
	trouble string

	accessToken    string
	expires        time.Time
	accountRetryAt time.Time

	failedCoverURL string
	coverFailures  int
	coverRetryAt   time.Time
}

// accept takes over a new access token.
func (l *login) accept(granted tokens) {
	l.accessToken = granted.AccessToken
	l.expires = time.Now().Add(time.Duration(granted.ExpiresIn) * time.Second)
}

func (l *login) published() published {
	result := published{view: View{Account: l.account, Error: l.trouble}}
	if result.view.Error == "" && !l.saved {
		result.view.Error = notSavedMessage
	}
	if l.playing == nil {
		return result
	}

	result.view.Playing = &Playing{
		Title: l.playing.title, Artist: l.playing.artist, Album: l.playing.album, IsPlaying: l.playing.isPlaying,
	}
	// A local file never has a cover, and a record without one is nothing to take the display over with
	if l.playing.coverURL == "" {
		return result
	}
	result.track = &scene.Track{Title: l.playing.title, Artist: l.playing.artist, Playing: l.playing.isPlaying}
	if l.art != nil && l.art.url == l.playing.coverURL {
		result.track.Cover = l.art.cover
		result.cover = l.art.jpeg
	}
	return result
}

// Run follows what the linked account plays until the context ends. Nothing is requested while the
// display is not linked, or while the demo is on.
func (s *Service) Run(ctx context.Context) {
	// While Spotify has asked for a pause, not even a new login may cut it short
	var pausedUntil time.Time

	for ctx.Err() == nil {
		var next <-chan time.Time
		if login := s.loginToPoll(); login != nil {
			wait := time.Until(pausedUntil)
			if wait <= 0 {
				var pause time.Duration
				wait, pause = s.poll(ctx, login)
				pausedUntil = time.Now().Add(pause)
			}
			next = time.After(min(wait, s.forgetOldTrack(login)))
		}

		select {
		case <-ctx.Done():
		case <-s.wake:
		case <-next:
		}
	}
}

// forgetOldTrack drops a track that Spotify has not confirmed for too long. It returns how long to wait before
// asking again.
func (s *Service) forgetOldTrack(login *login) (wait time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if login.playing == nil {
		return knownFor
	}
	if left := time.Until(login.answeredAt.Add(knownFor)); left > 0 {
		return left
	}
	login.playing = nil
	if s.login == login {
		s.publish()
	}
	return knownFor
}

func (s *Service) loginToPoll() *login {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.demo || !s.credentials.complete() {
		return nil
	}
	return s.login
}

// poll asks once what is playing. It returns how long to wait before the next poll, and how much of that
// Spotify insists on.
func (s *Service) poll(ctx context.Context, login *login) (wait, pause time.Duration) {
	var playing *playback
	err := s.withAccessToken(ctx, login, func(accessToken string) (err error) {
		playing, err = s.client.currentlyPlaying(ctx, accessToken)
		return err
	})
	if err != nil {
		return s.missed(ctx, login, err)
	}

	art := s.fetchCover(ctx, login, playing)

	s.mu.Lock()
	login.playing, login.answeredAt = playing, time.Now()
	if art != nil {
		login.art = art
	}
	login.misses, login.trouble = 0, ""
	if s.login == login {
		s.publish()
	}
	s.mu.Unlock()

	wait = idleInterval
	if playing != nil && playing.isPlaying {
		wait = playingInterval
	}
	pause = s.fetchAccountName(ctx, login)
	return max(wait, pause), pause
}

// missed notes a poll that failed. What was last known stays on show for a while: see forgetOldTrack.
func (s *Service) missed(ctx context.Context, login *login, err error) (wait, pause time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if ctx.Err() != nil || s.login != login {
		return 0, 0
	}

	trouble := describe(err)
	login.misses++
	wait = max(retryDelay(login.misses), trouble.pause)
	if trouble.isLasting {
		wait = max(wait, longestRetry)
	}

	if login.misses == 1 {
		s.log.Printf("Spotify did not say what is playing: %v", err)
	}
	if (trouble.isLasting || login.misses >= missesBeforeTrouble) && login.trouble != trouble.message {
		s.log.Printf("the dashboard now says %q: %v", trouble.message, err)
		login.trouble = trouble.message
		s.publish()
	}
	return wait, trouble.pause
}

// trouble is a failed poll in terms of what to do and what to say about it.
type trouble struct {
	message string
	// isLasting is true when the next few polls cannot be expected to go any better.
	isLasting bool
	// pause is how long Spotify asked to be left alone.
	pause time.Duration
}

func describe(err error) trouble {
	var refused *statusError
	if !errors.As(err, &refused) {
		return trouble{message: unreachableMessage}
	}
	switch {
	case refused.status == 429:
		return trouble{slowDownMessage, refused.retryAfter >= longestRetry, refused.retryAfter}
	case refused.reason == "invalid_client":
		return trouble{message: appRefusedMessage, isLasting: true}
	case refused.status == 403:
		return trouble{message: accountRefusedMessage, isLasting: true}
	case refused.status == 401:
		return trouble{message: loginRefusedMessage}
	}
	return trouble{message: unreachableMessage}
}

func retryDelay(failures int) time.Duration {
	delay := firstRetry
	for range failures - 1 {
		delay = min(delay*2, longestRetry)
		if delay == longestRetry {
			break
		}
	}
	return delay
}

// withAccessToken makes a request with a valid access token. A token Spotify turns down early is replaced
// once.
func (s *Service) withAccessToken(ctx context.Context, login *login, request func(accessToken string) error) error {
	wasRefreshed := false
	if login.accessToken == "" || !time.Now().Before(login.expires) {
		if err := s.refresh(ctx, login); err != nil {
			return err
		}
		wasRefreshed = true
	}

	err := request(login.accessToken)
	var refused *statusError
	if wasRefreshed || !errors.As(err, &refused) || refused.status != 401 {
		return err
	}
	if err := s.refresh(ctx, login); err != nil {
		return err
	}
	return request(login.accessToken)
}

// refresh fetches a new access token, and forgets the login when Spotify says it is over.
func (s *Service) refresh(ctx context.Context, login *login) error {
	granted, err := s.client.refreshAccess(ctx, login.refreshToken)

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.login != login {
		return errSuperseded
	}

	var refused *statusError
	// A 400 may also mean that the display's own credentials are wrong, which linking again would not mend
	if errors.As(err, &refused) && refused.status == 400 && refused.reason != "invalid_client" {
		s.log.Printf("Spotify ended the login, so it is forgotten: %v", err)
		if err := s.file.writeEnded(); err != nil {
			s.log.Printf("the ended Spotify login is still on the card: %v", err)
		}
		s.login, s.notice = nil, loginEndedMessage
		s.publish()
		return errSuperseded
	}
	if err != nil {
		return err
	}

	login.accept(granted)
	// Spotify only sends a refresh token when it has replaced the old one
	if granted.RefreshToken != "" && granted.RefreshToken != login.refreshToken {
		login.refreshToken, login.saved = granted.RefreshToken, false
	}
	if !login.saved {
		s.save(login)
		s.publish()
	}
	return nil
}

// fetchCover returns the art of what is playing when it is not the art already held, and nil when there is
// nothing new. A cover that cannot be had leaves the track without one, and is tried again ever later.
func (s *Service) fetchCover(ctx context.Context, login *login, playing *playback) *art {
	if playing == nil || playing.coverURL == "" || (login.art != nil && login.art.url == playing.coverURL) {
		return nil
	}
	if playing.coverURL != login.failedCoverURL {
		login.failedCoverURL, login.coverFailures, login.coverRetryAt = "", 0, time.Time{}
	}
	if time.Now().Before(login.coverRetryAt) {
		return nil
	}

	jpeg, err := s.client.cover(ctx, playing.coverURL)
	var decoded *scene.Cover
	if err == nil {
		decoded, err = decodeCover(jpeg)
	}
	if err != nil {
		if login.coverFailures == 0 && ctx.Err() == nil {
			s.log.Printf("the album cover is missing: %v", err)
		}
		login.failedCoverURL = playing.coverURL
		login.coverFailures++
		login.coverRetryAt = time.Now().Add(retryDelay(login.coverFailures))
		return nil
	}
	return &art{url: playing.coverURL, jpeg: jpeg, cover: decoded}
}

// fetchAccountName learns whose account it is, once for each login. The music matters more, so a failure
// is only logged and tried again later. It returns how long Spotify asked to be left alone.
func (s *Service) fetchAccountName(ctx context.Context, login *login) (pause time.Duration) {
	if login.account != "" || time.Now().Before(login.accountRetryAt) {
		return 0
	}

	var name string
	err := s.withAccessToken(ctx, login, func(accessToken string) (err error) {
		name, err = s.client.accountName(ctx, accessToken)
		return err
	})
	if err != nil {
		if ctx.Err() == nil && !errors.Is(err, errSuperseded) {
			s.log.Printf("the name of the Spotify account is not known: %v", err)
		}
		login.accountRetryAt = time.Now().Add(longestRetry)
		return describe(err).pause
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	login.account = name
	if s.login == login {
		s.publish()
	}
	return 0
}
