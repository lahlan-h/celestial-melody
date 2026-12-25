// Package qr draws the QR codes that take a phone to the setup hotspot and to the display's own page.
//
// It makes version 3 only (29 modules a side): at two pixels a module that is the largest code the panel holds.
// An address gets error correction level Q, which lets a phone read it although the panel's dark frame is most of
// its quiet zone. What a phone needs to join the hotspot fits only at level L.
package qr

import (
	"fmt"
	"strings"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	size = 17 + 4*3

	pixelsPerModule = 2
	margin          = (frame.Width - size*pixelsPerModule) / 2

	maskCount  = 8
	alignment  = 22
	timingLine = 6

	// How a stretch of text is stored: a mode, then its length in a number of bits that depends on the mode
	modeBits               = 4
	byteMode               = 0b0100
	byteLengthBits         = 8
	alphanumericMode       = 0b0010
	alphanumericLengthBits = 9
	// The characters that take five and a half bits instead of eight, each worth its position here
	alphanumerics = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ $%*+-./:"
)

// level is how much of a code goes to error correction. Its data is spread over blocks, each with check bytes of
// its own.
type level struct {
	format          int
	blocks          int
	blockDataBytes  int
	blockCheckBytes int
}

var (
	levelQ = level{format: 0b11, blocks: 2, blockDataBytes: 17, blockCheckBytes: 18}
	levelL = level{format: 0b01, blocks: 1, blockDataBytes: 55, blockCheckBytes: 15}
)

// dataBits is how much a code of this level holds.
func (l level) dataBits() int { return l.blocks * l.blockDataBytes * 8 }

// A code lights nearly half the panel, and at full white that is where the panel's refresh is easiest to
// see. Half as bright still scans.
var lit = frame.Color{R: 0x80, G: 0x80, B: 0x80}

// Frame draws the text as a QR code in the middle of the panel. The dark modules are the lit ones: a lit
// background was too bright for phones to scan.
func Frame(text string) (*frame.Frame, error) {
	if !Fits(text) {
		// Without the text, which may hold a password
		return nil, fmt.Errorf("a text of %d bytes is too long for a QR code of this size", len(text))
	}

	code := encode(text)
	picture := &frame.Frame{}
	for y := range size {
		for x := range size {
			if code.dark[y][x] {
				left, top := margin+x*pixelsPerModule, margin+y*pixelsPerModule
				picture.FillRect(left, top, pixelsPerModule, pixelsPerModule, lit)
			}
		}
	}
	return picture, nil
}

// Fits reports whether a code of this size holds the text. Capitals and figures take less room than the rest.
func Fits(text string) bool { return bitsFor(stretches(text)) <= levelL.dataBits() }

// modules is a QR code in the making.
type modules struct {
	dark [size][size]bool
	// function marks the modules that hold no data and are never masked: the patterns a reader finds the
	// code by, and the format information.
	function [size][size]bool
}

func (code *modules) setFunction(x, y int, dark bool) {
	code.dark[y][x] = dark
	code.function[y][x] = true
}

// encode makes the code with the mask that the standard's penalty rules prefer.
func encode(text string) *modules {
	var best *modules
	lowest := 0
	for mask := range maskCount {
		code := encodeMasked(text, mask)
		if penalty := code.penalty(); best == nil || penalty < lowest {
			best, lowest = code, penalty
		}
	}
	return best
}

func encodeMasked(text string, mask int) *modules {
	parts := stretches(text)
	correction := levelQ
	if bitsFor(parts) > levelQ.dataBits() {
		correction = levelL
	}
	code := &modules{}
	code.drawPatterns()
	code.drawFormat(correction, mask)
	code.drawData(correction.interleave(dataFor(parts, correction.dataBits()/8)), mask)
	return code
}

// stretch is a part of the text that is stored in one mode.
type stretch struct {
	text           string
	isAlphanumeric bool
}

func (part stretch) bits() int {
	if part.isAlphanumeric {
		return modeBits + alphanumericLengthBits + (len(part.text)*11+1)/2
	}
	return modeBits + byteLengthBits + len(part.text)*8
}

func bitsFor(parts []stretch) int {
	total := 0
	for _, part := range parts {
		total += part.bits()
	}
	return total
}

