// Package director decides what the panel shows from moment to moment: the chosen layout, the schedule,
// the music, the setup pictures, and how one gives way to another.
//
// Render belongs to the render loop, which must never wait. Everything else is safe from any goroutine
// and reaches Render as values that are never changed once handed in, through atomic pointers.
package director

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync/atomic"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const (
	// cardTime is how long an info card stays, unless it knows by itself when it is Done.
	cardTime = 8 * time.Second
	// quoteEvery is how long the clock-weather layout shows its clock between two readings of the quote.
	quoteEvery = 5 * time.Minute

	// Music that is paused or stops keeps the display for this long. Between two songs there is often a
	// moment without a track, which must not flash the photos up.
	pausedGrace  = 30 * time.Second
	stoppedGrace = 5 * time.Second
)

// The scenes the director asks for by name, besides the test patterns.
const (
	startupScene      = "startup"
	photoScene        = "photo"
	clockWeatherScene = "clock-weather"
	nowPlayingScene   = "now-playing"
	restScene         = "rest"
	noticeScene       = "notice"
	clockCard         = "clock"
	weatherCard       = "weather"
	quoteCard         = "quote"
	sunCard           = "sun"
)

var (
	infoCards  = []string{clockCard, weatherCard, quoteCard, sunCard}
	quoteAlone = []string{quoteCard}
)

// Config is what the director is built from. All of it is required.
type Config struct {
	// NewScene makes a scene that starts from its beginning: scene.New.
	NewScene func(name string) (scene.Scene, error)
	// LoadPhoto reads a photo from the card. Only the goroutine of Run calls it. What it returns is never
	// changed afterwards.
	LoadPhoto func(id string) (*frame.Frame, error)
	// StartupLength is how long the startup scene plays, unless it knows by itself when it is Done.
	StartupLength time.Duration
	// Seed makes the shuffle repeatable in a test. The app passes a random one.
	Seed uint64
}

// Status is what the display is showing and why, in the words of the API.
type Status struct {
	Showing string
	Because string
	// Layout is the one the owner chose, whether or not it is showing.
	Layout string
	// Paused is whether the slideshow is.
	Paused bool
	// PhotoID is the slideshow's current photo, empty while the display is not showing the slideshow.
	PhotoID string
}

// markOrder is a mark as it was handed in. Its address tells one request from the next.
type markOrder struct {
	mark    scene.Mark
	lasting time.Duration
}

// view is what the display is to show, and why.
type view struct{ showing, because string }

// Director decides and draws.
type Director struct {
	config    Config
	slideshow *slideshow

	// Handed in by other goroutines
	plan    atomic.Pointer[Plan]
	weather atomic.Pointer[scene.Weather]
	quote   atomic.Pointer[scene.Quote]
	playing atomic.Pointer[scene.Track]
	notice  atomic.Pointer[frame.Frame]
	mark    atomic.Pointer[markOrder]
	// holding keeps the startup scene up after it has finished
	holding atomic.Bool

	// Read out by other goroutines
	status atomic.Pointer[Status]

	// The rest is the render goroutine's alone
	inputs    scene.Inputs
	published Status
	view      view
	starting  bool

	scene     scene.Scene
	sceneName string
	// content is what the scene shows, where a change of it is a transition too: a photo, a notice, a cover.
	content any
	// since is when the scene or its content came up.
	since time.Time

	slide slide
	// cards are the info cards still to come, the first of them on display; empty while none is.
	cards []string
	// photosSinceCards counts the photos shown since the last round of cards, the one on display included.
	photosSinceCards int

	// track is what the display shows as playing: for a moment longer than anything is.
	track        *scene.Track
	stopped      bool
	quietSince   time.Time
	musicPresent bool

	// shown is the last picture, without the mark; from is where a transition set out.
	shown, from, to frame.Frame
	transition      Transition
	step, steps     int

	markShown     *markOrder
	markSince     time.Time
	markSinceTick uint64
}

// New prepares a director that opens with the startup scene and then shows the clock-weather layout until
// it is given another plan. It fails when a scene it depends on does not exist.
func New(config Config) (*Director, error) {
	needed := append([]string{startupScene, photoScene, clockWeatherScene, nowPlayingScene, restScene,
		noticeScene}, infoCards...)
	for _, name := range needed {
		if _, err := config.NewScene(name); err != nil {
			return nil, fmt.Errorf("the display cannot run: %w", err)
		}
	}

	d := &Director{config: config, slideshow: newSlideshow(config.LoadPhoto), starting: true}
	d.SetPlan(Plan{Layout: ClockWeather})
	d.SetQuote(scene.Quote{})
	d.mark.Store(&markOrder{})
	d.status.Store(&Status{Showing: ClockWeather, Because: BecauseChosen})
	return d, nil
}

