package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// The animals, birds and fish of the lived-in woodlands, which pass through and live nowhere in particular.

// woodlandBeast is an animal as it looks while it moves and while it stands, to the right and to the left.
type woodlandBeast struct {
	moving, movingLeft     []*stamp
	standing, standingLeft *stamp
	// stepsPerPose is the pace, and hop how high it leaves the ground once in every round of its poses.
	stepsPerPose int
	hop          float32
}

// newWoodlandBeast paints an animal, facing right, as it stands and then in each pose it moves through. The
// light is what falls on it, with 255 for the full of a colour.
func newWoodlandBeast(light frame.Color, stepsPerPose int, hop float32, inks map[byte]frame.Color, standing []string,
	moving ...[]string) *woodlandBeast {
	lit := map[byte]frame.Color{}
	for name, ink := range inks {
		lit[name] = frame.Color{R: uint8(int(ink.R) * int(light.R) / 255), G: uint8(int(ink.G) * int(light.G) / 255),
			B: uint8(int(ink.B) * int(light.B) / 255)}
	}
	beast := &woodlandBeast{stepsPerPose: stepsPerPose, hop: hop, standing: newStamp(lit, standing...)}
	beast.standingLeft = mirroredWoodlandStamp(beast.standing)
	for _, pose := range moving {
		picture := newStamp(lit, pose...)
		beast.moving = append(beast.moving, picture)
		beast.movingLeft = append(beast.movingLeft, mirroredWoodlandStamp(picture))
	}
	return beast
}

func mirroredWoodlandStamp(picture *stamp) *stamp {
	mirrored := &stamp{width: picture.width, height: picture.height}
	for _, pixel := range picture.pixels {
		mirrored.pixels = append(mirrored.pixels, stampPixel{int8(picture.width-1) - pixel.x, pixel.y, pixel.c})
	}
	return mirrored
}

// woodlandWaypoint is where an animal is at a step, by the middle of its feet.
type woodlandWaypoint struct {
	step int
	x, y float32
}

// woodlandJourney takes an animal through the picture. It is seen from its first waypoint to its last, and
// stands still between two that are the same place.
type woodlandJourney struct {
	beast *woodlandBeast
	way   []woodlandWaypoint
}

func (j *woodlandJourney) draw(f *frame.Frame, step int) {
	if step < j.way[0].step || step >= j.way[len(j.way)-1].step {
		return
	}
	leg := 0
	for step >= j.way[leg+1].step {
		leg++
	}
	from, to := j.way[leg], j.way[leg+1]
	share := float32(step-from.step) / float32(to.step-from.step)
	x, y := from.x+(to.x-from.x)*share, from.y+(to.y-from.y)*ease(share)

	heading := to.x - from.x
	stands := heading == 0 && to.y == from.y
	if stands && leg > 0 {
		heading = from.x - j.way[leg-1].x
	}
	picture, poses := j.beast.standing, j.beast.moving
	if heading < 0 {
		picture, poses = j.beast.standingLeft, j.beast.movingLeft
	}
	if !stands {
		round := j.beast.stepsPerPose * len(poses)
		picture = poses[step%round/j.beast.stepsPerPose]
		y -= j.beast.hop * max(0, sinTurn(step%round*wholeTurn/2/round))
	}
	picture.draw(f, int(x+0.5)-picture.width/2, int(y+0.5)-picture.height+1)
}

func newWoodlandFox(light frame.Color) *woodlandBeast {
	return newWoodlandBeast(light, 5, 0, map[byte]frame.Color{
		'o': {R: 250, G: 104, B: 22}, 'd': {R: 110, G: 44, B: 20}, 'w': {R: 255, G: 226, B: 190}, 'k': {R: 30, G: 14, B: 14},
	}, []string{
		".........d.d",
		"o........ooo",
		"wo..ooooooko",
		".oooooooowwk",
		"...ooooooow.",
		"...d.d..d.d.",
	}, []string{
		".........d.d",
		"o........ooo",
		"wo..ooooooko",
		".oooooooowwk",
		"...ooooooow.",
		"..d..d.d..d.",
	}, []string{
		"............",
		".........d.d",
		"oo..ooooooko",
		"woooooooowwk",
		"...ooooooow.",
		"...dd...dd..",
	})
}

