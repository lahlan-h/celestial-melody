package weather

import (
	"context"
	"errors"
	"log"
	"math/rand/v2"
	"path/filepath"
	"sync"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const (
	refreshInterval = 20 * time.Minute

	// After a failure the wait starts at firstRetry and doubles. It stays short while the network is what
	// is missing, so that the weather is soon there once the Wi-Fi is.
	firstRetry       = 30 * time.Second
	longestRetry     = 5 * time.Minute
	longestRetryBusy = refreshInterval

	// minimumGap keeps any run of changes of place under the 10,000 calls a day the service allows.
	minimumGap = 10 * time.Second

	// jitter spreads the devices of the world: each wait is up to a tenth shorter or longer.
	jitter = 0.1
)

// Config is what the service needs. All of it is required.
type Config struct {
	// Directory is the data directory the forecast is cached in.
	Directory string
	Client    *Client
	// Now is the wall clock. It may be wrong, and may jump, until the network has set it.
	Now func() time.Time
	Log *log.Logger
}

// Service keeps the forecast for the chosen place up to date and answers from what it last knew.
// Its methods may be called from any goroutine except the render loop, since they take a lock.
type Service struct {
	config    Config
	cachePath string
	// changed wakes Run when the place has been changed.
	changed chan struct{}

	mutex sync.Mutex
	place *Place
	// forecast is for forecastPlace, which may be a place that is no longer the chosen one.
	forecast      *forecast
	forecastPlace Place
	// receivedAt times the forecast by the clock that never jumps. Zero for one read from the card, whose
	// age only the wall clock knows.
	receivedAt time.Time
	// failure is why the last refresh failed, nil once one has succeeded.
	failure  error
	failures int
	// notBefore is when the next request is due, and lastRequest when the last was made.
	notBefore   time.Time
	lastRequest time.Time
	// abandon cancels the request that is under way.
	abandon context.CancelFunc
	// unsaved is true while the cache cannot be written, so that the log says so once.
	unsaved bool
}

// NewService reads the cached forecast. It fetches nothing: SetPlace says for where, and Run does it.
func NewService(config Config) *Service {
	service := &Service{
		config:    config,
		cachePath: filepath.Join(config.Directory, CacheFileName),
		changed:   make(chan struct{}, 1),
		abandon:   func() {},
	}
	stored, place, err := readCache(service.cachePath)
	if err != nil {
		config.Log.Printf("weather: %v", err)
	}
	service.forecast, service.forecastPlace = stored, place
	return service
}

// SetPlace says where the weather is wanted, nil for nowhere. A new place is fetched at once; setting
// the same place again does nothing.
func (service *Service) SetPlace(place *Place) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	previous := service.place
	service.place = nil
	if place != nil {
		chosen := *place
		service.place = &chosen
	}
	if previous == nil && place == nil || previous != nil && place != nil && previous.sameSpot(*place) {
		return
	}

	service.abandon()
	service.failure, service.failures = nil, 0
	service.notBefore = time.Time{}
	if current, known := service.look(); known && !service.receivedAt.IsZero() {
		// Going back to the place before is no reason to ask for what is already here. A forecast from the
		// card is asked for again: until the clock has been set it can look newer than it is
		service.notBefore = time.Now().Add(refreshInterval - current.age)
	}
	service.wake()
}

// Refresh asks for a new forecast as soon as the service allows one, for when something that kept the
// answers away has changed.
func (service *Service) Refresh() {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	service.notBefore = time.Time{}
	service.wake()
}

func (service *Service) wake() {
	select {
	case service.changed <- struct{}{}:
	default:
	}
}

// Run keeps the forecast fresh until the context ends.
func (service *Service) Run(ctx context.Context) {
	for ctx.Err() == nil {
		wait, wanted := service.nextRefresh()
		var due <-chan time.Time
		if wanted {
			due = time.After(wait)
		}

		select {
		case <-ctx.Done():
		case <-service.changed:
		case <-due:
			service.refresh(ctx)
		}
	}
}

// View returns the weather for the dashboard, in Fahrenheit and miles or in Celsius and kilometres.
func (service *Service) View(fahrenheit bool) View {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	view := View{
		Place:    service.place,
		Units:    "celsius",
		WindUnit: "km/h",
		Hourly:   []HourView{},
		Daily:    []DayView{},
	}
	if fahrenheit {
		view.Units, view.WindUnit = "fahrenheit", "mph"
	}
	if service.failure != nil {
		view.Error = service.failure.Error()
	}
	if current, known := service.look(); known {
		current.fill(&view, fahrenheit)
	}
	return view
}

// Panel returns the weather for the panel, a new value every time, or nil when there is none worth
// showing: no place, no forecast, or one more than 12 hours old.
func (service *Service) Panel() *scene.Weather {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	current, known := service.look()
	if !known {
		return nil
	}
	return current.panel()
}

