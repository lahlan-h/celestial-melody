// Package director decides what the panel shows from moment to moment: the chosen layout, the schedule,
// the music, the pieces for special days, the setup pictures, and how one gives way to another.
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
	"github.com/lahlan-h/celestial-melody/internal/occasion"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const (
	// Music that is paused or stops keeps the display for this long. Between two songs there is often a
	// moment without a track, which must not flash the photos up.
	pausedGrace  = 30 * time.Second
	stoppedGrace = 5 * time.Second
)

// The scenes the director asks for by name, besides the test patterns.
const (
	startupScene    = "startup"
	planetsScene    = "planets"
	earthScene      = "earth"
	forestScene     = "forest"
	gardenScene     = "garden"
	photoScene      = "photo"
	nowPlayingScene = "now-playing"
	restScene       = "rest"
	noticeScene     = "notice"
)

// specialScene stands for the piece for a special day, which is handed in ready made.
const specialScene = "special"

// betweenPhotos are the layouts that come between the photos, if the owner wants any, in their order.
var betweenPhotos = []string{Planets, Weather}

// Config is what the director is built from. All of it is required.
type Config struct {
	// NewScene makes a scene that starts from its beginning: scene.New.
	NewScene func(name string) (scene.Scene, error)
	// LoadPhoto reads a photo from the card. Only the goroutine of Run calls it. What it returns is never
	// changed afterwards.
	LoadPhoto func(id string) (*frame.Frame, error)
	// StartupLength is how long the startup scene plays.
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
	// Between is the layout that is taking its turn between two photos of the slideshow, or empty.
	Between string
	// Piece is the name of the piece for a special day that is playing, or empty.
	Piece string
	// MusicPresent is whether there is music that takes over every layout, if the owner lets it.
	MusicPresent bool
}

// SpecialPiece is a piece for a special day. It takes the display over once, for as long as it lasts.
type SpecialPiece struct {
	Name string
	// Scene is new, and belongs to the director once the piece has been handed in.
	Scene scene.Finite
	// From is when it begins, and Until the moment from which it is too late to begin.
	From, Until time.Time
	// CannotWait is for a piece that OfferSpecial hands in and whose moment does not come again: it takes the
	// place of one that is playing, and plays to its end when the schedule switches the display off under it.
	CannotWait bool
}

// markOrder is a mark as it was handed in. Its address tells one request from the next.
type markOrder struct {
	mark    scene.Mark
	lasting time.Duration
}

// Notice is a picture that takes the whole display.
type Notice struct {
	Picture *frame.Frame
	// LightsOffDisplay shows it on a display that is off as well, by hand or by the schedule.
	LightsOffDisplay bool
}

// ForecastPreview is the weather of a coming hour or day, which takes the place of whatever layout is showing
// while somebody looks through the forecast.
type ForecastPreview struct {
	// Weather says in its Ahead how far ahead it is.
	Weather *scene.Weather
	// Until is when the preview ends by itself, for a phone that went away without a word. It must carry a
	// monotonic reading, as time.Now().Add does.
	Until time.Time
}

// view is what the display is to show, and why.
type view struct{ showing, because string }

// isLayout reports whether it is what the display ordinarily shows, and nothing that stands in front of it.
func (v view) isLayout() bool { return isLayout(v.showing) }

// interruption is a scene that a notice took the place of.
type interruption struct {
	sceneName string
	content   any
	// shownFor is how long it had been up.
	shownFor time.Duration
}