func newWoodlandHare(light frame.Color) *woodlandBeast {
	return newWoodlandBeast(light, 5, 3, map[byte]frame.Color{
		'o': {R: 186, G: 140, B: 98}, 'e': {R: 222, G: 150, B: 122}, 'd': {R: 120, G: 84, B: 60}, 'w': {R: 255, G: 240, B: 220},
		'k': {R: 24, G: 14, B: 14},
	}, []string{
		"....e.e.",
		"....e.e.",
		"....ooo.",
		"..ooooko",
		".oooooo.",
		"woooow..",
		".dd..d..",
	}, []string{
		"..ee....",
		"...eoo..",
		".ooooko.",
		"woooooo.",
		".ooooo..",
		".d..dd..",
	}, []string{
		"..ee....",
		"...eooo.",
		"..ooooko",
		"woooooo.",
		".ooo....",
		"dd....dd",
	}, []string{
		"...ee...",
		"....ooo.",
		"..ooooko",
		"woooooo.",
		".oooo...",
		"..ddd...",
	})
}

func newWoodlandBadger(light frame.Color) *woodlandBeast {
	return newWoodlandBeast(light, 7, 0, map[byte]frame.Color{
		'g': {R: 132, G: 134, B: 146}, 'l': {R: 178, G: 180, B: 190}, 'd': {R: 52, G: 46, B: 52}, 'w': {R: 246, G: 246, B: 240},
		'k': {R: 16, G: 14, B: 18},
	}, []string{
		"...llll.....",
		"..llggggwww.",
		".gggggggkkkw",
		"ggggggggwwwk",
		".ddddddddd..",
		"..dd...dd...",
	}, []string{
		"...llll.....",
		"..llggggwww.",
		".gggggggkkkw",
		"ggggggggwwwk",
		".ddddddddd..",
		".d.d..d.d...",
	}, []string{
		"...llll.....",
		"..llggggwww.",
		".gggggggkkkw",
		"ggggggggwwwk",
		".ddddddddd..",
		"..dd..dd....",
	})
}

func newWoodlandHedgehog(light frame.Color) *woodlandBeast {
	return newWoodlandBeast(light, 6, 0, map[byte]frame.Color{
		'q': {R: 134, G: 92, B: 60}, 'p': {R: 212, G: 172, B: 122}, 'f': {R: 236, G: 186, B: 134}, 'k': {R: 20, G: 12, B: 12},
		'd': {R: 110, G: 70, B: 50},
	}, []string{
		"..pqp...",
		".qpqpq..",
		"qpqpqfk.",
		"qqpqqfff",
		".d..d...",
	}, []string{
		"..pqp...",
		".qpqpq..",
		"qpqpqfk.",
		"qqpqqfff",
		".d...d..",
	}, []string{
		"..pqp...",
		".qpqpq..",
		"qpqpqfk.",
		"qqpqqfff",
		"..d.d...",
	})
}

func newWoodlandDeer(light frame.Color) *woodlandBeast {
	standing := []string{
		".......a..a.",
		".......aa.a.",
		"........aaa.",
		"........ooo.",
		".......oooko",
		"........oo..",
		"wooooooooo..",
		"wooooooooo..",
		".oollllloo..",
	}
	legs := func(rows ...string) []string { return append(append([]string(nil), standing...), rows...) }
	return newWoodlandBeast(light, 8, 0, map[byte]frame.Color{
		'o': {R: 190, G: 112, B: 60}, 'l': {R: 224, G: 166, B: 110}, 'a': {R: 232, G: 206, B: 160}, 'w': {R: 255, G: 240, B: 220},
		'd': {R: 132, G: 76, B: 44}, 'k': {R: 24, G: 14, B: 14},
	}, legs(".d.d...d.d..", ".d.d...d.d..", ".d.d...d.d.."),
		legs(".dd....dd...", ".d.d...d.d..", "d...d..d..d."),
		legs(".dd....dd...", "..dd...dd...", "..dd....dd.."))
}

