package library

import (
	"bytes"
	"context"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"sync"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	// maximumSide is twice what the dashboard sends. It is what bounds the memory a photo takes to unpack: a
	// progressive JPEG or a 16-bit PNG needs many times that of an ordinary photo of its size.
	maximumSide = 1024
	// maximumScans is ten times what a progressive JPEG usually has. Each scan makes the decoder walk the whole
	// photo again, and one of a few bytes is enough for that.
	maximumScans = 100
	// decodingLimit is many times what the device needs for the dashboard's photos.
	decodingLimit = 10 * time.Second

	thumbnailSide = 192
	imageLongSide = 512

	storedQuality = 85
)

// pictures is what the library keeps of a photo. The uploaded bytes are not kept, so neither is the place
// and the time that a camera writes into them.
//
// The panel and the thumbnail are square, and show the middle of the photo: a wide one loses as much on
// the left as on the right, a tall one as much at the top as at the bottom. The two show the same square,
// so the thumbnail tells the owner what the panel will show.
type pictures struct {
	// panel is the bytes of a frame.Frame, which is also the format of the .frame file.
	panel     []byte
	thumbnail []byte
	image     []byte
}

type pictureFile struct {
	suffix  string
	content []byte
}

func (pictures pictures) files() []pictureFile {
	return []pictureFile{
		{frameSuffix, pictures.panel},
		{thumbnailSuffix, pictures.thumbnail},
		{imageSuffix, pictures.image},
	}
}

// format is an image format the library accepts, recognised by the bytes every file of it starts with.
type format struct {
	signature  string
	readConfig func(io.Reader) (image.Config, error)
	decode     func(io.Reader) (image.Image, error)
	// countScans says how often the decoder has to walk the whole photo at most.
	countScans func(content []byte) int
}

var formats = []format{
	{"\xff\xd8\xff", jpeg.DecodeConfig, jpeg.Decode, countJPEGScans},
	{"\x89PNG\r\n\x1a\n", png.DecodeConfig, png.Decode, func([]byte) int { return 1 }},
}

// countJPEGScans counts the marker that starts a scan. In the data of a scan those two bytes never follow each
// other; in a comment or a colour profile they may, which makes the count a little too high and never too low.
func countJPEGScans(content []byte) int {
	return bytes.Count(content, []byte{0xff, 0xda})
}

// makePictures stops with an error once the context has ended.
func makePictures(ctx context.Context, content []byte) (pictures, error) {
	photo, err := decodePhoto(ctx, content)
	if err != nil {
		return pictures{}, err
	}

	bounds := photo.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	side := min(width, height)
	corner := bounds.Min.Add(image.Pt((width-side)/2, (height-side)/2))
	middle := image.Rectangle{Min: corner, Max: corner.Add(image.Pt(side, side))}

	var made pictures
	panel := resize(photo, middle, frame.Width, frame.Height)
	made.panel = make([]byte, 0, len(frame.Frame{}.Pix))
	for offset := 0; offset < len(panel.Pix); offset += 4 {
		made.panel = append(made.panel, panel.Pix[offset:offset+3]...)
	}
	if made.thumbnail, err = encode(resize(photo, middle, thumbnailSide, thumbnailSide)); err != nil {
		return pictures{}, err
	}

	// Never enlarged: a small photo stays its own size
	scale := min(1, float64(imageLongSide)/float64(max(width, height)))
	imageWidth := max(1, int(math.Round(float64(width)*scale)))
	imageHeight := max(1, int(math.Round(float64(height)*scale)))
	made.image, err = encode(resize(photo, bounds, imageWidth, imageHeight))
	return made, err
}

func decodePhoto(ctx context.Context, content []byte) (image.Image, error) {
	for _, format := range formats {
		if !bytes.HasPrefix(content, []byte(format.signature)) {
			continue
		}
		// Before anything is unpacked, because a few kilobytes can declare gigabytes of pixels
		config, err := format.readConfig(bytes.NewReader(content))
		if err != nil || config.Width < 1 || config.Height < 1 {
			return nil, ErrDamagedPhoto
		}
		if config.Width > maximumSide || config.Height > maximumSide {
			return nil, ErrTooManyPixels
		}
		if format.countScans(content) > maximumScans {
			return nil, ErrDamagedPhoto
		}
		photo, err := format.decode(stoppableReader{ctx, bytes.NewReader(content)})
		if err != nil {
			return nil, ErrDamagedPhoto
		}
		return photo, nil
	}
	return nil, ErrNotAPhoto
}

