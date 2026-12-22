package library

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

var (
	red   = color.NRGBA{R: 200, G: 30, B: 30, A: 255}
	blue  = color.NRGBA{R: 30, G: 30, B: 200, A: 255}
	white = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	black = color.NRGBA{A: 255}
)

// painted makes an opaque picture from a function of its pixels.
func painted(width, height int, paint func(x, y int) color.Color) *image.NRGBA {
	picture := image.NewNRGBA(image.Rect(0, 0, width, height))
	for y := range height {
		for x := range width {
			picture.Set(x, y, paint(x, y))
		}
	}
	return picture
}

// halves is red on the left and blue on the right.
func halves(width, height int) *image.NRGBA {
	return painted(width, height, func(x, y int) color.Color {
		if x < width/2 {
			return red
		}
		return blue
	})
}

func asPNG(t testing.TB, picture image.Image) []byte {
	t.Helper()
	var content bytes.Buffer
	if err := png.Encode(&content, picture); err != nil {
		t.Fatal(err)
	}
	return content.Bytes()
}

func asJPEG(t testing.TB, picture image.Image) []byte {
	t.Helper()
	var content bytes.Buffer
	if err := jpeg.Encode(&content, picture, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	return content.Bytes()
}

func testdata(t testing.TB, name string) []byte {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return content
}

func mustMake(t testing.TB, content []byte) pictures {
	t.Helper()
	made, err := makePictures(t.Context(), content)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

func panelPixel(made pictures, x, y int) color.NRGBA {
	offset := (y*64 + x) * 3
	return color.NRGBA{made.panel[offset], made.panel[offset+1], made.panel[offset+2], 255}
}

func near(got, want color.Color, tolerance int) bool {
	a, b := color.NRGBAModel.Convert(got).(color.NRGBA), color.NRGBAModel.Convert(want).(color.NRGBA)
	for _, pair := range [][2]uint8{{a.R, b.R}, {a.G, b.G}, {a.B, b.B}} {
		if difference := int(pair[0]) - int(pair[1]); difference > tolerance || -difference > tolerance {
			return false
		}
	}
	return true
}

func expectPanel(t *testing.T, made pictures, x, y int, want color.Color, tolerance int) {
	t.Helper()
	if got := panelPixel(made, x, y); !near(got, want, tolerance) {
		t.Errorf("panel pixel (%d,%d) = %v, want %v within %d", x, y, got, want, tolerance)
	}
}

func decodeJPEG(t *testing.T, content []byte) image.Image {
	t.Helper()
	picture, err := jpeg.Decode(bytes.NewReader(content))
	if err != nil {
		t.Fatalf("a stored picture is not a JPEG: %v", err)
	}
	return picture
}

func TestEveryKindOfJPEGAndPNGIsRead(t *testing.T) {
	sixteenBit := image.NewNRGBA64(image.Rect(0, 0, 96, 64))
	draw.Draw(sixteenBit, sixteenBit.Rect, halves(96, 64), image.Point{}, draw.Src)
	paletted := image.NewPaletted(image.Rect(0, 0, 96, 64), color.Palette{red, blue})
	draw.Draw(paletted, paletted.Rect, halves(96, 64), image.Point{}, draw.Src)

	for name, content := range map[string][]byte{
		"baseline JPEG":    asJPEG(t, halves(96, 64)),
		"progressive JPEG": testdata(t, "progressive.jpg"),
		"8-bit PNG":        asPNG(t, halves(96, 64)),
		"16-bit PNG":       asPNG(t, sixteenBit),
		"PNG with palette": asPNG(t, paletted),
	} {
		t.Run(name, func(t *testing.T) {
			made := mustMake(t, content)
			expectPanel(t, made, 5, 32, red, 6)
			expectPanel(t, made, 58, 32, blue, 6)
		})
	}

	t.Run("CMYK JPEG", func(t *testing.T) {
		made := mustMake(t, testdata(t, "cmyk.jpg"))
		expectPanel(t, made, 5, 32, red, 8)
		expectPanel(t, made, 58, 32, blue, 8)
	})
	t.Run("grey JPEG", func(t *testing.T) {
		grey := image.NewGray(image.Rect(0, 0, 80, 80))
		draw.Draw(grey, grey.Rect, image.NewUniform(color.Gray{Y: 120}), image.Point{}, draw.Src)
		expectPanel(t, mustMake(t, asJPEG(t, grey)), 32, 32, color.Gray{Y: 120}, 2)
	})
}

func TestTransparencyBecomesUnlit(t *testing.T) {
	made := mustMake(t, asPNG(t, painted(64, 64, func(x, y int) color.Color {
		switch {
		case x < 20:
			return color.NRGBA{R: 255, G: 255, B: 255, A: 0}
		case x < 40:
			return color.NRGBA{R: 200, G: 100, B: 50, A: 128}
		default:
			return white
		}
	})))

	expectPanel(t, made, 5, 5, black, 0)
	expectPanel(t, made, 30, 5, color.NRGBA{R: 100, G: 50, B: 25, A: 255}, 1)
	expectPanel(t, made, 60, 5, white, 0)
	if got := decodeJPEG(t, made.image).At(5, 5); !near(got, black, 4) {
		t.Errorf("the image shows %v where the photo is transparent, want black", got)
	}
}

// withPNGSize makes a PNG claim another size, with a checksum that agrees.
func withPNGSize(content []byte, width, height uint32) []byte {
	content = bytes.Clone(content)
	binary.BigEndian.PutUint32(content[16:], width)
	binary.BigEndian.PutUint32(content[20:], height)
	binary.BigEndian.PutUint32(content[29:], crc32.ChecksumIEEE(content[12:29]))
	return content
}

// withJPEGSize makes a baseline JPEG claim another size.
func withJPEGSize(t testing.TB, content []byte, width, height uint16) []byte {
	t.Helper()
	content = bytes.Clone(content)
	header := bytes.Index(content, []byte{0xff, 0xc0})
	if header < 0 {
		t.Fatal("the JPEG has no baseline frame header")
	}
	binary.BigEndian.PutUint16(content[header+5:], height)
	binary.BigEndian.PutUint16(content[header+7:], width)
	return content
}

func TestWhatIsNotAnAcceptablePhotoIsRefused(t *testing.T) {
	validJPEG, validPNG := asJPEG(t, halves(96, 64)), asPNG(t, halves(96, 64))

	for name, test := range map[string]struct {
		content []byte
		want    error
	}{
		"nothing":                       {nil, ErrNotAPhoto},
		"text":                          {[]byte("<html>not a photo</html>"), ErrNotAPhoto},
		"GIF":                           {[]byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), ErrNotAPhoto},
		"WebP":                          {[]byte("RIFF\x24\x00\x00\x00WEBPVP8 "), ErrNotAPhoto},
		"PNG that starts like a JPEG":   {append([]byte("\xff\xd8\xff"), validPNG...), ErrDamagedPhoto},
		"JPEG that starts like a PNG":   {append([]byte("\x89PNG\r\n\x1a\n"), validJPEG...), ErrDamagedPhoto},
		"JPEG signature alone":          {[]byte("\xff\xd8\xff"), ErrDamagedPhoto},
		"truncated JPEG":                {validJPEG[:len(validJPEG)*2/3], ErrDamagedPhoto},
		"truncated PNG":                 {validPNG[:len(validPNG)*2/3], ErrDamagedPhoto},
		"PNG of no width":               {withPNGSize(validPNG, 0, 64), ErrDamagedPhoto},
		"JPEG of no width":              {withJPEGSize(t, validJPEG, 0, 64), ErrDamagedPhoto},
		"JPEG of no height":             {withJPEGSize(t, validJPEG, 96, 0), ErrDamagedPhoto},
		"PNG one pixel too wide":        {asPNG(t, image.NewGray(image.Rect(0, 0, 1025, 1))), ErrTooManyPixels},
		"PNG one pixel too tall":        {asPNG(t, image.NewGray(image.Rect(0, 0, 1, 1025))), ErrTooManyPixels},
		"PNG that declares 40 gigabyte": {withPNGSize(validPNG, 100_000, 100_000), ErrTooManyPixels},
		"JPEG that declares 65535":      {withJPEGSize(t, validJPEG, 65535, 65535), ErrTooManyPixels},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := makePictures(t.Context(), test.content); !errors.Is(err, test.want) {
				t.Fatalf("error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestTheLargestSideIsAccepted(t *testing.T) {
	made := mustMake(t, asPNG(t, painted(1024, 1, func(x, y int) color.Color { return red })))
	expectPanel(t, made, 0, 0, red, 0)
}

// withScans repeats the last scan of a progressive JPEG until it has the wanted number of them.
func withScans(t *testing.T, content []byte, wanted int) []byte {
	t.Helper()
	last, end := bytes.LastIndex(content, []byte{0xff, 0xda}), len(content)-2
	if last < 0 || !bytes.Equal(content[end:], []byte{0xff, 0xd9}) {
		t.Fatal("the JPEG does not end with a scan")
	}
	repeated := bytes.Repeat(content[last:end], wanted-countJPEGScans(content))
	return slices.Concat(content[:end], repeated, content[end:])
}

func TestAJPEGOfEndlessScansIsRefused(t *testing.T) {
	progressive := testdata(t, "progressive.jpg")
	mustMake(t, withScans(t, progressive, maximumScans))
	if _, err := makePictures(t.Context(), withScans(t, progressive, maximumScans+1)); !errors.Is(err, ErrDamagedPhoto) {
		t.Errorf("error = %v, want %v", err, ErrDamagedPhoto)
	}
}

func TestThePhotosOfTheDashboardAreAccepted(t *testing.T) {
	// What fitWithin in web/src/pages/photos/upload/preparePhoto.ts makes of photos of every shape
	for _, size := range []image.Point{{512, 384}, {384, 512}, {512, 512}, {512, 288}, {300, 200}, {512, 1}} {
		made := mustMake(t, asJPEG(t, realistic(size.X, size.Y)))
		if got := decodeJPEG(t, made.image).Bounds().Size(); got != size {
			t.Errorf("a photo of %v is kept as %v", size, got)
		}
	}
}

func TestTheMiddleOfAPhotoIsShown(t *testing.T) {
	// The middle square is white, what is cut off is red before it and blue after it
	inThirds := func(position int) color.Color {
		return []color.Color{red, white, blue}[position/100]
	}
	for name, photo := range map[string]image.Image{
		"wide": painted(300, 100, func(x, y int) color.Color { return inThirds(x) }),
		"tall": painted(100, 300, func(x, y int) color.Color { return inThirds(y) }),
	} {
		t.Run(name, func(t *testing.T) {
			made := mustMake(t, asPNG(t, photo))
			for _, corner := range []image.Point{{0, 0}, {63, 0}, {0, 63}, {63, 63}} {
				expectPanel(t, made, corner.X, corner.Y, white, 0)
			}
			thumbnail := decodeJPEG(t, made.thumbnail)
			for _, corner := range []image.Point{{0, 0}, {191, 0}, {0, 191}, {191, 191}} {
				if got := thumbnail.At(corner.X, corner.Y); !near(got, white, 2) {
					t.Errorf("thumbnail pixel %v = %v, want white", corner, got)
				}
			}
		})
	}
}

func TestThePicturesHaveTheirSizes(t *testing.T) {
	for _, test := range []struct{ width, height, imageWidth, imageHeight int }{
		{512, 512, 512, 512},
		{512, 341, 512, 341},
		{1000, 500, 512, 256},
		{500, 1000, 256, 512},
		{40, 30, 40, 30},
		{1024, 1, 512, 1},
	} {
		made := mustMake(t, asPNG(t, image.NewGray(image.Rect(0, 0, test.width, test.height))))
		if len(made.panel) != 64*64*3 {
			t.Errorf("%dx%d: the panel's picture has %d bytes", test.width, test.height, len(made.panel))
		}
		if got := decodeJPEG(t, made.thumbnail).Bounds().Size(); got != image.Pt(192, 192) {
			t.Errorf("%dx%d: the thumbnail is %v", test.width, test.height, got)
		}
		want := image.Pt(test.imageWidth, test.imageHeight)
		if got := decodeJPEG(t, made.image).Bounds().Size(); got != want {
			t.Errorf("%dx%d: the image is %v, want %v", test.width, test.height, got, want)
		}
	}
}

func TestDetailIsAveragedAsLight(t *testing.T) {
	// Half of the light of white is level 188, where the average of the stored values would be 128
	halfLight := color.Gray{Y: 188}

	checker := painted(512, 512, func(x, y int) color.Color {
		if (x+y)%2 == 0 {
			return white
		}
		return black
	})
	made := mustMake(t, asPNG(t, checker))
	for y := range 64 {
		for x := range 64 {
			expectPanel(t, made, x, y, halfLight, 0)
		}
	}

	// One bright pixel in each 8x8 block is 1/64 of the light, which is level 34
	points := painted(512, 512, func(x, y int) color.Color {
		if x%8 == 3 && y%8 == 5 {
			return white
		}
		return black
	})
	expectPanel(t, mustMake(t, asPNG(t, points)), 20, 40, color.Gray{Y: 34}, 0)
}

func TestEachPanelPixelIsTheAverageOfItsOwnArea(t *testing.T) {
	// 96 pixels to 64: every new pixel covers one and a half. Columns repeat white, black, black, so the
	// new ones hold 2/3 of the light, none, 2/3, ...: pixel 0 covers white and half a black one
	made := mustMake(t, asPNG(t, painted(96, 96, func(x, y int) color.Color {
		if x%3 == 0 {
			return white
		}
		return black
	})))
	twoThirds := color.Gray{Y: 213}
	for x := range 64 {
		want := color.Color(twoThirds)
		if x%2 == 1 {
			want = black
		}
		expectPanel(t, made, x, 10, want, 0)
	}
}

func TestAPhotoOfThePanelsSizeIsShownPixelForPixel(t *testing.T) {
	photo := painted(64, 64, func(x, y int) color.Color {
		return color.NRGBA{R: uint8(x * 4), G: uint8(y * 4), B: uint8(x ^ y), A: 255}
	})
	made := mustMake(t, asPNG(t, photo))
	for y := range 64 {
		for x := range 64 {
			expectPanel(t, made, x, y, photo.At(x, y), 0)
		}
	}
}

func TestAPlainColourSurvivesAnyScaling(t *testing.T) {
	for _, side := range []int{1, 7, 63, 65, 511, 1000} {
		for _, level := range []uint8{0, 1, 2, 17, 128, 254, 255} {
			want := color.Gray{Y: level}
			photo := painted(side, side, func(x, y int) color.Color { return want })
			made := mustMake(t, asPNG(t, photo))
			expectPanel(t, made, 0, 0, want, 0)
			expectPanel(t, made, 63, 63, want, 0)
		}
	}
}

func TestNothingOfTheUploadedFileIsKept(t *testing.T) {
	const secret = "GPS 37.8136S 144.9631E"
	comment := append([]byte{0xff, 0xfe, 0, byte(len(secret) + 2)}, secret...)
	original := asJPEG(t, halves(96, 64))
	content := bytes.Join([][]byte{original[:2], comment, original[2:]}, nil)

	for _, file := range mustMake(t, content).files() {
		if bytes.Contains(file.content, []byte(secret)) {
			t.Errorf("the %s file holds the comment of the uploaded photo", file.suffix)
		}
	}
}