// HourAhead returns the weather for the panel at the coming hour that begins at the moment given, one of those that
// View lists, or nil when there is no such hour after the present one. However old the forecast is, what it says of
// an hour still to come can be shown, because its Ahead says that it is a forecast.
func (service *Service) HourAhead(start time.Time) *scene.Weather {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	current, known := service.look()
	if !known {
		return nil
	}
	return current.hourAhead(start)
}

// DayAhead is HourAhead for a coming day, by its date at the place such as 2006-01-02. Today is not one.
func (service *Service) DayAhead(date string) *scene.Weather {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	current, known := service.look()
	if !known {
		return nil
	}
	return current.dayAhead(date)
}

// HasFetched reports whether a forecast has arrived since the start. The age of one that was read from the
// card is only as right as the wall clock.
func (service *Service) HasFetched() bool {
	service.mutex.Lock()
	defer service.mutex.Unlock()
	return !service.receivedAt.IsZero()
}

// look returns the forecast for the chosen place as it is at this moment, and false when there is none.
// The caller holds the lock.
func (service *Service) look() (snapshot, bool) {
	if service.place == nil || service.forecast == nil || !service.forecastPlace.sameSpot(*service.place) {
		return snapshot{}, false
	}
	if service.receivedAt.IsZero() {
		now := service.config.Now()
		return snapshot{service.forecast, now, now.Sub(service.forecast.fetchedAt)}, true
	}
	// Counting on from the service's own time is right even before this device's clock has been set
	age := time.Since(service.receivedAt)
	return snapshot{service.forecast, service.forecast.fetchedAt.Add(age), age}, true
}

// nextRefresh returns how long to wait before the next request, and false when no place is chosen.
func (service *Service) nextRefresh() (time.Duration, bool) {
	service.mutex.Lock()
	defer service.mutex.Unlock()

	if service.place == nil {
		return 0, false
	}
	due := service.notBefore
	if !service.lastRequest.IsZero() {
		if earliest := service.lastRequest.Add(minimumGap); due.Before(earliest) {
			due = earliest
		}
	}
	return time.Until(due), true
}

func (service *Service) refresh(ctx context.Context) {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	service.mutex.Lock()
	if service.place == nil {
		service.mutex.Unlock()
		return
	}
	place := *service.place
	service.abandon = cancel
	service.lastRequest = time.Now()
	service.mutex.Unlock()

	fetched, answer, err := service.config.Client.forecast(ctx, place)

	service.mutex.Lock()
	// The place was changed, or the app is stopping, so nobody wants this answer any more
	if ctx.Err() != nil {
		service.mutex.Unlock()
		return
	}
	if err != nil {
		service.fail(err)
		service.mutex.Unlock()
		return
	}
	service.keep(place, fetched)
	service.mutex.Unlock()

	// The card can be slow, so it is written without the lock; only this goroutine writes it
	service.save(place, fetched, answer)
}

// fail notes a failed refresh and when to try again. The caller holds the lock.
func (service *Service) fail(err error) {
	if service.failures == 0 || KindOf(err) != KindOf(service.failure) {
		service.config.Log.Printf("weather: %v (%v)", err, errors.Unwrap(err))
	}
	longest := longestRetryBusy
	if kind := KindOf(err); kind == Unreachable || kind == Timeout {
		longest = longestRetry
	}
	wait := longest
	// Ten doublings are past every limit, and many more would overflow
	if KindOf(err) != RateLimited && service.failures < 10 {
		wait = min(firstRetry<<service.failures, longest)
	}
	service.failure = err
	service.failures++
	service.notBefore = time.Now().Add(jittered(wait))
}

// keep makes a fetched forecast the current one. The caller holds the lock.
func (service *Service) keep(place Place, fetched *forecast) {
	if service.failures > 0 {
		service.config.Log.Printf("weather: refreshed again after %d failed tries", service.failures)
	}
	if fetched.fetchedAt.IsZero() {
		fetched.fetchedAt = service.config.Now()
	}
	service.forecast, service.forecastPlace = fetched, place
	service.receivedAt = time.Now()
	service.failure, service.failures = nil, 0
	service.notBefore = service.receivedAt.Add(jittered(refreshInterval))
}

func (service *Service) save(place Place, fetched *forecast, answer []byte) {
	err := writeCache(service.cachePath, place, fetched.fetchedAt, answer)
	if err != nil && !service.unsaved {
		service.config.Log.Printf("weather: the forecast cannot be kept on the card: %v", err)
	}
	service.unsaved = err != nil
}

func jittered(wait time.Duration) time.Duration {
	return time.Duration(float64(wait) * (1 - jitter + 2*jitter*rand.Float64()))
}