// stoppableReader fails once its context has ended. A decoder cannot be stopped in any other way, and reads
// its photo a few kilobytes at a time.
type stoppableReader struct {
	ctx    context.Context
	source io.Reader
}

func (reader stoppableReader) Read(buffer []byte) (int, error) {
	if err := reader.ctx.Err(); err != nil {
		return 0, err
	}
	return reader.source.Read(buffer)
}

func encode(picture image.Image) ([]byte, error) {
	var content bytes.Buffer
	err := jpeg.Encode(&content, picture, &jpeg.Options{Quality: storedQuality})
	return content.Bytes(), err
}

// resize scales the part of the photo inside crop. Each new pixel is the average of the area it covers,
// taken in linear light: averaging the stored values instead would make fine bright detail, such as
// lights at night, come out too dark. What is transparent turns black, which on the panel is unlit.
func resize(photo image.Image, crop image.Rectangle, width, height int) *image.RGBA {
	const channels = 3
	toLinear, fromLinear := lightTables()

	// One row of the photo at a time is unpacked, so that a large photo is not in memory twice
	source := image.NewRGBA(image.Rect(0, 0, crop.Dx(), 1))
	narrowed := make([]float32, width*channels)
	narrowedRow := -1
	narrow := func(row int) {
		draw.Draw(source, source.Rect, photo, image.Pt(crop.Min.X, crop.Min.Y+row), draw.Src)
		clear(narrowed)
		for x := range width {
			target := narrowed[x*channels : x*channels+channels]
			forEachCovered(x, crop.Dx(), width, func(column int, share float32) {
				pixel := source.Pix[column*4 : column*4+channels]
				target[0] += share * toLinear[pixel[0]]
				target[1] += share * toLinear[pixel[1]]
				target[2] += share * toLinear[pixel[2]]
			})
		}
		narrowedRow = row
	}

	resized := image.NewRGBA(image.Rect(0, 0, width, height))
	sum := make([]float32, width*channels)
	for y := range height {
		clear(sum)
		forEachCovered(y, crop.Dy(), height, func(row int, share float32) {
			// Two neighbours that share a row ask for it one after the other
			if row != narrowedRow {
				narrow(row)
			}
			for position, level := range narrowed {
				sum[position] += share * level
			}
		})
		for x := range width {
			pixel := resized.Pix[resized.PixOffset(x, y):]
			for channel := range channels {
				pixel[channel] = fromLinear[int(min(sum[x*channels+channel]+0.5, brightest))]
			}
			pixel[3] = 255
		}
	}
	return resized
}

// forEachCovered visits the pixels of a row of `from` that the pixel at position covers when the row is
// drawn `to` pixels wide, with the share each has in it. The shares add up to one.
func forEachCovered(position, from, to int, visit func(covered int, share float32)) {
	// In units of 1/to of a pixel everything is a whole number
	start, end := position*from, (position+1)*from
	for covered := start / to; covered*to < end; covered++ {
		overlap := min(end, (covered+1)*to) - max(start, covered*to)
		visit(covered, float32(overlap)/float32(from))
	}
}

// brightest is full brightness in the linear scale of lightTables.
const brightest = 65535

// lightTables convert between the levels in an image, which are sRGB, and amounts of light. The scale is
// fine enough that every level survives there and back.
var lightTables = sync.OnceValues(func() (*[256]float32, *[brightest + 1]uint8) {
	toLinear, fromLinear := new([256]float32), new([brightest + 1]uint8)
	for level := range toLinear {
		value := float64(level) / 255
		if value <= 0.04045 {
			value /= 12.92
		} else {
			value = math.Pow((value+0.055)/1.055, 2.4)
		}
		toLinear[level] = float32(value * brightest)
	}
	for light := range fromLinear {
		value := float64(light) / brightest
		if value <= 0.0031308 {
			value *= 12.92
		} else {
			value = 1.055*math.Pow(value, 1/2.4) - 0.055
		}
		fromLinear[light] = uint8(math.Round(value * 255))
	}
	return toLinear, fromLinear
})
