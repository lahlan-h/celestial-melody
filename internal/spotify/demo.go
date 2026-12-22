package spotify

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"math"
	"sync"

	"github.com/lahlan-h/celestial-melody/internal/font"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/scene"
)

const demoCoverSide = 640

// SetDemo switches a built-in track on or off, for the preview on a computer. While it is on, it stands in
// for a linked account and nothing is asked of Spotify.
func (s *Service) SetDemo(on bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.demo = on
	s.publish()
	s.wakeUp()
}

// Demo reports whether the built-in track is on. Unlink ends it too.
func (s *Service) Demo() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.demo
}

func demoPublished() published {
	art := demoArt()
	return published{
		view: View{
			Account: "Demo account",
			Playing: &Playing{Title: "Long Way Round", Artist: "The Demo Track", Album: "Preview", IsPlaying: true},
		},
		track: &scene.Track{Title: "Long Way Round", Artist: "The Demo Track", Playing: true, Cover: art.cover},
		cover: art.jpeg,
	}
}

// demoArt goes through the same decoding and scaling as a cover from Spotify.
var demoArt = sync.OnceValue(func() *art {
	var encoded bytes.Buffer
	// Neither step can fail for a picture of this size held in memory
	if err := jpeg.Encode(&encoded, drawDemoCover(), &jpeg.Options{Quality: 92}); err != nil {
		panic(err)
	}
	cover, err := decodeCover(encoded.Bytes())
	if err != nil {
		panic(err)
	}
	return &art{jpeg: encoded.Bytes(), cover: cover}
})

// drawDemoCover draws a sun over a striped sea, with a title. It is made to show up uneven turning: thin
// lines at several angles, hard edges far from the centre, lettering, and no symmetry to hide a jump.
func drawDemoCover() image.Image {
	const samples = 2 // each way, which smooths the edges

	title := &frame.Frame{}
	font.Draw(title, 0, 0, "LONG WAY", frame.Color{R: 255})
	font.Draw(title, 0, 8, "ROUND", frame.Color{R: 255})

	picture := image.NewRGBA(image.Rect(0, 0, demoCoverSide, demoCoverSide))
	for y := range demoCoverSide {
		for x := range demoCoverSide {
			var sum [3]float64
			for sample := range samples * samples {
				u := (float64(x) + (float64(sample%samples)+0.5)/samples) / demoCoverSide
				v := (float64(y) + (float64(sample/samples)+0.5)/samples) / demoCoverSide
				colour := demoColour(u, v, title)
				for channel := range sum {
					sum[channel] += colour[channel]
				}
			}
			level := func(channel int) uint8 { return uint8(sum[channel]/(samples*samples) + 0.5) }
			picture.SetRGBA(x, y, color.RGBA{R: level(0), G: level(1), B: level(2), A: 255})
		}
	}
	return picture
}

// demoColour is the cover's colour at a point, both coordinates running from 0 to 1 from the top left.
func demoColour(u, v float64, title *frame.Frame) [3]float64 {
	var (
		night  = [3]float64{38, 20, 110}
		dusk   = [3]float64{235, 60, 110}
		sun    = [3]float64{255, 205, 40}
		sea    = [3]float64{0, 120, 150}
		foam   = [3]float64{150, 245, 225}
		cream  = [3]float64{255, 244, 214}
		orange = [3]float64{255, 110, 20}
	)
	const (
		horizon      = 0.60
		sunX, sunY   = 0.64, 0.42
		sunRadius    = 0.19
		letterSize   = 1.0 / frame.Width // one pixel of the panel, the finest detail it can show
		titleX       = 17 * letterSize
		titleY       = 43 * letterSize
		titleColumns = 34
		titleRows    = 14
	)

	column, row := (u-titleX)/letterSize, (v-titleY)/letterSize
	if column >= -1 && column < titleColumns && row >= -1 && row < titleRows {
		// The water lies still behind the title, so that the letters stay readable
		if column >= 0 && row >= 0 && title.At(int(column), int(row)).R != 0 {
			return cream
		}
		return sea
	}

	if v > horizon {
		// Waves crowd together towards the horizon
		depth := (v - horizon) / (1 - horizon)
		if math.Mod(math.Sqrt(depth)*7+0.05*math.Sin(u*25), 1) < 0.18 {
			return foam
		}
		return sea
	}

	fromSun := math.Hypot(u-sunX, v-sunY)
	if fromSun < sunRadius {
		if v > sunY && math.Mod((v-sunY)*22, 1) < 0.3 {
			return orange
		}
		return sun
	}
	// Rays stop short of the sun, and are left out on one side so that the picture has a clear direction
	angle := math.Atan2(sunY-v, sunX-u)
	if fromSun > sunRadius+0.03 && math.Abs(angle) < 2.2 && math.Mod(angle+math.Pi, math.Pi/14) < 0.05 {
		return sun
	}

	mix := v / horizon
	var sky [3]float64
	for channel := range sky {
		sky[channel] = night[channel]*(1-mix) + dusk[channel]*mix
	}
	return sky
}