// stretches divides the text so that a run of alphanumerics is stored as such where that takes fewer bits than
// bytes would. For an address that is what v0.2.3's library did, and its picture is to be the same.
func stretches(text string) []stretch {
	var parts []stretch
	asBytes := 0 // where the bytes begin that have no stretch yet
	for start := 0; start < len(text); {
		end := start
		for end < len(text) && alphanumeric(text[end]) >= 0 {
			end++
		}
		if end == start {
			start++
			continue
		}

		run := stretch{text[start:end], true}
		// Kept as bytes, the run joins those on either side of it, which otherwise need a stretch each
		cost, costAsBytes := run.bits(), len(run.text)*8
		if start == asBytes {
			costAsBytes += modeBits + byteLengthBits
		}
		if end < len(text) {
			cost += modeBits + byteLengthBits
		}
		if cost < costAsBytes {
			if start > asBytes {
				parts = append(parts, stretch{text: text[asBytes:start]})
			}
			parts = append(parts, run)
			asBytes = end
		}
		start = end
	}
	if asBytes < len(text) {
		parts = append(parts, stretch{text: text[asBytes:]})
	}
	return parts
}

// dataFor packs the text into the code's data bytes, which must have room for it.
func dataFor(parts []stretch, dataBytes int) []byte {
	data := make([]byte, dataBytes)
	position := 0
	appendBits := func(value, count int) {
		for bit := count - 1; bit >= 0; bit-- {
			data[position/8] |= byte(value>>bit&1) << (7 - position%8)
			position++
		}
	}

	for _, part := range parts {
		if !part.isAlphanumeric {
			appendBits(byteMode, modeBits)
			appendBits(len(part.text), byteLengthBits)
			for _, character := range []byte(part.text) {
				appendBits(int(character), 8)
			}
			continue
		}
		appendBits(alphanumericMode, modeBits)
		appendBits(len(part.text), alphanumericLengthBits)
		rest := part.text
		for ; len(rest) >= 2; rest = rest[2:] {
			appendBits(alphanumeric(rest[0])*len(alphanumerics)+alphanumeric(rest[1]), 11)
		}
		if rest != "" {
			appendBits(alphanumeric(rest[0]), 6)
		}
	}
	// The end is marked with four bits, or with as many as there is room for
	appendBits(0, min(4, dataBytes*8-position))

	// The standard's two padding bytes, in turn
	for index, padding := (position+7)/8, byte(0xEC); index < dataBytes; index++ {
		data[index] = padding
		padding ^= 0xEC ^ 0x11
	}
	return data
}

// alphanumeric returns a character's value in alphanumeric mode, or -1 when it has none.
func alphanumeric(character byte) int {
	return strings.IndexByte(alphanumerics, character)
}

// interleave adds each block's error correction and mixes the blocks, so that damage in one place of the
// code is shared between them.
func (l level) interleave(data []byte) []byte {
	checks := make([][]byte, l.blocks)
	for block := range checks {
		checks[block] = errorCorrection(data[block*l.blockDataBytes:(block+1)*l.blockDataBytes], l.blockCheckBytes)
	}

	mixed := make([]byte, 0, l.blocks*(l.blockDataBytes+l.blockCheckBytes))
	for index := range l.blockDataBytes {
		for block := range l.blocks {
			mixed = append(mixed, data[block*l.blockDataBytes+index])
		}
	}
	for index := range l.blockCheckBytes {
		for block := range l.blocks {
			mixed = append(mixed, checks[block][index])
		}
	}
	return mixed
}

// errorCorrection is the Reed-Solomon remainder of a block of data, that many bytes long.
func errorCorrection(data []byte, length int) []byte {
	// The product of (x - 2^i), highest power first, without its leading 1
	generator := make([]byte, length)
	generator[length-1] = 1
	root := byte(1)
	for range length {
		for index := range generator {
			generator[index] = multiply(generator[index], root)
			if index+1 < length {
				generator[index] ^= generator[index+1]
			}
		}
		root = multiply(root, 2)
	}

	remainder := make([]byte, length)
	for _, value := range data {
		factor := value ^ remainder[0]
		copy(remainder, remainder[1:])
		remainder[length-1] = 0
		for index := range remainder {
			remainder[index] ^= multiply(generator[index], factor)
		}
	}
	return remainder
}

// multiply is multiplication in the field QR codes calculate in, GF(256) modulo x^8+x^4+x^3+x^2+1.
func multiply(a, b byte) byte {
	product := 0
	for bit := 7; bit >= 0; bit-- {
		product <<= 1
		if product&0x100 != 0 {
			product ^= 0x11D
		}
		if b>>bit&1 != 0 {
			product ^= int(a)
		}
	}
	return byte(product)
}

func (code *modules) drawPatterns() {
	for position := range size {
		code.setFunction(timingLine, position, position%2 == 0)
		code.setFunction(position, timingLine, position%2 == 0)
	}

	code.drawFinder(3, 3)
	code.drawFinder(size-4, 3)
	code.drawFinder(3, size-4)

	for y := -2; y <= 2; y++ {
		for x := -2; x <= 2; x++ {
			code.setFunction(alignment+x, alignment+y, max(abs(x), abs(y)) != 1)
		}
	}
}