// Run reads photos ahead of the display until the context ends.
func (d *Director) Run(ctx context.Context) {
	d.slideshow.run(ctx, rand.New(rand.NewPCG(d.config.Seed, 0)))
}

// SetPlan changes what the display follows, from the next frame. A test pattern, layout, transition or
// schedule entry this version does not know is passed over.
func (d *Director) SetPlan(plan Plan) {
	plan = plan.understood(d.config.NewScene)
	d.plan.Store(&plan)
	if d.slideshow.shuffled.Swap(plan.Shuffled) != plan.Shuffled {
		d.slideshow.wakeLoader()
	}
}

// SetPlaylist sets the photos in rotation, in the owner's order. A photo on display that is no longer
// among them makes way at once.
func (d *Director) SetPlaylist(photoIDs []string) {
	playlist := slices.Clone(photoIDs)
	d.slideshow.playlist.Store(&playlist)
	d.slideshow.wakeLoader()
}

// SetWeather sets the weather, nil when there is none worth showing.
func (d *Director) SetWeather(weather *scene.Weather) { d.weather.Store(weather) }

// SetQuote sets today's quote.
func (d *Director) SetQuote(quote scene.Quote) { d.quote.Store(&quote) }

// SetTrack sets what is playing, nil when nothing is. A track whose Cover is another pointer is shown as
// another cover, so the same art must keep the same one.
func (d *Director) SetTrack(track *scene.Track) { d.playing.Store(track) }

// SetNotice sets a picture that takes the whole display, nil for none.
func (d *Director) SetNotice(notice *frame.Frame) { d.notice.Store(notice) }

// HoldStartup keeps the last picture of the startup scene up, for as long as it is not yet known whether the
// display has to be set up. It brings nothing back once the startup is over.
func (d *Director) HoldStartup(hold bool) { d.holding.Store(hold) }

// ShowMark shows a status mark for that long, or until the next call when lasting is 0. Its time starts
// with the first frame that carries it. scene.MarkNone removes it.
func (d *Director) ShowMark(mark scene.Mark, lasting time.Duration) {
	d.mark.Store(&markOrder{mark, lasting})
}

// Pause holds the slideshow on the photo it is showing.
func (d *Director) Pause() { d.slideshow.paused.Store(true) }

// Resume lets the slideshow move on. The photo on display gets its whole interval again.
func (d *Director) Resume() { d.slideshow.paused.Store(false) }

// Next moves the slideshow on by one photo, paused or not.
func (d *Director) Next() { d.slideshow.step(1) }

// Previous moves the slideshow back by one photo, paused or not.
func (d *Director) Previous() { d.slideshow.step(-1) }

// Status returns what the last frame showed. It never holds up the render loop.
func (d *Director) Status() Status {
	status := *d.status.Load()
	status.Layout = d.plan.Load().Layout
	status.Paused = d.slideshow.paused.Load()
	return status
}

// Render draws the next frame, or returns off when the schedule wants the panel off and leaves the frame
// alone. Only the render loop may call it, once for every frame shown: animations move on by one step per
// call. now is the time in the display's zone and must carry a monotonic reading, as time.Now().In(zone)
// does, because how long things last is measured with it.
func (d *Director) Render(f *frame.Frame, now time.Time, clockSynced bool, ticksPerSecond int) (off bool) {
	plan := d.plan.Load()
	d.followMusic(now)
	d.followSlideshow(now)
	d.takeInputs(plan, now, clockSynced, ticksPerSecond)
	defer func() { d.inputs.Tick++ }()

	notice := d.notice.Load()
	next := d.decide(plan, notice, now, clockSynced)
	if next.showing != d.view.showing {
		d.cards, d.photosSinceCards = nil, 1
	}
	d.view = next

	if next.showing == Off {
		d.publish()
		d.goDark()
		return true
	}

	// The slide can change here, and the notice can have changed since, so what the scene shows is set last
	name := d.chooseScene(plan, now)
	d.publish()
	d.inputs.Photo, d.inputs.Notice = d.slide.picture, notice
	d.show(name, plan, now)
	d.draw(f)
	d.drawMark(f, now)
	return false
}

