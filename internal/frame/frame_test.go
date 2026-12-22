package frame

import (
	"math"
	"testing"
)

var (
	red   = Color{255, 0, 0}
	white = Color{255, 255, 255}
)

func TestSetStoresRowMajorRedGreenBlueBytes(t *testing.T) {
	var picture Frame
	picture.Set(2, 1, Color{10, 20, 30})

	offset := (1*Width + 2) * 3
	if got := [3]uint8(picture.Pix[offset : offset+3]); got != [3]uint8{10, 20, 30} {
		t.Fatalf("bytes at pixel (2,1) = %v, want [10 20 30]", got)
	}
	if got := picture.At(2, 1); got != (Color{10, 20, 30}) {
		t.Fatalf("At(2,1) = %v, want {10 20 30}", got)
	}
}

func TestPixelsOutsideTheFrameAreIgnored(t *testing.T) {
	outside := []struct{ x, y int }{
		{-1, 0}, {0, -1}, {Width, 0}, {0, Height}, {-1000, -1000}, {Width + 1000, Height + 1000},
	}

	var picture Frame
	for _, pixel := range outside {
		picture.Set(pixel.x, pixel.y, white)

		if !picture.IsBlack() {
			t.Fatalf("Set(%d,%d) lit a pixel inside the frame", pixel.x, pixel.y)
		}
		if got := picture.At(pixel.x, pixel.y); got != (Color{}) {
			t.Fatalf("At(%d,%d) = %v, want black", pixel.x, pixel.y, got)
		}
	}
}

func TestTheCornersAreInsideTheFrame(t *testing.T) {
	corners := []struct{ x, y int }{{0, 0}, {Width - 1, 0}, {0, Height - 1}, {Width - 1, Height - 1}}

	var picture Frame
	for _, corner := range corners {
		picture.Set(corner.x, corner.y, red)

		if got := picture.At(corner.x, corner.y); got != red {
			t.Fatalf("At(%d,%d) = %v after Set, want %v", corner.x, corner.y, got, red)
		}
	}
}

func TestFillColoursEveryPixelAndClearBlacksThemOut(t *testing.T) {
	var picture Frame
	picture.Fill(Color{1, 2, 3})

	for y := range Height {
		for x := range Width {
			if got := picture.At(x, y); got != (Color{1, 2, 3}) {
				t.Fatalf("At(%d,%d) = %v after Fill, want {1 2 3}", x, y, got)
			}
		}
	}
	if picture.IsBlack() {
		t.Fatal("IsBlack is true for a filled frame")
	}

	picture.Clear()
	if !picture.IsBlack() {
		t.Fatal("IsBlack is false after Clear")
	}
}

func TestIsBlackSeesASingleDimChannel(t *testing.T) {
	var picture Frame
	picture.Set(Width-1, Height-1, Color{0, 0, 1})

	if picture.IsBlack() {
		t.Fatal("IsBlack is true with one pixel lit")
	}
}

func TestCopyFromAndEqual(t *testing.T) {
	var source, copied Frame
	source.Set(5, 6, red)

	if source.Equal(&copied) {
		t.Fatal("Equal is true for different pictures")
	}

	copied.CopyFrom(&source)
	if !source.Equal(&copied) {
		t.Fatal("Equal is false after CopyFrom")
	}

	copied.Set(0, 0, white)
	if source.At(0, 0) != (Color{}) {
		t.Fatal("changing the copy changed the source")
	}
}

func TestBlendIsExactAtBothEnds(t *testing.T) {
	var from, to, blended Frame
	// Every pairing of levels appears somewhere in these two frames
	for offset := range from.Pix {
		from.Pix[offset] = uint8(offset)
		to.Pix[offset] = uint8(offset / 256 * 37)
	}

	blended.Blend(&from, &to, 0)
	if !blended.Equal(&from) {
		t.Fatal("alpha 0 is not exactly the frame faded from")
	}

	blended.Blend(&from, &to, 255)
	if !blended.Equal(&to) {
		t.Fatal("alpha 255 is not exactly the frame faded to")
	}
}

func TestBlendRoundsToTheNearestLevel(t *testing.T) {
	cases := []struct {
		name     string
		from, to uint8
		alpha    uint8
		want     uint8
	}{
		{"black to white, just under half way", 0, 255, 127, 127},
		{"black to white, just over half way", 0, 255, 128, 128},
		{"white to black, just over half way", 255, 0, 128, 127},
		{"between two near levels rounds up from .502", 10, 11, 128, 11},
		{"between two near levels rounds down from .498", 10, 11, 127, 10},
		{"a quarter of the way", 100, 200, 64, 125},
		{"the same level stays put", 96, 96, 77, 96},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var from, to, blended Frame
			from.Fill(Color{test.from, test.from, test.from})
			to.Fill(Color{test.to, test.to, test.to})

			blended.Blend(&from, &to, test.alpha)

			if got := blended.At(31, 31); got != (Color{test.want, test.want, test.want}) {
				t.Fatalf("blend = %d, want %d", got.R, test.want)
			}
		})
	}
}

