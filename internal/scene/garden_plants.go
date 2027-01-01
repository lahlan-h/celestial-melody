package scene

import (
	"slices"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// bloomHead is the picture of a kind of flower. Its inks are p for the petals, q for the petals in shade, l for
// where they are lightest, and c for the heart.
type bloomHead struct {
	rows []string
	// reach is how far its light falls on what stands round it.
	reach float32
}

var (
	// moonflowerHead is a wide trumpet seen from the front, the largest flower of the beds.
	moonflowerHead = bloomHead{[]string{
		"..qpq..",
		".ppppp.",
		"qpplppq",
		"pplclpp",
		"qpplppq",
		".ppppp.",
		"..qpq..",
	}, 9}
	// starflowerHead has eight narrow petals.
	starflowerHead = bloomHead{[]string{
		"p.p.p",
		".qlq.",
		"plclp",
		".qlq.",
		"p.p.p",
	}, 7}
	// primroseHead is an open cup seen from the side.
	primroseHead = bloomHead{[]string{
		"p.p.p",
		"plplp",
		"qpcpq",
		".qpq.",
	}, 6}
	// bellsHead is a spire with its bells on either side.
	bellsHead = bloomHead{[]string{
		".l.",
		".pp",
		"pp.",
		".pp",
		"pq.",
		".qp",
		"pq.",
		".qp",
	}, 7}
	// globeHead is a ball of many small flowers.
	globeHead = bloomHead{[]string{
		".plp.",
		"lpqpl",
		"pqpqp",
		"qpqpq",
		".qpq.",
	}, 7}
	// posyHead is a small flower, and speckHead one that is only a point of light among the leaves.
	posyHead  = bloomHead{[]string{".p.", "pcp", ".p."}, 5}
	speckHead = bloomHead{[]string{"q"}, 0}
	budHead   = bloomHead{[]string{".l.", "qpq", "gqg", ".g."}, 4}
)

// bloomInks are the colours of a flower.
type bloomInks struct{ petal, heart frame.Color }

// The garden's colours are the pale ones of flowers that open at night. None is pure white, which the LEDs would
// show as the brightest thing on the wall.
var (
	moonWhite  = bloomInks{frame.Color{R: 186, G: 198, B: 236}, frame.Color{R: 255, G: 206, B: 96}}
	iceBlue    = bloomInks{frame.Color{R: 84, G: 148, B: 240}, frame.Color{R: 224, G: 238, B: 255}}
	nightLilac = bloomInks{frame.Color{R: 146, G: 92, B: 236}, frame.Color{R: 255, G: 214, B: 150}}
	paleRose   = bloomInks{frame.Color{R: 232, G: 112, B: 160}, frame.Color{R: 255, G: 226, B: 170}}
	primrose   = bloomInks{frame.Color{R: 232, G: 206, B: 112}, frame.Color{R: 255, G: 168, B: 56}}
)

var (
	stemColor    = frame.Color{R: 14, G: 84, B: 52}
	gardenLeaf   = frame.Color{R: 18, G: 104, B: 62}
	gardenSprout = frame.Color{R: 26, G: 96, B: 54}
)

// bedPlace is where a flower grows: its foot, how high its heart stands above that, and what it is.
type bedPlace struct {
	x, foot, height int
	head            *bloomHead
	inks            *bloomInks
}

// bedPlaces are the places of the garden in the order they come into flower. The first are spread over the whole
// of it, near and far, so that it never grows from one side.
var bedPlaces = []bedPlace{
	{11, 62, 13, &moonflowerHead, &moonWhite},
	{53, 62, 15, &starflowerHead, &iceBlue},
	{4, 50, 7, &primroseHead, &paleRose},
	{58, 51, 9, &bellsHead, &nightLilac},
	{41, 63, 7, &primroseHead, &primrose},
	{18, 47, 5, &posyHead, &iceBlue},

	{46, 47, 5, &posyHead, &paleRose},
	{4, 63, 17, &bellsHead, &iceBlue},
	{60, 63, 11, &moonflowerHead, &nightLilac},
	{22, 63, 7, &starflowerHead, &paleRose},
	{11, 48, 8, &globeHead, &nightLilac},
	{52, 48, 7, &starflowerHead, &moonWhite},

	{32, 63, 4, &posyHead, &moonWhite},
	{17, 62, 8, &globeHead, &primrose},
	{47, 63, 10, &globeHead, &paleRose},
	{7, 46, 4, &posyHead, &primrose},
	{62, 47, 6, &primroseHead, &iceBlue},
	{27, 63, 4, &primroseHead, &nightLilac},

	{5, 63, 6, &starflowerHead, &primrose},
	{55, 63, 6, &primroseHead, &moonWhite},
	{15, 45, 3, &posyHead, &moonWhite},
	{49, 45, 3, &posyHead, &primrose},
	{36, 63, 5, &posyHead, &iceBlue},
	{0, 57, 8, &moonflowerHead, &paleRose},
}

// bloom is a flower as it stands in the garden.
type bloom struct {
	// x is the column of its foot and of its heart when the air is still, and top the row its picture begins at.
	x, top, foot int
	height       int
	picture      *stamp
	// begins is where in the sway of the air it stands.
	begins int
	light  frame.Color
	reach  float32
}

// gardenBlooms grows the flowers and after them the buds, in the order they are drawn: the furthest first.
func gardenBlooms(places []bedPlace, open, buds int) []bloom {
	var grown []bloom
	for index, place := range places[:min(len(places), open+buds)] {
		head := place.head
		if index >= open {
			head = &budHead
		}
		grown = append(grown, place.grow(head))
	}
	slices.SortStableFunc(grown, func(one, other bloom) int { return one.foot - other.foot })
	return grown
}

func (place *bedPlace) grow(head *bloomHead) bloom {
	petal := place.inks.petal
	picture := newStamp(map[byte]frame.Color{
		'p': petal, 'q': scaled(petal, 150), 'l': mixed(petal, white, 0.45), 'c': place.inks.heart, 'g': gardenLeaf,
	}, head.rows...)
	return bloom{x: place.x, foot: place.foot, height: place.height, picture: picture,
		top: place.foot - place.height - picture.height/2, begins: place.x * 23, light: petal, reach: head.reach}
}

// draw paints the flower as the air leans it, its heart the furthest and its foot not at all.
func (b *bloom) draw(f *frame.Frame, now moonlitMoment) {
	// Only a long stem carries its flower over to the next LED
	reach := float32(0.35)
	if b.height >= 10 {
		reach = 1
	}
	lean := settled(reach * now.sway(-b.begins))
	for up := range b.height {
		share := float32(up) / float32(b.height)
		layBetween(f, float32(b.x)+lean*share*share, b.foot-up, scaled(stemColor, 150+int(106*share)))
		// A pair of leaves low on the stem, which every flower tall enough has
		if b.height >= 6 && (up == b.height/3 || up == b.height/3+1) {
			out := 1 + up - b.height/3
			f.Set(b.x-out, b.foot-up, gardenLeaf)
			f.Set(b.x+out, b.foot-up, scaled(gardenLeaf, 170))
		}
	}
	left := float32(b.x-b.picture.width/2) + lean
	for _, pixel := range b.picture.pixels {
		layBetween(f, left+float32(pixel.x), b.top+int(pixel.y), pixel.c)
	}
}

// layBetween covers the two LEDs of a row that a dot between them falls on.
func layBetween(f *frame.Frame, x float32, y int, c frame.Color) {
	// Eight whole LEDs more keep the sum above nought, where cutting it off rounds it down
	shifted := int(256 * (x + 8))
	left, moved := shifted>>8-8, shifted&255
	lay(f, left, y, c, 256-moved)
	lay(f, left+1, y, c, moved)
}

// settled keeps a shift of up to one LED near whole ones for longer, where a flower is sharp, and crosses quickly
// between them, where it is not.
func settled(shift float32) float32 {
	if shift < 0 {
		return -ease(-shift)
	}
	return ease(shift)
}