// Director decides and draws.
type Director struct {
	config    Config
	slideshow *slideshow

	// Handed in by other goroutines
	plan    atomic.Pointer[Plan]
	weather atomic.Pointer[scene.Weather]
	books   atomic.Pointer[scene.Books]
	playing atomic.Pointer[scene.Track]
	notice  atomic.Pointer[Notice]
	mark    atomic.Pointer[markOrder]
	// forecast is the preview that somebody asked for, also once its time is up.
	forecast atomic.Pointer[ForecastPreview]
	// offered is the piece that is due next, and asked one that somebody wants to see now. Render empties the
	// slot of the piece it begins.
	offered, asked atomic.Pointer[SpecialPiece]
	// isStopAsked tells Render to end the piece that is playing
	isStopAsked atomic.Bool
	// holding keeps the startup scene up after it has finished
	holding atomic.Bool

	// Read out by other goroutines
	status atomic.Pointer[Status]

	// The rest is the render goroutine's alone
	inputs    scene.Inputs
	published Status
	view      view
	// underneath is what was last showing other than a notice or a preview of the forecast, which both give the
	// display back to it.
	underneath string
	starting   bool

	scene     scene.Scene
	sceneName string
	// content is what the scene shows, where a change of it is a transition too: a photo, a notice, a cover, the
	// kind of weather.
	content any
	// since is when the scene or its content came up.
	since time.Time
	// interrupted is what a notice took the place of. The usual pictures go on from there, or a notice that comes
	// every few minutes would keep a slow slideshow on one photo for good.
	interrupted interruption

	slide slide
	// between are the layouts still to come before the next photo, the first of them on display; empty while a
	// photo is.
	between []string
	// photosInARow counts the photos shown since another scene came between them, the one on display included.
	photosInARow int

	// special is the piece for a special day that is playing, nil while none is.
	special *SpecialPiece
	// previewed is the forecast that this frame may show in place of a layout, nil when there is none.
	previewed *ForecastPreview

	// track is what the display shows as playing: for a moment longer than anything is.
	track        *scene.Track
	stopped      bool
	quietSince   time.Time
	musicPresent bool
	// musicBegan is true from when starting music takes over a layout until its record comes up.
	musicBegan bool

	// shown is the last picture, without the mark; from is where a transition set out.
	shown, from, to frame.Frame
	transition      Transition
	step, steps     int
	needleDrop      *needleDrop
	tip             *tip
	// switchedOff is the last plan's SwitchedOff, which tells the frame at which somebody uses the switch.
	switchedOff bool
	// tipping is true while the picture falls off a panel that is being switched off by hand.
	tipping bool

	markShown     *markOrder
	markSince     time.Time
	markSinceTick uint64
}

