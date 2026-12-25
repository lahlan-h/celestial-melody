package spotify

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"

	"github.com/lahlan-h/celestial-melody/internal/scene"
)

// maximumCoverSide bounds the memory that decoding takes: a small file can claim an enormous picture.
const maximumCoverSide = 1024

// art is one album cover in both forms it is shown in.
type art struct {
	url   string
	jpeg  []byte
	cover *scene.Cover
}

// decodeCover turns a JPEG into the square the now-playing scene draws from.
func decodeCover(content []byte) (*scene.Cover, error) {
	size, err := jpeg.DecodeConfig(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("read the album cover: %w", err)
	}
	if size.Width > maximumCoverSide || size.Height > maximumCoverSide {
		return nil, fmt.Errorf("the album cover is %dx%d pixels, more than %d on a side",
			size.Width, size.Height, maximumCoverSide)
	}
	if size.Width == 0 || size.Height == 0 {
		return nil, errors.New("the album cover is empty")
	}
	decoded, err := jpeg.Decode(bytes.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("read the album cover: %w", err)
	}
	return scaleCover(decoded), nil
}

// scaleCover shrinks the middle square of a picture. Every pixel of the cover is the average of the area
// it stands for, because picking single pixels would lose thin lines and lettering.
func scaleCover(source image.Image) *scene.Cover {
	bounds := source.Bounds()
	side := min(bounds.Dx(), bounds.Dy())
	corner := bounds.Min.Add(image.Pt((bounds.Dx()-side)/2, (bounds.Dy()-side)/2))
	square := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(square, square.Bounds(), source, corner, draw.Src)

	// Lengths are counted in units of 1/CoverSize of a source pixel, which makes every weight a whole
	// number: a source pixel is CoverSize units wide and a cover pixel is side units wide
	cover := &scene.Cover{}
	area := side * side
	for y := range scene.CoverSize {
		for x := range scene.CoverSize {
			var sum [3]int
			for sourceY := y * side / scene.CoverSize; sourceY*scene.CoverSize < (y+1)*side; sourceY++ {
				height := overlap(y, sourceY, side)
				for sourceX := x * side / scene.CoverSize; sourceX*scene.CoverSize < (x+1)*side; sourceX++ {
					weight := height * overlap(x, sourceX, side)
					offset := square.PixOffset(sourceX, sourceY)
					for channel := range sum {
						sum[channel] += weight * int(square.Pix[offset+channel])
					}
				}
			}
			for channel, total := range sum {
				cover.Pix[(y*scene.CoverSize+x)*3+channel] = uint8((total + area/2) / area)
			}
		}
	}
	return cover
}

// overlap is the length that a cover pixel and a source pixel share along one axis.
func overlap(coverIndex, sourceIndex, side int) int {
	return min((coverIndex+1)*side, (sourceIndex+1)*scene.CoverSize) -
		max(coverIndex*side, sourceIndex*scene.CoverSize)
}