// decide applies the order of precedence.
func (d *Director) decide(plan *Plan, notice *frame.Frame, now time.Time, clockSynced bool) view {
	if plan.TestPattern != "" {
		return view{Test, Test}
	}
	if notice != nil {
		return view{Setup, Setup}
	}

	layout := view{plan.Layout, BecauseChosen}
	// Without the right time the schedule cannot be judged
	if clockSynced {
		if scheduled := plan.scheduled(now); scheduled != "" {
			layout = view{scheduled, BecauseSchedule}
		}
	}

	switch {
	case layout.showing == Off:
		return layout
	case plan.MusicTakesOver && d.musicPresent && layout.showing != NowPlaying:
		return view{NowPlaying, BecauseMusic}
	case isSlideshow(layout.showing) && d.slide.picture == nil:
		return view{ClockWeather, BecauseNoPhotos}
	}
	return layout
}

func isSlideshow(showing string) bool {
	return showing == Photos || showing == PhotosInfo
}

// followMusic keeps track of what is playing, and of whether the music has a claim to the display.
func (d *Director) followMusic(now time.Time) {
	track := d.playing.Load()
	switch {
	case track == nil && d.track == nil:

	case track == nil && !d.stopped:
		// The record stays for a moment, holding still
		held := *d.track
		held.Playing = false
		d.track, d.stopped, d.quietSince = &held, true, now

	case track == nil:
		if now.Sub(d.quietSince) >= stoppedGrace {
			d.track, d.stopped, d.musicPresent = nil, false, false
		}

	case track.Playing:
		d.track, d.stopped, d.musicPresent = track, false, true

	default:
		if d.track == nil || d.track.Playing {
			d.quietSince = now
		}
		d.track, d.stopped = track, false
		if now.Sub(d.quietSince) >= pausedGrace {
			d.musicPresent = false
		}
	}
}

// followSlideshow takes a photo that is not to wait for the end of the interval.
func (d *Director) followSlideshow(now time.Time) {
	ready := d.slideshow.offered.Load()
	if ready == nil || !ready.atOnce || !d.takePhoto(ready, now) {
		return
	}
	if isSlideshow(d.view.showing) {
		d.cards = nil
	}
}

// nextPhoto moves on to the photo that is ready. When none is yet, the next frame tries again.
func (d *Director) nextPhoto(now time.Time) {
	if ready := d.slideshow.offered.Load(); ready != nil {
		d.takePhoto(ready, now)
	}
}

func (d *Director) takePhoto(ready *offer, now time.Time) bool {
	if !d.slideshow.take(ready) {
		return false
	}
	d.slide = ready.slide
	d.photosSinceCards++
	if d.sceneName == photoScene {
		// A slideshow of a single photo shows the same one again, which show would not notice
		d.since = now
	}
	return true
}

func (d *Director) takeInputs(plan *Plan, now time.Time, clockSynced bool, ticksPerSecond int) {
	d.inputs.TicksPerSecond = max(ticksPerSecond, 1)
	d.inputs.Now = now
	d.inputs.ClockSynced = clockSynced
	d.inputs.TwentyFourHour = plan.TwentyFourHour
	d.inputs.Fahrenheit = plan.Fahrenheit
	d.inputs.PhotoOverlay = plan.PhotoOverlay
	d.inputs.Weather = d.weather.Load()
	d.inputs.Track = d.track
	d.inputs.Quote = scene.Quote{}
	if plan.Quotes {
		d.inputs.Quote = *d.quote.Load()
	}
}

// chooseScene returns the name of the scene that shows the current view at this moment.
func (d *Director) chooseScene(plan *Plan, now time.Time) string {
	// The start-up gives way to what overrides everything, and does not come back afterwards
	d.starting = d.starting && d.view.showing != Test &&
		!(d.sceneName == startupScene && !d.holding.Load() && d.sceneEnded(now, d.config.StartupLength))
	if d.starting {
		return startupScene
	}

	switch d.view.showing {
	case Test:
		return plan.TestPattern
	case Setup:
		return noticeScene
	case NowPlaying:
		if d.track == nil || d.track.Cover == nil {
			return restScene
		}
		return nowPlayingScene
	case ClockWeather:
		return d.chooseClockScene(now)
	default:
		return d.chooseSlideshowScene(plan, now)
	}
}

func (d *Director) chooseClockScene(now time.Time) string {
	if len(d.cards) > 0 {
		d.moveCardsOn(now)
	} else if d.sceneName == clockWeatherScene && now.Sub(d.since) >= quoteEvery {
		d.startCards(quoteAlone)
	}
	return d.cardOr(clockWeatherScene)
}

