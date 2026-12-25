package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// gait is an animal's walk and how it looks while it waits.
type gait struct {
	walk []looks
	rest looks
}

var foxGait = func() gait {
	inks := map[byte]frame.Color{'o': {R: 255, G: 104, B: 16}, 'd': {R: 84, G: 30, B: 12}, 'w': {R: 255, G: 236, B: 206},
		'k': {R: 24, G: 12, B: 12}, 's': {R: 206, G: 70, B: 10}}
	body := func(legs string) looks {
		return newLooks(inks,
			"..........o.o..",
			"..........ooo..",
			"ww.......oooko.",
			"wooo.oooooooowk",
			".ooooooooooww..",
			"...ssssssoo....",
			legs)
	}
	return gait{
		walk: []looks{body("...d.d...d.d..."), body("....dd....dd..."), body("...d.d...d.d..."), body("..d...d.d...d..")},
		rest: newLooks(inks,
			".........o.o...",
			".........ooo...",
			"........okoko..",
			".....ooooowoo..",
			"wooooooooowkw..",
			"ww.ssssssoww...",
			"...d.d...d.d..."),
	}
}()

var hareGait = func() gait {
	inks := map[byte]frame.Color{'b': {R: 214, G: 158, B: 96}, 's': {R: 156, G: 104, B: 58}, 'w': {R: 255, G: 244, B: 226},
		'k': {R: 24, G: 12, B: 12}, 'p': {R: 240, G: 150, B: 130}}
	stretched := newLooks(inks,
		".....bp...",
		"......bbb.",
		".bbbbbbbkb",
		"wbbbbbbbb.",
		".ss.....s.",
		"s........s")
	gathered := newLooks(inks,
		"......b.p.",
		"......bbb.",
		"..bbbbbbkb",
		"wbbbbbbbb.",
		"..ssb.ss..",
		"...ss.s...")
	return gait{
		walk: []looks{gathered, stretched},
		rest: newLooks(inks,
			".....b.p..",
			".....b.p..",
			".....bbb..",
			".....bkbb.",
			"....bbbb..",
			"..bbbbww..",
			".bbbbbww..",
			"wbbsbbbs.."),
	}
}()

// smallWings and wideWings are birds in flight, of a back, a breast and wings.
func smallWings(back, breast, wing frame.Color) []looks {
	inks := map[byte]frame.Color{'b': back, 'r': breast, 'w': wing}
	level := newLooks(inks, ".....", ".....", "bwwbb", ".rrr.", ".....")
	return []looks{newLooks(inks, "ww...", ".ww..", "bbwbb", ".rrr.", "....."), level,
		newLooks(inks, ".....", ".....", "bbwbb", ".wwr.", "ww..."), level}
}

func wideWings(back, breast, wing frame.Color) []looks {
	inks := map[byte]frame.Color{'b': back, 'r': breast, 'w': wing}
	level := newLooks(inks, "........", ".wwww...", "bbbbbbbb", "...rrr..", "........")
	return []looks{
		newLooks(inks, ".ww.....", "..www...", "bbbwwbbb", "...rrr..", "........"), level,
		newLooks(inks, "........", "........", "bbbbbbbb", "..wwwr..", "..ww...."), level,
	}
}

// perching is a small bird on a branch, which looks this way and that and hops about.
type perching struct {
	begins, long int
	x, y         int
	looks        looks
}

func (p *perching) draw(f *frame.Frame, g *glade, air *gladeAir) {
	since := air.step - p.begins
	if since < 0 || since >= p.long {
		return
	}
	turn := since / 24 % 5
	lift := 0
	if since%72 < 5 {
		lift = 1
	}
	g.show(f, p.looks.facing(turn == 1 || turn == 3), p.x, p.y-lift, frame.Height, 256)
}

func perchedBird(back, breast frame.Color) looks {
	return newLooks(map[byte]frame.Color{'b': back, 'r': breast, 'k': {R: 20, G: 12, B: 12}, 'y': {R: 255, G: 190, B: 60}},
		"..bb.",
		"..bky",
		".brr.",
		"bbrr.",
		"b.k..")
}

func capInks(top frame.Color) map[byte]frame.Color {
	return map[byte]frame.Color{'c': top, 'd': scaled(top, 170), 'w': {R: 255, G: 250, B: 230}, 's': {R: 235, G: 214, B: 176}}
}

func tallMushroom(top frame.Color) *stamp {
	return newStamp(capInks(top), "..cc..", ".cwcc.", "cccwcc", "dwdddd", "..ss..", "..ss..")
}

func smallMushroom(top frame.Color) *stamp {
	return newStamp(capInks(top), ".cc.", "cwcc", "dddd", ".ss.")
}

// farDeerGait is a stag far off, in the colour that the haze leaves of it.
func farDeerGait(coat frame.Color) gait {
	inks := map[byte]frame.Color{'d': coat, 'a': scaled(coat, 150), 'w': mixed(coat, frame.Color{R: 255, G: 240, B: 180}, 0.7)}
	body := func(legs string) looks {
		return newLooks(inks, ".....a.a", ".....aa.", "......dd", "wddddd..", ".ddddd..", legs, legs)
	}
	return gait{walk: []looks{body(".d.d.d.."), body("..dd.d.."), body(".d..dd..")},
		rest: newLooks(inks, "........", "........", "wddddd..", ".dddddd.", ".d.d.da.", ".d.d.ddd")}
}