// New prepares a director that opens with the startup scene and then shows the planets until it is given
// another plan. It fails when a scene it depends on does not exist.
func New(config Config) (*Director, error) {
	for _, name := range []string{startupScene, planetsScene, earthScene, forestScene, gardenScene, photoScene,
		nowPlayingScene, restScene, noticeScene} {
		if _, err := config.NewScene(name); err != nil {
			return nil, fmt.Errorf("the display cannot run: %w", err)
		}
	}

	d := &Director{config: config, slideshow: newSlideshow(config.LoadPhoto), starting: true,
		needleDrop: newNeedleDrop(), tip: newTip()}
	d.SetPlan(Plan{Layout: Planets})
	d.mark.Store(&markOrder{})
	d.status.Store(&Status{Showing: Planets, Because: BecauseChosen})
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

// ScheduledBrightness returns the brightness in percent that the schedule asks for at that time, whatever shows then,
// or 0 when it asks for none. Without the right time the schedule cannot be judged.
func (d *Director) ScheduledBrightness(now time.Time, clockSynced bool) int {
	if !clockSynced {
		return 0
	}
	return d.plan.Load().entryAt(now).Brightness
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

// SetBooks sets how the year of reading stands. Another pointer has the garden open anew, so the same books must keep
// the same one.
func (d *Director) SetBooks(books *scene.Books) { d.books.Store(books) }

// SetTrack sets what is playing, nil when nothing is. A track whose Cover is another pointer is shown as
// another cover, so the same art must keep the same one.
func (d *Director) SetTrack(track *scene.Track) { d.playing.Store(track) }

// SetNotice sets the picture that takes the whole display, nil for none.
func (d *Director) SetNotice(notice *Notice) { d.notice.Store(notice) }

// PreviewForecast shows the weather of a coming hour or day in place of any layout until its time is up, and nil
// ends that at once. It lights no display that is off and stands behind everything that a layout stands behind.
func (d *Director) PreviewForecast(preview *ForecastPreview) { d.forecast.Store(preview) }

// OfferSpecial hands in the piece that is due next, which waits until its time has come and the display shows
// a layout. It replaces one that is still waiting, and nil withdraws that.
func (d *Director) OfferSpecial(piece *SpecialPiece) { d.offered.Store(piece) }

// HasOffer reports whether the piece handed in with OfferSpecial has yet to begin.
func (d *Director) HasOffer() bool { return d.offered.Load() != nil }

// PlaySpecial is OfferSpecial for a piece that somebody asks to see. It goes before the one that is due, and
// takes the place of one that is playing.
func (d *Director) PlaySpecial(piece *SpecialPiece) { d.asked.Store(piece) }

// StopSpecial ends the piece that is playing, and withdraws one that was asked for. One that is due keeps its turn.
func (d *Director) StopSpecial() {
	d.asked.Store(nil)
	d.isStopAsked.Store(true)
}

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

// Picture draws what a layout looks like now, whether or not it is showing. photo is the one that the photos
// layout shows. It makes a scene of its own each time, so it is not for the render loop.
func (d *Director) Picture(layout string, photo *frame.Frame, now time.Time, clockSynced bool) (*frame.Frame, error) {
	if !isLayout(layout) {
		return nil, fmt.Errorf("there is no layout named %q", layout)
	}
	inputs := d.InputsNow(now, clockSynced)
	inputs.Photo = photo
	drawn, err := d.config.NewScene(sceneOf(layout, inputs.Track))
	if err != nil {
		return nil, err
	}
	picture := &frame.Frame{}
	drawn.Draw(picture, &inputs)
	return picture, nil
}

// InputsNow is what a scene is told about this moment, for a picture that is drawn apart from the display.
func (d *Director) InputsNow(now time.Time, clockSynced bool) scene.Inputs {
	inputs := scene.Inputs{TicksPerSecond: 1, Now: now, ClockSynced: clockSynced,
		Weather: d.weather.Load(), Books: d.books.Load(), Track: d.playing.Load()}
	d.plan.Load().fill(&inputs)
	return inputs
}

// Render draws the next frame, or returns off when the panel is to be off and leaves the frame alone. Only
// the render loop may call it, once for every frame shown: animations move on by one step per call.
//
// now is the time in the display's zone and must carry a monotonic reading, as time.Now().In(zone) does,
// because how long things last is measured with it.
func (d *Director) Render(f *frame.Frame, now time.Time, clockSynced bool, ticksPerSecond int) (off bool) {
	plan := d.plan.Load()
	d.followMusic(now)
	d.followSlideshow(now)
	d.takeInputs(plan, now, clockSynced, ticksPerSecond)
	if d.previewed = d.forecast.Load(); d.previewed != nil && !now.Before(d.previewed.Until) {
		d.previewed = nil
	}
	if d.sceneName == startupScene && !d.holding.Load() && now.Sub(d.since) >= d.config.StartupLength {
		d.starting = false
	}
	defer func() { d.inputs.Tick++ }()
	isSwitchingOff := plan.SwitchedOff && !d.switchedOff
	d.switchedOff = plan.SwitchedOff

	notice := d.notice.Load()
	next := d.decide(plan, notice, now, clockSynced)
	behind := next
	if next.showing == Setup && d.special != nil {
		// A piece lasts less than a minute and does not come again, so a notice waits for its end
		behind = d.decide(plan, nil, now, clockSynced)
	}
	// Only the schedule is outlasted: somebody who switches the display off wants it dark now
	isFinishing := d.special != nil && d.special.CannotWait && behind == view{Off, BecauseSchedule}
	switch {
	case behind.isLayout() && d.followSpecials(now), isFinishing && d.endSpecial():
		next = view{Special, Special}
	case !next.isLayout():
		d.special = nil
	}
	// Music that was playing before somebody looked through the forecast does not begin again after it
	d.musicBegan = next.because == BecauseMusic &&
		(d.musicBegan || d.view.isLayout() && d.view.showing != NowPlaying && d.view.because != BecauseForecast)
	if next.showing == Setup && d.view.showing != Setup {
		d.interrupted = interruption{d.sceneName, d.content, now.Sub(d.since)}
	}
	// What comes back after a notice or a preview of the forecast goes on from where it was
	if next.showing != Setup && next.because != BecauseForecast && next.showing != d.underneath {
		d.between, d.photosInARow = nil, 1
		d.underneath = next.showing
	}
	d.view = next

	if next.showing == Off {
		d.publish()
		if next.because == BecausePower && d.drawTip(f, isSwitchingOff) {
			return false
		}
		d.GoDark()
		return true
	}
	d.tipping = false

	// The slide can change here, and the notice can have changed since, so what the scene shows is set last
	name := d.chooseScene(plan, now)
	d.publish()
	mark := d.markNow(now)
	d.inputs.Photo, d.inputs.Notice, d.inputs.HasMark = d.slide.picture, nil, mark != scene.MarkNone
	if notice != nil {
		d.inputs.Notice = notice.Picture
	}
	if next.because == BecauseForecast {
		d.inputs.Weather = d.previewed.Weather
		if d.sceneName == earthScene {
			// The live weather that comes back between two photos has its whole turn again, as a photo has
			d.since = now
		}
	}
	d.show(name, plan, now)
	d.draw(f)
	// Only the layouts are dressed up: a code has to stay readable and a piece is a picture of its own. Without
	// the right time nobody knows what day it is.
	if clockSynced && next.isLayout() && name != startupScene {
		dressUp := occasion.Draw
		// The galaxy turns under the panel's edges, where a trimming would come and go with its arms
		if name == planetsScene && d.inputs.Planets.Galaxy {
			dressUp = occasion.DrawWithoutTrimmings
		}
		dressUp(f, occasion.On(now, plan.Occasions), d.inputs.Tick, d.inputs.TicksPerSecond)
	}
	scene.DrawMark(f, mark, d.inputs.Tick-d.markSinceTick, d.inputs.TicksPerSecond)
	return false
}

// decide applies the order of precedence, except that a piece for a special day goes before every layout, and one
// that cannot wait and is playing also before the schedule's "off". A forecast that somebody is looking through
// stands where the layouts do, before the music.
func (d *Director) decide(plan *Plan, notice *Notice, now time.Time, clockSynced bool) view {
	if plan.TestPattern != "" {
		return view{Test, Test}
	}
	usual := d.decideUsual(plan, now, clockSynced)
	if notice != nil && (usual.showing != Off || notice.LightsOffDisplay) {
		return view{Setup, Setup}
	}
	return usual
}

// decideUsual is decide without what interrupts the usual pictures.
func (d *Director) decideUsual(plan *Plan, now time.Time, clockSynced bool) view {
	if plan.SwitchedOff && !plan.StaysLit {
		return view{Off, BecausePower}
	}

	layout := view{plan.Layout, BecauseChosen}
	// Without the right time the schedule cannot be judged
	if clockSynced {
		if scheduled := plan.Scheduled(now); scheduled != "" {
			layout = view{scheduled, BecauseSchedule}
		}
	}

	switch {
	case layout.showing == Off:
		return layout
	case d.previewed != nil:
		return view{Weather, BecauseForecast}
	case plan.MusicTakesOver && d.musicPresent && layout.showing != NowPlaying:
		return view{NowPlaying, BecauseMusic}
	case layout.showing == Photos && d.slide.picture == nil:
		return view{Planets, BecauseNoPhotos}
	}
	return layout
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

// endSpecial lets go of the piece that is over or was stopped, and reports whether one still plays.
func (d *Director) endSpecial() (isPlaying bool) {
	isOver := d.sceneName == specialScene && d.special != nil && d.special.Scene.Done(&d.inputs)
	if d.isStopAsked.Swap(false) || isOver {
		d.special = nil
	}
	return d.special != nil
}

// followSpecials ends the piece that is over, begins one whose time has come, and reports whether one plays.
func (d *Director) followSpecials(now time.Time) (isPlaying bool) {
	d.endSpecial()
	if d.starting {
		return false
	}
	due := d.offered.Load()
	mayBegin := d.special == nil || due != nil && due.CannotWait
	if !d.beginSpecial(&d.asked, now) && mayBegin {
		d.beginSpecial(&d.offered, now)
	}
	return d.special != nil
}

func (d *Director) beginSpecial(slot *atomic.Pointer[SpecialPiece], now time.Time) bool {
	piece := slot.Load()
	if piece == nil || now.Before(piece.From) || !now.Before(piece.Until) || !slot.CompareAndSwap(piece, nil) {
		return false
	}
	d.special = piece
	return true
}

// followSlideshow takes a photo that is not to wait for the end of the interval.
func (d *Director) followSlideshow(now time.Time) {
	ready := d.slideshow.offered.Load()
	if ready == nil || !ready.atOnce || !d.takePhoto(ready, now) {
		return
	}
	d.between = nil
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
	d.photosInARow++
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
	d.inputs.Weather = d.weather.Load()
	d.inputs.Books = d.books.Load()
	d.inputs.Track = d.track
	plan.fill(&d.inputs)
}

// chooseScene returns the name of the scene that shows the current view at this moment.
func (d *Director) chooseScene(plan *Plan, now time.Time) string {
	// The start-up gives way to a test pattern, and does not come back afterwards
	d.starting = d.starting && d.view.showing != Test
	if d.starting {
		return startupScene
	}

	switch d.view.showing {
	case Test:
		return plan.TestPattern
	case Setup:
		return noticeScene
	case Special:
		return specialScene
	case Photos:
		return d.chooseSlideshowScene(plan, now)
	default:
		return sceneOf(d.view.showing, d.track)
	}
}

// sceneOf returns the name of the scene that shows a layout.
func sceneOf(layout string, track *scene.Track) string {
	switch layout {
	case Weather:
		return earthScene
	case Forest:
		return forestScene
	case Garden:
		return gardenScene
	case Photos:
		return photoScene
	case NowPlaying:
		if track == nil || track.Cover == nil {
			return restScene
		}
		return nowPlayingScene
	default:
		return planetsScene
	}
}

func (d *Director) chooseSlideshowScene(plan *Plan, now time.Time) string {
	paused := d.slideshow.paused.Load()
	switch {
	case paused && len(d.between) > 0:
		// Pause holds a photo, so it does not wait for the scenes between two of them
		d.between = nil
	case len(d.between) > 0:
		d.moveOnBetween(plan, now)
		if len(d.between) == 0 {
			d.nextPhoto(now)
		}
	case d.sceneName != photoScene:
		// Coming from something else, the photo gets its whole interval first
	case paused:
		d.since = now
	case now.Sub(d.since) >= plan.PhotoInterval:
		if plan.InfoEvery > 0 && d.photosInARow >= plan.InfoEvery {
			d.photosInARow = 0
			d.between = betweenPhotos
		} else {
			d.nextPhoto(now)
		}
	}
	if len(d.between) > 0 {
		return sceneOf(d.between[0], d.track)
	}
	return photoScene
}

// moveOnBetween goes on to the next of the layouts between the photos when it is time.
func (d *Director) moveOnBetween(plan *Plan, now time.Time) {
	if d.sceneName == sceneOf(d.between[0], d.track) && now.Sub(d.since) >= plan.PhotoInterval {
		d.between = d.between[1:]
	}
	// The weather can also become too old while it is showing
	if len(d.between) > 0 && d.between[0] == Weather && d.inputs.Weather == nil {
		d.between = d.between[1:]
	}
	if plan.InfoEvery == 0 {
		d.between = nil
	}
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
	case specialScene:
		content = d.special
	case earthScene:
		content = earthPictureOf(d.inputs.Weather)
	}
	isNeedleDrop := name == nowPlayingScene && d.musicBegan && name != d.sceneName
	if name == nowPlayingScene {
		d.musicBegan = false
	}
	if name == d.sceneName && content == d.content {
		return
	}

	since := now
	if name == earthScene && name == d.sceneName {
		// Other weather is no other screen, whose turn between the photos would begin again
		since = d.since
	} else if d.sceneName == noticeScene && name == d.interrupted.sceneName && content == d.interrupted.content {
		since = now.Add(-d.interrupted.shownFor)
	}

	transition := sceneTransition
	if name == specialScene {
		d.scene = d.special.Scene
	} else if name != d.sceneName {
		made, err := d.config.NewScene(name)
		if err != nil {
			// New and SetPlan made every scene once, so this cannot be reached
			panic(err)
		}
		d.scene = made
	} else if name == photoScene {
		transition = plan.PhotoTransition
	}
	d.sceneName, d.content, d.since = name, content, since

	d.step = 0
	d.transition, d.steps = transitionNamed(transition, d.inputs.TicksPerSecond)
	if isNeedleDrop {
		d.transition, d.steps = d.needleDrop, stepsIn(needleDropSeconds, d.inputs.TicksPerSecond)
	}
	if name == startupScene {
		// It opens on the dot the panel is already showing, which a fade would make blink
		d.steps = 0
	}
	d.from.CopyFrom(&d.shown)
}

// earthPicture tells apart the pictures of the weather that differ over the whole globe. The small numbers fit
// into an interface without an allocation.
type earthPicture uint8

// earthPictureOf returns 0 when there is no weather. The temperature is left out, for it changes a few LEDs only.
func earthPictureOf(weather *scene.Weather) earthPicture {
	if weather == nil {
		return 0
	}
	picture := earthPicture(weather.Condition)*2 + 1
	if weather.IsDay {
		picture++
	}
	return picture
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

// markNow returns the mark that this frame carries.
func (d *Director) markNow(now time.Time) scene.Mark {
	order := d.mark.Load()
	if order != d.markShown {
		d.markShown, d.markSince, d.markSinceTick = order, now, d.inputs.Tick
	}
	if order.lasting > 0 && now.Sub(d.markSince) >= order.lasting {
		return scene.MarkNone
	}
	return order.mark
}

// drawTip draws the next frame of the picture falling off the panel, and reports whether there was one left to
// draw. A panel that is dark already has nothing to let go of, and one that goes dark some time after it was
// switched off, because a test pattern or a release's trial is over, does so without the fall.
func (d *Director) drawTip(f *frame.Frame, isSwitchingOff bool) bool {
	if d.scene != nil {
		d.forgetScene()
		d.tipping = isSwitchingOff
		d.step, d.steps = 0, stepsIn(tipSeconds, d.inputs.TicksPerSecond)
		d.from.CopyFrom(&d.shown)
	}
	if !d.tipping || d.step == d.steps {
		return false
	}
	d.step++
	d.tip.Draw(f, &d.from, &black, d.step, d.steps)
	d.shown.CopyFrom(f)
	return true
}

// GoDark forgets what was on the panel, so that it later comes back out of black. The render loop also calls
// it when it switches the panel off for a reason of its own and does not ask for frames meanwhile.
func (d *Director) GoDark() {
	d.forgetScene()
	d.special, d.tipping = nil, false
	d.view, d.underneath = view{}, ""
	d.shown.Clear()
}

// forgetScene also ends the start-up, which never comes back.
func (d *Director) forgetScene() {
	d.starting = false
	d.scene, d.sceneName, d.content = nil, "", nil
}

func (d *Director) publish() {
	next := Status{Showing: d.view.showing, Because: d.view.because, MusicPresent: d.musicPresent}
	if d.view.showing == Photos {
		next.PhotoID = d.slide.id
		if len(d.between) > 0 {
			next.Between = d.between[0]
		}
	}
	if d.view.showing == Special {
		next.Piece = d.special.Name
	}
	if next != d.published {
		d.published = next
		// Only this copy goes to the heap, and only when something changed
		changed := next
		d.status.Store(&changed)
	}
}