// drawFinder draws one of the three large corner squares, with the light border that sets it apart.
func (code *modules) drawFinder(centreX, centreY int) {
	for y := centreY - 4; y <= centreY+4; y++ {
		for x := centreX - 4; x <= centreX+4; x++ {
			if x < 0 || x >= size || y < 0 || y >= size {
				continue
			}
			ring := max(abs(x-centreX), abs(y-centreY))
			code.setFunction(x, y, ring != 2 && ring != 4)
		}
	}
}

// drawFormat writes, twice, which error correction level and mask the code uses.
func (code *modules) drawFormat(correction level, mask int) {
	format := correction.format<<3 | mask
	remainder := format
	for range 10 {
		remainder = remainder<<1 ^ (remainder>>9)*0x537
	}
	// The standard's fixed pattern keeps the format from ever being all light
	bits := (format<<10 | remainder) ^ 0x5412
	bit := func(index int) bool { return bits>>index&1 != 0 }

	for index := range 15 {
		// Round the top left finder, stepping over the timing lines
		switch {
		case index < 6:
			code.setFunction(8, index, bit(index))
		case index < 8:
			code.setFunction(8, index+1, bit(index))
		case index == 8:
			code.setFunction(7, 8, bit(index))
		default:
			code.setFunction(14-index, 8, bit(index))
		}
		// Shared between the other two finders
		if index < 8 {
			code.setFunction(size-1-index, 8, bit(index))
		} else {
			code.setFunction(8, size-15+index, bit(index))
		}
	}
	// Always dark, in every QR code
	code.setFunction(8, size-8, true)
}

// drawData fills the free modules in the standard's zigzag: two columns at a time from the right, up and
// down in turn. The few modules left over stay light before masking.
func (code *modules) drawData(data []byte, mask int) {
	position := 0
	upwards := true
	for right := size - 1; right >= 1; right -= 2 {
		if right == timingLine {
			right--
		}
		for step := range size {
			y := step
			if upwards {
				y = size - 1 - step
			}
			for x := right; x > right-2; x-- {
				if code.function[y][x] {
					continue
				}
				dark := false
				if position < len(data)*8 {
					dark = data[position/8]>>(7-position%8)&1 != 0
					position++
				}
				code.dark[y][x] = dark != masked(mask, x, y)
			}
		}
		upwards = !upwards
	}
}

// masked reports whether the numbered mask of the standard inverts this module.
func masked(mask, x, y int) bool {
	switch mask {
	case 0:
		return (x+y)%2 == 0
	case 1:
		return y%2 == 0
	case 2:
		return x%3 == 0
	case 3:
		return (x+y)%3 == 0
	case 4:
		return (x/3+y/2)%2 == 0
	case 5:
		return x*y%2+x*y%3 == 0
	case 6:
		return (x*y%2+x*y%3)%2 == 0
	default:
		return ((x+y)%2+x*y%3)%2 == 0
	}
}

// penalty scores how hard the code is to read by the four rules of the standard; lower is better.
func (code *modules) penalty() int {
	total := 0
	darkModules := 0
	row := func(line, position int) bool { return code.dark[line][position] }
	column := func(line, position int) bool { return code.dark[position][line] }

	for line := range size {
		total += linePenalty(line, row) + linePenalty(line, column)
	}

	for y := range size {
		for x := range size {
			if code.dark[y][x] {
				darkModules++
			}
			if x > 0 && y > 0 &&
				code.dark[y][x] == code.dark[y][x-1] &&
				code.dark[y][x] == code.dark[y-1][x] &&
				code.dark[y][x] == code.dark[y-1][x-1] {
				total += 3
			}
		}
	}

	// Ten for every five per cent that the share of dark modules is away from half
	fivePercents := (darkModules*20 + size*size - 1) / (size * size)
	return total + abs(fivePercents-10)*10
}

// linePenalty scores one row or column: runs of five or more alike, and anything that looks like a finder.
func linePenalty(line int, dark func(line, position int) bool) int {
	const (
		window         = 1<<11 - 1
		finderThenGap  = 0b10111010000
		gapThenFinder  = 0b00001011101
		finderPenalty  = 40
		longRun        = 5
		longRunPenalty = 3
	)

	total, run, recent := 0, 0, 0
	for position := range size {
		if position > 0 && dark(line, position) == dark(line, position-1) {
			run++
		} else {
			run = 1
		}
		if run == longRun {
			total += longRunPenalty
		} else if run > longRun {
			total++
		}

		recent = recent << 1 & window
		if dark(line, position) {
			recent |= 1
		}
		if position >= 10 && (recent == finderThenGap || recent == gapThenFinder) {
			total += finderPenalty
		}
	}
	return total
}

func abs(value int) int {
	return max(value, -value)
}