func (d *Director) chooseSlideshowScene(plan *Plan, now time.Time) string {
	paused := d.slideshow.paused.Load()
	switch {
	case len(d.cards) > 0:
		d.moveCardsOn(now)
		if len(d.cards) == 0 && !paused {
			d.nextPhoto(now)
		}
	case d.sceneName != photoScene:
		// Coming from something else, the photo gets its whole interval first
	case paused:
		d.since = now
	case now.Sub(d.since) >= plan.PhotoInterval:
		if d.view.showing == PhotosInfo && d.photosSinceCards >= plan.InfoEvery {
			d.photosSinceCards = 0
			d.startCards(infoCards)
		}
		if len(d.cards) == 0 {
			d.nextPhoto(now)
		}
	}
	return d.cardOr(photoScene)
}

func (d *Director) cardOr(scene string) string {
	if len(d.cards) > 0 {
		return d.cards[0]
	}
	return scene
}

func (d *Director) startCards(cards []string) {
	d.cards = cards
	d.skipEmptyCards()
}

func (d *Director) moveCardsOn(now time.Time) {
	if d.sceneName == d.cards[0] && d.sceneEnded(now, cardTime) {
		d.cards = d.cards[1:]
	}
	// Also the card on display: the weather can become too old while it is showing
	d.skipEmptyCards()
}

func (d *Director) skipEmptyCards() {
	for len(d.cards) > 0 && !d.hasSomethingToShow(d.cards[0]) {
		d.cards = d.cards[1:]
	}
}

func (d *Director) hasSomethingToShow(card string) bool {
	weather := d.inputs.Weather
	switch card {
	case clockCard:
		return d.inputs.ClockSynced
	case weatherCard:
		return weather != nil
	case sunCard:
		return weather != nil && !weather.Sunrise.IsZero() && !weather.Sunset.IsZero()
	default:
		return d.inputs.Quote.Text != ""
	}
}

// sceneEnded reports whether the scene on display is over: when it says so itself, or after the length.
func (d *Director) sceneEnded(now time.Time, length time.Duration) bool {
	if finite, ok := d.scene.(scene.Finite); ok {
		return finite.Done(&d.inputs)
	}
	return now.Sub(d.since) >= length
}

// show brings up the scene with what it is to show, and starts a transition when either is new.
func (d *Director) show(name string, plan *Plan, now time.Time) {
	var content any
	switch name {
	case photoScene:
		content = d.inputs.Photo
	case noticeScene:
		content = d.inputs.Notice
	case nowPlayingScene:
		content = d.inputs.Track.Cover
	}
	if name == d.sceneName && content == d.content {
		return
	}

	transition := sceneTransition
	if name != d.sceneName {
		made, err := d.config.NewScene(name)
		if err != nil {
			// New and SetPlan made every scene once, so this cannot be reached
			panic(err)
		}
		d.scene = made
	} else if name == photoScene {
		transition = plan.PhotoTransition
	}
	d.sceneName, d.content, d.since = name, content, now

	d.step = 0
	d.transition, d.steps = transitionNamed(transition, d.inputs.TicksPerSecond)
	if name == startupScene {
		// It opens on the dot the panel is already showing, which a fade would make blink
		d.steps = 0
	}
	d.from.CopyFrom(&d.shown)
}

func (d *Director) draw(f *frame.Frame) {
	if d.step < d.steps {
		d.step++
		d.scene.Draw(&d.to, &d.inputs)
		d.transition.Draw(f, &d.from, &d.to, d.step, d.steps)
	} else {
		d.scene.Draw(f, &d.inputs)
	}
	d.shown.CopyFrom(f)
}

func (d *Director) drawMark(f *frame.Frame, now time.Time) {
	order := d.mark.Load()
	if order != d.markShown {
		d.markShown, d.markSince, d.markSinceTick = order, now, d.inputs.Tick
	}
	if order.lasting > 0 && now.Sub(d.markSince) >= order.lasting {
		return
	}
	scene.DrawMark(f, order.mark, d.inputs.Tick-d.markSinceTick, d.inputs.TicksPerSecond)
}

// goDark forgets what was on the panel, so that it later comes back out of black.
func (d *Director) goDark() {
	d.starting = false
	d.scene, d.sceneName, d.content = nil, "", nil
	d.shown.Clear()
}

func (d *Director) publish() {
	next := Status{Showing: d.view.showing, Because: d.view.because}
	if isSlideshow(d.view.showing) {
		next.PhotoID = d.slide.id
	}
	if next != d.published {
		d.published = next
		// Only this copy goes to the heap, and only when something changed
		changed := next
		d.status.Store(&changed)
	}
}
