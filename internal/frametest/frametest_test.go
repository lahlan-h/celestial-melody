package frametest

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// setFlag gives a flag another value for the length of one test.
func setFlag[T any](t *testing.T, flag *T, value T) {
	before := *flag
	*flag = value
	t.Cleanup(func() { *flag = before })
}

func colourful() *frame.Frame {
	picture := &frame.Frame{}
	for y := range frame.Height {
		for x := range frame.Width {
			picture.Set(x, y, frame.Color{R: uint8(x * 4), G: uint8(y * 4), B: uint8(x ^ y)})
		}
	}
	return picture
}

func TestAGoldenFrameWrittenUnderUpdateIsTheOneComparedWithLater(t *testing.T) {
	t.Chdir(t.TempDir())

	setFlag(t, update, true)
	Golden(t, "colourful-0000", colourful())
	if _, err := os.Stat("testdata/colourful-0000.png"); err != nil {
		t.Fatal(err)
	}

	*update = false
	Golden(t, "colourful-0000", colourful())
}

func TestAFrameUnlikeItsGoldenOneIsRefusedWithWhereItDiffers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "kept.png")
	if err := writePNG(path, asImage(colourful())); err != nil {
		t.Fatal(err)
	}
	drawn := colourful()
	drawn.Set(5, 9, frame.Color{R: 1})
	drawn.Set(6, 9, frame.Color{R: 1})

	err := compareWithPNG(path, drawn)
	if err == nil {
		t.Fatal("a frame with two pixels changed passed")
	}
	for _, part := range []string{"2 pixels", "(5,9)", "{1 0 0}", "{20 36 12 255}"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("the error %q does not say %q", err, part)
		}
	}
}

func TestAGoldenFrameThatIsMissingOrNotAFrameIsRefused(t *testing.T) {
	directory := t.TempDir()
	small, broken := filepath.Join(directory, "small.png"), filepath.Join(directory, "broken.png")
	if err := writePNG(small, image.NewNRGBA(image.Rect(0, 0, 8, 8))); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(broken, []byte("not a picture"), 0o644); err != nil {
		t.Fatal(err)
	}

	for path, reason := range map[string]string{
		filepath.Join(directory, "missing.png"): "-update", small: "want 64x64", broken: "decode",
	} {
		if err := compareWithPNG(path, colourful()); err == nil || !strings.Contains(err.Error(), reason) {
			t.Errorf("%s gives the error %v, want one that says %q", filepath.Base(path), err, reason)
		}
	}
}

func TestASheetShowsCopiesOfItsFramesInRowsOfDots(t *testing.T) {
	directory := t.TempDir()
	setFlag(t, look, directory)
	const pitch = 6

	sheet := Sheet{Columns: 2, DotPitch: pitch}
	var picture frame.Frame
	for _, level := range []uint8{100, 150, 200} {
		picture.Fill(frame.Color{R: level})
		sheet.Add(&picture)
	}
	sheet.Write(t, "three")

	file, err := os.Open(filepath.Join(directory, "three.png"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	written, err := png.Decode(file)
	if err != nil {
		t.Fatal(err)
	}

	const side = frame.Width*pitch + 12
	if size := written.Bounds().Size(); size != image.Pt(2*side+12, 2*side+12) {
		t.Fatalf("the sheet is %v, want two rows of two frames", size)
	}
	for index, level := range []uint8{100, 150, 200} {
		left, top := 12+index%2*side, 12+index/2*side
		dot := color.RGBAModel.Convert(written.At(left+pitch/2, top+pitch/2)).(color.RGBA)
		corner := color.RGBAModel.Convert(written.At(left, top)).(color.RGBA)
		// The channels that are off show as the dark LED
		if dot != (color.RGBA{R: level, G: 10, B: 12, A: 255}) || corner != (color.RGBA{A: 255}) {
			t.Errorf("frame %d has a dot of %v and %v beside it", index, dot, corner)
		}
	}
}

func TestOneAllocationInManyFramesIsCounted(t *testing.T) {
	var kept *frame.Frame
	begun := 0
	count := allocations(500, func() func() {
		begun++
		drawn := 0
		return func() {
			if drawn == 0 || drawn == 300 {
				kept = &frame.Frame{}
			}
			kept.Clear()
			drawn++
		}
	})

	if count != 2 || begun != 3 {
		t.Fatalf("%v allocations counted in %d attempts, want 2 in 3", count, begun)
	}
}

func TestAnAllocationThatDoesNotComeBackIsNotTheDrawings(t *testing.T) {
	var kept *frame.Frame
	begun := 0
	NoAllocations(t, 500, func() func() {
		begun++
		return func() {
			if begun == 1 {
				kept = &frame.Frame{}
			}
			kept.Clear()
		}
	})
}
