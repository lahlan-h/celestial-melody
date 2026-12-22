package spotify

import (
	"image"
	"image/color"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

func TestTheCoverNearest300PixelsIsChosen(t *testing.T) {
	for name, test := range map[string]struct {
		images []coverImage
		want   string
	}{
		"the usual three": {[]coverImage{{"https://a", 640}, {"https://b", 300}, {"https://c", 64}}, "https://b"},
		"no 300":          {[]coverImage{{"https://a", 640}, {"https://c", 64}}, "https://c"},
		"not over https":  {[]coverImage{{"https://a", 640}, {"http://b", 300}}, "https://a"},
		"sizes unknown":   {[]coverImage{{"https://a", 0}, {"https://b", 0}}, "https://a"},
		"none":            {nil, ""},
		"none over https": {[]coverImage{{"http://b", 300}, {"file:///etc/passwd", 300}}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got := chooseCover(test.images); got != test.want {
				t.Errorf("chose %q, want %q", got, test.want)
			}
		})
	}
}

func pixel(cover *scene.Cover, x, y int) [3]uint8 {
	return [3]uint8(cover.Pix[(y*scene.CoverSize+x)*3:])
}

func TestShrinkingAveragesAndLosesNoThinLines(t *testing.T) {
	// One white column in every four of a picture four times the cover's size
	source := image.NewRGBA(image.Rect(0, 0, 4*scene.CoverSize, 4*scene.CoverSize))
	for y := range 4 * scene.CoverSize {
		for x := range 4 * scene.CoverSize {
			source.Set(x, y, color.RGBA{A: 255})
			if x%4 == 1 {
				source.Set(x, y, color.White)
			}
		}
	}
	cover := scaleCover(source)
	for _, at := range []image.Point{{}, {X: 64, Y: 3}, {X: 127, Y: 127}} {
		if got := pixel(cover, at.X, at.Y); got != [3]uint8{64, 64, 64} {
			t.Errorf("pixel %v is %v, want a quarter of white", at, got)
		}
	}
}

func TestEverySizeKeepsAFlatColourFlat(t *testing.T) {
	for _, side := range []int{1, 64, 127, 128, 300, 301, 640} {
		source := image.NewRGBA(image.Rect(0, 0, side, side))
		for index := range source.Pix {
			source.Pix[index] = []uint8{250, 128, 3, 255}[index%4]
		}
		cover := scaleCover(source)
		for y := range scene.CoverSize {
			for x := range scene.CoverSize {
				if got := pixel(cover, x, y); got != [3]uint8{250, 128, 3} {
					t.Fatalf("from %d px, pixel %d,%d is %v", side, x, y, got)
				}
			}
		}
	}
}

func TestAWideCoverIsCutToItsMiddleSquare(t *testing.T) {
	source := image.NewRGBA(image.Rect(10, 20, 10+3*scene.CoverSize, 20+scene.CoverSize))
	for y := source.Rect.Min.Y; y < source.Rect.Max.Y; y++ {
		for x := source.Rect.Min.X; x < source.Rect.Max.X; x++ {
			level := uint8(0)
			if column := x - 10; column >= scene.CoverSize && column < 2*scene.CoverSize {
				level = 255
			}
			source.Set(x, y, color.RGBA{level, level, level, 255})
		}
	}
	cover := scaleCover(source)
	if pixel(cover, 0, 0) != [3]uint8{255, 255, 255} || pixel(cover, 127, 127) != [3]uint8{255, 255, 255} {
		t.Error("the sides of the picture are in the cover")
	}
}