func TestBlendMatchesExactArithmeticForEveryAlpha(t *testing.T) {
	var from, to, blended Frame
	for offset := range from.Pix {
		from.Pix[offset] = uint8(offset * 7)
		to.Pix[offset] = uint8(offset / 3)
	}

	for alpha := 0; alpha <= 255; alpha++ {
		blended.Blend(&from, &to, uint8(alpha))

		for offset := range blended.Pix {
			start, end := float64(from.Pix[offset]), float64(to.Pix[offset])
			exact := (start*float64(255-alpha) + end*float64(alpha)) / 255
			if want := uint8(math.Round(exact)); blended.Pix[offset] != want {
				t.Fatalf("alpha %d, from %v to %v: blend = %d, want %d",
					alpha, start, end, blended.Pix[offset], want)
			}
		}
	}
}

func TestBlendMayWriteOverOneOfItsSources(t *testing.T) {
	var from, to, want Frame
	from.Fill(Color{0, 100, 200})
	to.Fill(Color{200, 100, 0})
	want.Blend(&from, &to, 128)

	from.Blend(&from, &to, 128)

	if !from.Equal(&want) {
		t.Fatal("blending into the frame faded from gave a different picture")
	}
}

func TestFillRect(t *testing.T) {
	cases := []struct {
		name                string
		x, y, width, height int
		wantLit             int
	}{
		{"inside the frame", 10, 20, 5, 4, 20},
		{"the whole frame", 0, 0, Width, Height, Width * Height},
		{"hanging off the top left", -2, -3, 5, 5, 3 * 2},
		{"hanging off the bottom right", Width - 2, Height - 1, 10, 10, 2 * 1},
		{"larger than the frame", -10, -10, 200, 200, Width * Height},
		{"wholly outside", Width, 0, 5, 5, 0},
		{"wholly above", 0, -5, 5, 5, 0},
		{"no width", 10, 10, 0, 5, 0},
		{"negative height", 10, 10, 5, -5, 0},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var picture Frame
			picture.FillRect(test.x, test.y, test.width, test.height, red)

			lit := 0
			for y := range Height {
				for x := range Width {
					inside := x >= test.x && x < test.x+test.width && y >= test.y && y < test.y+test.height
					switch got := picture.At(x, y); {
					case inside && got != red:
						t.Fatalf("pixel (%d,%d) inside the rectangle is %v", x, y, got)
					case !inside && got != (Color{}):
						t.Fatalf("pixel (%d,%d) outside the rectangle is %v", x, y, got)
					case inside:
						lit++
					}
				}
			}
			if lit != test.wantLit {
				t.Fatalf("%d pixels lit, want %d", lit, test.wantLit)
			}
		})
	}
}

func TestDrawingDoesNotAllocate(t *testing.T) {
	var picture, from, to Frame
	to.Fill(white)

	allocations := testing.AllocsPerRun(20, func() {
		picture.Clear()
		picture.Fill(red)
		picture.Set(1, 1, white)
		picture.FillRect(-3, 4, 20, 20, white)
		picture.Blend(&from, &to, 99)
		picture.CopyFrom(&to)
		_ = picture.Equal(&to)
		_ = picture.IsBlack()
		_ = picture.At(3, 3)
	})

	if allocations != 0 {
		t.Fatalf("drawing allocated %v times a run, want 0", allocations)
	}
}

func TestMixIsExactAtBothEndsAndRoundsBetween(t *testing.T) {
	from, to := Color{0, 100, 255}, Color{255, 100, 10}

	cases := []struct {
		alpha uint8
		want  Color
	}{
		{0, from},
		{255, to},
		{128, Color{128, 100, 132}},
	}
	for _, test := range cases {
		if got := Mix(from, to, test.alpha); got != test.want {
			t.Errorf("Mix at %d = %v, want %v", test.alpha, got, test.want)
		}
	}
}

func TestScaledDimsTowardsBlack(t *testing.T) {
	bright := Color{255, 128, 1}

	if got := bright.Scaled(255); got != bright {
		t.Errorf("Scaled(255) = %v, want %v", got, bright)
	}
	if got := bright.Scaled(0); got != (Color{}) {
		t.Errorf("Scaled(0) = %v, want black", got)
	}
	if got, want := bright.Scaled(128), (Color{128, 64, 1}); got != want {
		t.Errorf("Scaled(128) = %v, want %v", got, want)
	}
}
