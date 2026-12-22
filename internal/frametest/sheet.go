package frametest

import (
	"flag"
	"image"
	"image/color"
	"path/filepath"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

var look = flag.String("look", "", "write contact sheets into this directory, to look at")

// SkipUnlessLooking skips a test that only draws contact sheets, unless -look says where to put them. The
// directory is the container's, where the repository is /src:
//
//	dev/go test ./internal/scene -run TestContactSheets -look /src/build/look
func SkipUnlessLooking(t testing.TB) {
	t.Helper()
	if *look == "" {
		t.Skip("no -look directory given")
	}
}

// Sheet lays frames out in rows on one picture, each LED a round dot as on the panel.
type Sheet struct {
	// Columns is how many frames there are in a row.
	Columns int
	// DotPitch is the width in pixels that each LED takes.
	DotPitch int

	frames []*frame.Frame
}

// Add puts a copy of the frame after the others.
func (s *Sheet) Add(picture *frame.Frame) {
	kept := *picture
	s.frames = append(s.frames, &kept)
}

// Write saves the sheet as <name>.png in the -look directory. Every package writes into the same one, so the
// name must say what is drawn.
func (s *Sheet) Write(t testing.TB, name string) {
	t.Helper()
	if *look == "" {
		t.Fatal("there is no -look directory to write a contact sheet into: call SkipUnlessLooking first")
	}
	if err := writePNG(filepath.Join(*look, name+".png"), s.image()); err != nil {
		t.Fatal(err)
	}
}

func (s *Sheet) image() image.Image {
	const gap = 12
	side := frame.Width*s.DotPitch + gap
	rows := (len(s.frames) + s.Columns - 1) / s.Columns
	canvas := image.NewRGBA(image.Rect(0, 0, s.Columns*side+gap, rows*side+gap))
	for offset := 0; offset < len(canvas.Pix); offset += 4 {
		copy(canvas.Pix[offset:], []uint8{44, 46, 52, 255})
	}

	for index, picture := range s.frames {
		left, top := gap+index%s.Columns*side, gap+index/s.Columns*side
		for y := range frame.Height * s.DotPitch {
			for x := range frame.Width * s.DotPitch {
				canvas.SetRGBA(left+x, top+y, s.dotColor(picture, x, y))
			}
		}
	}
	return canvas
}

func (s *Sheet) dotColor(picture *frame.Frame, x, y int) color.RGBA {
	// Twice the distance from the middle of the dot, which falls between pixels
	fromCentreX, fromCentreY := 2*(x%s.DotPitch)+1-s.DotPitch, 2*(y%s.DotPitch)+1-s.DotPitch
	if fromCentreX*fromCentreX+fromCentreY*fromCentreY > s.DotPitch*s.DotPitch {
		return color.RGBA{A: 255}
	}
	led := picture.At(x/s.DotPitch, y/s.DotPitch)
	return color.RGBA{R: max(led.R, 10), G: max(led.G, 10), B: max(led.B, 12), A: 255}
}
