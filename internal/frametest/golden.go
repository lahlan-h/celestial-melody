// Package frametest is what the tests of anything that draws have in common: golden frames, contact sheets
// to look at, and the proof that drawing allocates nothing. Only tests import it, because it adds the flags
// -update and -look to the program it is part of. They are declared here and nowhere else, so that
//
//	dev/go test ./internal/scene ./internal/special -update
//
// means the same in every package named. A package whose tests do not import this one refuses the flags.
package frametest

import (
	"errors"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

var update = flag.Bool("update", false, "rewrite the golden frames under testdata from what is drawn now")

// Golden fails the test unless the frame is the picture kept as testdata/<name>.png in the package under
// test. Under -update it keeps the frame as that picture instead.
func Golden(t testing.TB, name string, drawn *frame.Frame) {
	t.Helper()
	path := filepath.Join("testdata", name+".png")
	if *update {
		if err := writePNG(path, asImage(drawn)); err != nil {
			t.Fatal(err)
		}
		return
	}
	if err := compareWithPNG(path, drawn); err != nil {
		t.Fatal(err)
	}
}

func compareWithPNG(path string, drawn *frame.Frame) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("%w (run the tests with -update to write the golden frames)", err)
	}
	defer file.Close()

	golden, err := png.Decode(file)
	if err != nil {
		return fmt.Errorf("decode %s: %w", path, err)
	}
	if size := golden.Bounds().Size(); size != image.Pt(frame.Width, frame.Height) {
		return fmt.Errorf("%s is %v, want %dx%d", path, size, frame.Width, frame.Height)
	}

	different, first := 0, ""
	for y := range frame.Height {
		for x := range frame.Width {
			want := color.NRGBAModel.Convert(golden.At(x, y)).(color.NRGBA)
			got := drawn.At(x, y)
			if want == (color.NRGBA{R: got.R, G: got.G, B: got.B, A: 255}) {
				continue
			}
			if different == 0 {
				first = fmt.Sprintf("the first is (%d,%d), drawn as %v and kept as %v", x, y, got, want)
			}
			different++
		}
	}
	if different > 0 {
		return fmt.Errorf("%d pixels differ from %s: %s", different, path, first)
	}
	return nil
}

func asImage(picture *frame.Frame) image.Image {
	rendered := image.NewNRGBA(image.Rect(0, 0, frame.Width, frame.Height))
	for y := range frame.Height {
		for x := range frame.Width {
			pixel := picture.At(x, y)
			rendered.SetNRGBA(x, y, color.NRGBA{R: pixel.R, G: pixel.G, B: pixel.B, A: 255})
		}
	}
	return rendered
}

func writePNG(path string, picture image.Image) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	return errors.Join(png.Encode(file, picture), file.Close())
}
