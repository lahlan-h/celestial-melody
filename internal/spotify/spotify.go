// Package spotify links the display to an account and keeps up with what that account is playing.
//
// One goroutine (Service.Run) does all the polling. What it learns is published as immutable values
// behind an atomic pointer, so the render loop and the dashboard read it without waiting for anything.
package spotify

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"path/filepath"
	"regexp"
	"sync"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// loginLifetime is how long a phone has to approve the display after asking for the login page.
const loginLifetime = 10 * time.Minute

const (
	loginEndedMessage = "Spotify's permission for this display has ended. It lasts six months, or until access is " +
		"removed in the Spotify account. Link Spotify again."
	notSavedMessage = "Spotify is linked, but the display couldn't save the link. It will need linking again after a restart."
)

// These errors, unlike most in Go, are sentences: the dashboard shows them to the owner as they are.
var (
	ErrNotConfigured = errors.New("Spotify isn't set up on this display.")
	ErrDeviceOrigin  = errors.New("Open the display by its IP address to link Spotify.")
	ErrLoginState    = errors.New("This Spotify login wasn't started by the display, or it took too long. Try again.")
	ErrUnlinkFailed  = errors.New("Spotify couldn't be unlinked, because the display can't change what it has saved.")
)

// homeNetworkOrigin is the relay page's own rule (docs/spotify-callback), so that a login it would
// refuse to pass on is refused before the owner has gone through it.
var homeNetworkOrigin = regexp.MustCompile(
	`^http://(localhost|127\.0\.0\.1|10\.\d+\.\d+\.\d+|192\.168\.\d+\.\d+|172\.(1[6-9]|2\d|3[01])\.\d+\.\d+)(:\d+)?$`)

// Credentials identify the display's own app at Spotify.
type Credentials struct {
	ClientID, ClientSecret string
	// RedirectURI is the address of the HTTPS relay page, exactly as registered with Spotify.
	RedirectURI string
}

// CredentialsFromEnvironment reads the credentials with a function such as os.Getenv.
func CredentialsFromEnvironment(getenv func(string) string) Credentials {
	return Credentials{
		ClientID:     getenv("SPOTIFY_CLIENT_ID"),
		ClientSecret: getenv("SPOTIFY_CLIENT_SECRET"),
		RedirectURI:  getenv("SPOTIFY_REDIRECT_URI"),
	}
}

func (credentials Credentials) complete() bool {
	return credentials.ClientID != "" && credentials.ClientSecret != "" && credentials.RedirectURI != ""
}

// Config is everything the service is told at start.
type Config struct {
	// Credentials may be incomplete: Spotify is then "not configured", which is a state and not an error.
	Credentials Credentials
	// DataDirectory is where the refresh token is kept.
	DataDirectory string
	// Transport carries every request. Nil means http.DefaultTransport.
	Transport http.RoundTripper
	Log       *log.Logger
}

// View is what GET /api/spotify answers.
type View struct {
	Configured bool     `json:"configured"`
	Linked     bool     `json:"linked"`
	Account    string   `json:"account"`
	Error      string   `json:"error"`
	Playing    *Playing `json:"playing"`
}

// Playing is the track the dashboard names.
type Playing struct {
	Title     string `json:"title"`
	Artist    string `json:"artist"`
	Album     string `json:"album"`
	IsPlaying bool   `json:"is_playing"`
}

// published is one consistent answer to every reader. It is never changed, only replaced.
type published struct {
	view  View
	track *scene.Track
	cover []byte
}

type pendingLogin struct {
	state   string
	expires time.Time
}

// Service links the display to a Spotify account and follows what it plays.
type Service struct {
	credentials Credentials
	client      *client
	file        tokenFile
	log         *log.Logger

	// wake interrupts the wait between two polls when a login, an unlink or the demo changes what to do.
	wake   chan struct{}
	latest atomic.Pointer[published]

	// mu guards what follows. It is never held during a request.
	mu      sync.Mutex
	pending *pendingLogin
	// login is nil while the display is not linked. Comparing the pointer tells whether an answer from
	// Spotify still belongs to the login that is current.
	login *login
	// notice explains why there is no login any more.
	notice string
	demo   bool
}