func newWoodlandSquirrel(light frame.Color) *woodlandBeast {
	return newWoodlandBeast(light, 4, 1.5, map[byte]frame.Color{
		'o': {R: 214, G: 84, B: 34}, 't': {R: 255, G: 138, B: 64}, 'w': {R: 255, G: 226, B: 196}, 'k': {R: 20, G: 12, B: 12},
	}, []string{
		".tt..o..",
		"ttt.ooo.",
		"tt..ooko",
		".t.oow..",
		".toooww.",
		"..ooooo.",
	}, []string{
		"........",
		".tt...o.",
		"tttt.ooo",
		"t.toooko",
		"..oooow.",
		"..o...o.",
	}, []string{
		"........",
		"......o.",
		"ttt..ooo",
		"ttttooko",
		"..oooow.",
		".o.....o",
	})
}

// newWoodlandSongbird is a small bird of two colours, back and breast.
func newWoodlandSongbird(back, wing, breast frame.Color) *woodlandBeast {
	return newWoodlandBeast(frame.Color{R: 255, G: 255, B: 255}, 4, 1, map[byte]frame.Color{
		'b': back, 'w': wing, 'r': breast, 'y': {R: 255, G: 180, B: 40},
	}, []string{
		"...bb.",
		"..bbby",
		"bbbrr.",
		"...r..",
	}, []string{
		".ww...",
		"..ww..",
		"bbbbby",
		"..rr..",
		"......",
	}, []string{
		"......",
		".www..",
		"bbbbby",
		"..rr..",
		"......",
	}, []string{
		"......",
		"......",
		"bbwbby",
		"..ww..",
		".ww...",
	}, []string{
		"......",
		".www..",
		"bbbbby",
		"..rr..",
		"......",
	})
}

// newWoodlandOwl is a pale owl on broad wings, which it beats slowly.
func newWoodlandOwl(light frame.Color) *woodlandBeast {
	return newWoodlandBeast(light, 9, 1, map[byte]frame.Color{
		'w': {R: 236, G: 214, B: 178}, 'd': {R: 170, G: 128, B: 84}, 'f': {R: 255, G: 246, B: 226}, 'k': {R: 24, G: 16, B: 20},
	}, []string{
		".fff.",
		"fkfkf",
		".fff.",
		".wdw.",
		".dwd.",
		"..d..",
	}, []string{
		".w.......w.",
		".dww...wwd.",
		"..dwwfwwd..",
		"....dfd....",
		"...........",
	}, []string{
		"...........",
		"...........",
		"dwwwwfwwwwd",
		".ddddfdddd.",
		"...........",
	}, []string{
		"...........",
		"....wfw....",
		"..wwwfwww..",
		".wwd.d.dww.",
		".d.......d.",
	}, []string{
		"...........",
		"...........",
		"dwwwwfwwwwd",
		".ddddfdddd.",
		"...........",
	})
}

// woodlandLeap is a fish that jumps, and what it does to the water.
type woodlandLeap struct {
	begins int
	// x and y are where it leaves the water, and reach how far off it falls back, to the right if it is over 0.
	x, y, reach float32
	height      float32
}

const (
	// woodlandLeapSteps is how long a fish is in the air, and woodlandRingSteps how long the rings go on after it.
	woodlandLeapSteps = 38
	woodlandRingSteps = 80
)

