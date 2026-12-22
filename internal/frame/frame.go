// Package frame holds one picture for the LED panel: 64 by 64 pixels, in exactly the bytes the panel
// protocol carries.
package frame

const (
	// Width is the panel's width in pixels.
	Width = 64
	// Height is the panel's height in pixels.
	Height = 64

	bytesPerPixel = 3
)

// Color is one pixel's red, green and blue, each over the full range.
type Color struct{ R, G, B uint8 }

// Scaled returns the colour dimmed to level parts of 255.
func (c Color) Scaled(level uint8) Color {
	return Mix(Color{}, c, level)
}

// Mix returns the colour between two others: alpha 0 is from, 255 is to.
func Mix(from, to Color, alpha uint8) Color {
	return Color{
		mixLevels(from.R, to.R, alpha),
		mixLevels(from.G, to.G, alpha),
		mixLevels(from.B, to.B, alpha),
	}
}

func mixLevels(from, to, alpha uint8) uint8 {
	mixed := uint32(from)*uint32(255-alpha) + uint32(to)*uint32(alpha)
	// Adding 127 rounds to the nearest level, so both ends are exact
	return uint8((mixed + 127) / 255)
}

// Frame is one picture: rows from the top, pixels from the left, three bytes (R G B) per pixel.
type Frame struct {
	Pix [Width * Height * bytesPerPixel]uint8
}

// Set colours one pixel. A pixel outside the frame is ignored, because scenes draw partly off-screen
// while they scroll.
func (f *Frame) Set(x, y int, c Color) {
	if x < 0 || x >= Width || y < 0 || y >= Height {
		return
	}
	offset := (y*Width + x) * bytesPerPixel
	f.Pix[offset], f.Pix[offset+1], f.Pix[offset+2] = c.R, c.G, c.B
}

// At returns one pixel's colour, and black for a pixel outside the frame.
func (f *Frame) At(x, y int) Color {
	if x < 0 || x >= Width || y < 0 || y >= Height {
		return Color{}
	}
	offset := (y*Width + x) * bytesPerPixel
	return Color{f.Pix[offset], f.Pix[offset+1], f.Pix[offset+2]}
}

// Fill colours every pixel.
func (f *Frame) Fill(c Color) {
	for offset := 0; offset < len(f.Pix); offset += bytesPerPixel {
		f.Pix[offset], f.Pix[offset+1], f.Pix[offset+2] = c.R, c.G, c.B
	}
}

// Clear makes every pixel black.
func (f *Frame) Clear() {
	f.Pix = [len(f.Pix)]uint8{}
}

// CopyFrom makes this frame the same picture as source.
func (f *Frame) CopyFrom(source *Frame) {
	f.Pix = source.Pix
}

// Blend makes this frame a crossfade between two others: alpha 0 is all of from, 255 is all of to.
// Either of them may be this frame.
func (f *Frame) Blend(from, to *Frame, alpha uint8) {
	toWeight := uint32(alpha)
	fromWeight := 255 - toWeight
	for offset := range f.Pix {
		mixed := uint32(from.Pix[offset])*fromWeight + uint32(to.Pix[offset])*toWeight
		// Adding 127 rounds to the nearest level, so both ends of the fade are exact
		f.Pix[offset] = uint8((mixed + 127) / 255)
	}
}

// FillRect colours the rectangle whose top left pixel is (x, y). The part outside the frame is ignored.
func (f *Frame) FillRect(x, y, width, height int, c Color) {
	left, right := max(x, 0), min(x+width, Width)
	top, bottom := max(y, 0), min(y+height, Height)

	for row := top; row < bottom; row++ {
		offset := (row*Width + left) * bytesPerPixel
		for column := left; column < right; column++ {
			f.Pix[offset], f.Pix[offset+1], f.Pix[offset+2] = c.R, c.G, c.B
			offset += bytesPerPixel
		}
	}
}

// Equal reports whether both frames hold the same picture.
func (f *Frame) Equal(other *Frame) bool {
	return f.Pix == other.Pix
}

// IsBlack reports whether no pixel is lit.
func (f *Frame) IsBlack() bool {
	for _, level := range f.Pix {
		if level != 0 {
			return false
		}
	}
	return true
}