// New reads the saved login. It always succeeds: a token file that cannot be used means "not linked".
func New(config Config) *Service {
	service := &Service{
		credentials: config.Credentials,
		client:      newClient(config.Credentials, config.Transport),
		file:        tokenFile{path: filepath.Join(config.DataDirectory, FileName)},
		log:         config.Log,
		wake:        make(chan struct{}, 1),
	}

	refreshToken, hasEnded, err := service.file.read()
	if err != nil {
		service.log.Printf("the saved Spotify login is unusable, so Spotify needs linking again: %v", err)
	}
	if refreshToken != "" {
		// Without an access token the first poll begins by fetching one
		service.login = &login{refreshToken: refreshToken, saved: true}
	}
	if hasEnded {
		service.notice = loginEndedMessage
	}
	service.publish()
	return service
}

// Track returns what the panel shows as playing, or nil. It never blocks, so the render loop may call
// it, and the pointer stays the same for as long as nothing about the track changes.
func (s *Service) Track() *scene.Track { return s.latest.Load().track }

// View returns what the dashboard shows. It never blocks.
func (s *Service) View() View { return s.latest.Load().view }

// Cover returns the current track's cover as a JPEG, or nil when there is none. The bytes must not be
// changed.
func (s *Service) Cover() []byte { return s.latest.Load().cover }

// LoginURL starts a login and returns the Spotify page that asks for approval. The device origin is the
// address the phone comes back to, such as http://192.168.1.20.
func (s *Service) LoginURL(deviceOrigin string) (string, error) {
	if !s.credentials.complete() {
		return "", ErrNotConfigured
	}
	if !homeNetworkOrigin.MatchString(deviceOrigin) {
		return "", ErrDeviceOrigin
	}

	// The relay page reads deviceOrigin from the state to find its way back to this display
	state, err := json.Marshal(struct {
		DeviceOrigin string `json:"deviceOrigin"`
		Nonce        string `json:"nonce"`
	}{deviceOrigin, rand.Text()})
	if err != nil {
		return "", err
	}

	s.mu.Lock()
	s.pending = &pendingLogin{state: string(state), expires: time.Now().Add(loginLifetime)}
	s.mu.Unlock()
	return s.client.authorizeURL(string(state)), nil
}

// Complete finishes the login that LoginURL started, with the code Spotify sent back.
func (s *Service) Complete(ctx context.Context, code, state string) error {
	if !s.takePending(state) {
		return ErrLoginState
	}

	granted, err := s.client.exchangeCode(ctx, code)
	if err != nil {
		return fmt.Errorf("complete the Spotify login: %w", err)
	}
	if granted.RefreshToken == "" {
		return errors.New("complete the Spotify login: Spotify sent no refresh token")
	}

	fresh := &login{refreshToken: granted.RefreshToken}
	fresh.accept(granted)

	s.mu.Lock()
	defer s.mu.Unlock()
	s.login = fresh
	s.notice = ""
	s.save(fresh)
	s.publish()
	s.wakeUp()
	return nil
}

// takePending reports whether the state is that of the login under way, which it then uses up. A wrong
// state leaves the login alone, because the callback is open to anyone on the network.
func (s *Service) takePending(state string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.pending == nil || subtle.ConstantTimeCompare([]byte(state), []byte(s.pending.state)) != 1 {
		return false
	}
	inTime := time.Now().Before(s.pending.expires)
	s.pending = nil
	return inTime
}

// Unlink forgets the login, on the card first: if that fails the display stays linked, because the login
// would be back after the next restart. It also ends the demo.
func (s *Service) Unlink() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := s.file.remove(); err != nil {
		s.log.Printf("Spotify was not unlinked: %v", err)
		return ErrUnlinkFailed
	}
	s.pending, s.login, s.notice, s.demo = nil, nil, "", false
	s.publish()
	s.wakeUp()
	return nil
}

// save writes the login's refresh token to the card. A failure does not end the login: it works until the
// next restart, the dashboard says so, and the next refresh tries again. The caller holds mu.
func (s *Service) save(login *login) {
	err := s.file.write(login.refreshToken)
	if err != nil {
		s.log.Printf("the Spotify login was not saved: %v", err)
	}
	login.saved = err == nil
}

func (s *Service) wakeUp() {
	select {
	case s.wake <- struct{}{}:
	default:
	}
}

// publish makes the current state what readers see. The caller holds mu, or is New.
func (s *Service) publish() {
	var next published
	switch {
	case s.demo:
		next = demoPublished()
	case s.login != nil:
		next = s.login.published()
	default:
		next.view.Error = s.notice
	}
	next.view.Configured = s.demo || s.credentials.complete()
	next.view.Linked = next.view.Configured && (s.demo || s.login != nil)

	previous := s.latest.Load()
	if previous != nil && previous.track != nil && next.track != nil && *previous.track == *next.track {
		next.track = previous.track
	}
	s.latest.Store(&next)
}