// woodlandFish are the poses of a leap to the right: going up, level, and coming down.
var woodlandFish = func() (poses [3]*stamp) {
	inks := map[byte]frame.Color{'o': {R: 255, G: 122, B: 30}, 'w': {R: 255, G: 226, B: 190}, 't': {R: 220, G: 70, B: 24}}
	poses[0] = newStamp(inks, "...oo", "..oww", ".oow.", "too..", "t....")
	poses[1] = newStamp(inks, ".....", "t.ooo", ".toow", "t.ww.", ".....")
	poses[2] = newStamp(inks, "t....", "too..", ".oow.", "..oww", "...oo")
	return poses
}()

var woodlandFishLeft = [...]*stamp{mirroredWoodlandStamp(woodlandFish[0]), mirroredWoodlandStamp(woodlandFish[1]),
	mirroredWoodlandStamp(woodlandFish[2])}

func (l *woodlandLeap) draw(f *frame.Frame, step int) {
	since := step - l.begins
	if since < 0 || since >= woodlandLeapSteps+woodlandRingSteps {
		return
	}
	drawWoodlandSplash(f, l.x, l.y, since)
	drawWoodlandSplash(f, l.x+l.reach, l.y, since-woodlandLeapSteps)
	if since >= woodlandLeapSteps {
		return
	}
	share := float32(since) / woodlandLeapSteps
	pose := 1
	if share < 0.36 {
		pose = 0
	} else if share > 0.64 {
		pose = 2
	}
	picture := woodlandFish[pose]
	if l.reach < 0 {
		picture = woodlandFishLeft[pose]
	}
	left, top := int(l.x+l.reach*share+0.5)-2, int(l.y-l.height*4*share*(1-share)+0.5)-2
	for _, pixel := range picture.pixels {
		// What is still under the water, or under it again, is not seen
		if row := top + int(pixel.y); row <= int(l.y) {
			f.Set(left+int(pixel.x), row, pixel.c)
		}
	}
}

// woodlandDropColor is water in the air and the crests of rings.
var woodlandDropColor = frame.Color{R: 150, G: 214, B: 255}

// drawWoodlandSplash throws up drops where the water is broken, and sends two rings out over it.
func drawWoodlandSplash(f *frame.Frame, x, y float32, since int) {
	if since < 0 || since >= woodlandRingSteps {
		return
	}
	if fallen := float32(since) / 20; fallen < 1 {
		for drop := range 5 {
			across := float32(drop-2) * 2.2 * fallen
			glowAt(f, x+across, y-float32(4+drop%2*3)*4*fallen*(1-fallen), woodlandDropColor, 260*(1-0.5*fallen))
		}
	}
	for ring := range 2 {
		age := float32(since-ring*14) / float32(woodlandRingSteps-14)
		if age <= 0 || age >= 1 {
			continue
		}
		reach := 1 + 8*age
		for point := range 28 {
			turn := point * wholeTurn / 28
			glowAt(f, x+reach*cosTurn(turn), y+1+0.32*reach*sinTurn(turn), woodlandDropColor, 130*(1-age)*min(1, reach/5))
		}
	}
}

// woodlandSwimmer is a fish that goes round under the water, seen dimly.
type woodlandSwimmer struct {
	x, y, reachX, reachY float32
	// A period under 0 is one that goes round the other way.
	period, lead int
	color        frame.Color
}

func (s *woodlandSwimmer) draw(f *frame.Frame, step int) {
	// Its body follows its head along the same way, with the tail beating a little to either side
	for part := range 5 {
		turn := woodlandTurn(step, s.period) - part*7*s.period/max(s.period, -s.period) + s.lead
		x, y := s.x+s.reachX*cosTurn(turn), s.y+s.reachY*sinTurn(turn)
		if part > 2 {
			y += 0.6 * sinTurn(woodlandTurn(step, 24))
		}
		glowAt(f, x, y, s.color, float32(210-34*part))
	}
}
