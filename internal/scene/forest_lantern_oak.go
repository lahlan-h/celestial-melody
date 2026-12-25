package scene

import "github.com/lahlan-h/celestial-melody/internal/frame"

// lanternOak is a great oak at dusk that is a home from its roots to its crown: a round door at the foot, a
// stair that winds up round the trunk, and windows that light one after another as somebody climbs it.
type lanternOak struct {
	still     frame.Frame
	stars     []woodlandStar
	moonlight *woodlandDapple
	crown     *woodlandLayer
	washing   []*woodlandLayer
	windows   []woodlandWindow
	door      woodlandDoor
	smoke     woodlandSmoke
	lanterns  []woodlandLantern
	moths     []woodlandMoth
	mushrooms []woodlandMushroom
	bushes    []woodlandBush
	animals   []woodlandJourney
	birds     []woodlandJourney
	hidden    []woodlandPeep
	fireflies []woodlandFirefly
}

var (
	oakBark = woodlandTones{{R: 24, G: 13, B: 20}, {R: 40, G: 21, B: 24}, {R: 62, G: 33, B: 28}, {R: 88, G: 48, B: 34},
		{R: 116, G: 68, B: 42}}
	oakLeaves = woodlandTones{{R: 0, G: 15, B: 20}, {R: 0, G: 24, B: 27}, {R: 13, G: 40, B: 35}, {R: 26, G: 62, B: 38},
		{R: 64, G: 86, B: 36}}
	oakFloor = woodlandTones{{R: 0, G: 13, B: 17}, {R: 0, G: 20, B: 20}, {R: 12, G: 30, B: 25}, {R: 20, G: 46, B: 28}}
	oakBush  = woodlandTones{{R: 0, G: 26, B: 26}, {R: 14, G: 52, B: 38}, {R: 30, G: 92, B: 50}, {R: 84, G: 146, B: 58}}
)

func newLanternOak() forestBackground {
	made := &lanternOak{}
	still := &made.still
	paintWoodlandSky(still, woodlandSkyStop{0, frame.Color{R: 14, G: 14, B: 52}},
		woodlandSkyStop{18, frame.Color{R: 40, G: 22, B: 78}}, woodlandSkyStop{34, frame.Color{R: 112, G: 40, B: 76}},
		woodlandSkyStop{46, frame.Color{R: 178, G: 76, B: 40}}, woodlandSkyStop{64, frame.Color{R: 178, G: 76, B: 40}})
	view := &woodlandView{sky: *still}
	paintOakDistance(still)
	paintWoodlandGround(still, oakFloor, 5, func(x int) int { return 50 + x/22 - x*x/1400 })
	paintOakPath(still)

	// The limbs that carry the lanterns and the line, then the trunk over where they grow
	paintWoodlandLimb(still.Set, oakBark, 34, 17, -2, 13, -3, 4)
	paintWoodlandLimb(still.Set, oakBark, 42, 15, 66, 10, -2, 4)
	paintWoodlandLimb(still.Set, oakBark, 35, 14, 22, 2, 1, 3)
	paintWoodlandLimb(still.Set, oakBark, 42, 12, 53, 0, 1, 3)
	paintWoodlandTrunk(still.Set, oakBark, 11, 0.28, woodlandGirth{0, 34, 43}, woodlandGirth{14, 32, 45},
		woodlandGirth{30, 30, 46}, woodlandGirth{44, 29, 48}, woodlandGirth{51, 25, 52}, woodlandGirth{56, 20, 58})
	paintOakStair(still)

	made.door = newWoodlandDoor(still, 34, 44, map[byte]frame.Color{
		'f': {R: 126, G: 78, B: 40}, 'w': {R: 24, G: 92, B: 88}, 'v': {R: 16, G: 66, B: 70}, 'k': {R: 255, G: 190, B: 60},
		's': {R: 70, G: 66, B: 78},
	}, []string{
		"..fff..",
		".fwvwf.",
		"fwwvwwf",
		"fwwvwwf",
		"fwwvkwf",
		"fwwvwwf",
		"fwwvwwf",
		"sssssss",
	}, woodlandSpan{330, 520}, woodlandSpan{2560, 2700})
	made.windows = []woodlandWindow{
		newWoodlandWindow(still, 41, 38, woodlandSmallWindow, woodlandSpan{480, 1500}, woodlandSpan{2480, 3300}),
		newWoodlandWindow(still, 35, 25, woodlandRoundWindow, woodlandSpan{640, 2420}, woodlandSpan{3000, 200}),
		newWoodlandWindow(still, 36, 12, woodlandTallWindow, woodlandSpan{860, 1320}, woodlandSpan{1980, 3000}),
	}
	// A crooked chimney of tin, which comes out of the trunk under the right limb
	for _, bend := range [...][2]int{{46, 27}, {47, 27}, {48, 27}, {48, 26}, {48, 25}, {48, 24}} {
		still.Set(bend[0], bend[1], frame.Color{R: 96, G: 92, B: 108})
	}
	still.FillRect(47, 23, 3, 1, frame.Color{R: 132, G: 128, B: 142})
	made.smoke = woodlandSmoke{x: 48, y: 22, height: 24, drift: 7, color: frame.Color{R: 150, G: 140, B: 176}}

	made.crown = newWoodlandLayer(-4, 7, 72, 16)
	for index, clump := range [...][4]float32{{2, 5, 9, 6}, {14, 2, 9, 5}, {26, 4, 8, 5}, {39, 3, 10, 6}, {52, 3, 8, 5},
		{62, 5, 7, 6}, {8, 10, 6, 3}, {59, 10, 6, 3}} {
		paintWoodlandClump(still.Set, clump[0], clump[1], clump[2], clump[3], oakLeaves, 20+index)
		paintWoodlandClump(made.crown.paint, clump[0], clump[1], clump[2], clump[3], oakLeaves, 20+index)
	}
	made.crown.finish()
	made.washing = hangOakWashing(still)
	steadyWoodland(still)
	view.seen = *still
	made.door.lightUp(view)
	for index, reach := range [...]float32{6, 8, 6} {
		made.windows[index].lightUp(view, reach)
	}

	made.lanterns = []woodlandLantern{newWoodlandLantern(view, 18, 13, 7, 13, 240, 0),
		newWoodlandLantern(view, 57, 11, 9, 12, 225, 300)}
	made.moths = []woodlandMoth{{18, 21, 144, 0, woodlandMothColor}, {57, 21, 180, 400, woodlandMothColor}}

	made.mushrooms = []woodlandMushroom{
		newWoodlandMushroom(view, 20, 60, woodlandTealGlow, woodlandLargeMushroom, 180, 0),
		newWoodlandMushroom(view, 24, 62, woodlandTealGlow, woodlandSmallMushroom, 180, 40),
		newWoodlandMushroom(view, 51, 57, woodlandRoseGlow, woodlandTallMushroom, 225, 100),
		newWoodlandMushroom(view, 48, 59, woodlandRoseGlow, woodlandSmallMushroom, 225, 130),
		newWoodlandMushroom(view, 40, 63, woodlandBlueGlow, woodlandSmallMushroom, 200, 60),
	}

	dusk := frame.Color{R: 210, G: 190, B: 200}
	fox, hare, hedgehog := newWoodlandFox(dusk), newWoodlandHare(dusk), newWoodlandHedgehog(dusk)
	made.animals = []woodlandJourney{
		{fox, []woodlandWaypoint{{900, 4, 61}, {1010, 30, 61}, {1080, 30, 61}, {1220, 62, 61}}},
		{hedgehog, []woodlandWaypoint{{1750, 62, 62}, {1960, 38, 62}, {2020, 38, 62}, {2320, 4, 62}}},
		{hare, []woodlandWaypoint{{2850, 4, 61}, {2920, 24, 61}, {2990, 24, 61}, {3110, 62, 61}}},
	}
	made.bushes = []woodlandBush{
		newWoodlandBush(3, 64, 9, 7, oakBush, 40, woodlandSpan{810, 940}, woodlandSpan{2260, 2360}, woodlandSpan{2770, 2880}),
		newWoodlandBush(62, 64, 8, 7, oakBush, 44, woodlandSpan{1180, 1280}, woodlandSpan{1660, 1800}, woodlandSpan{3070, 3160}),
	}
	made.birds = oakBirds()

	made.hidden = oakCreatures()
	made.fireflies = scatterWoodlandFireflies(9, 4, 36, 56, 22, 77)

	made.stars = scatterWoodlandStars(40, 18, view, 9)
	made.moonlight = newWoodlandDapple(view, frame.Color{R: 90, G: 100, B: 190}, 1, 150, 6, func(x, y int) bool {
		return y > 50 || x > 28 && x < 50 && y > 16
	})
	return made
}

// paintOakDistance paints the forest behind the oak, bluer and paler the farther off it is.
func paintOakDistance(still *frame.Frame) {
	for depth, tones := range [...]woodlandTones{
		{{R: 84, G: 34, B: 70}, {R: 92, G: 38, B: 70}}, {{R: 38, G: 20, B: 52}, {R: 46, G: 24, B: 56}},
	} {
		for tree := range 10 {
			x := tree*7 + depth*4 + int(3*woodlandGrain(60+depth, tree, 0))
			top := 28 + 7*depth + int(7*woodlandGrain(70+depth, tree, 0))
			// Firs, in tiers that each reach out a little farther than the last
			for y := top; y < 54; y++ {
				tier, down := (y-top)/4, (y-top)%4
				reach := tier + (down+1)/2
				for across := -reach; across <= reach; across++ {
					still.Set(x+across, y, tones.at(woodlandGrain(80+tree, across, y)))
				}
			}
		}
	}
}

// paintOakPath lays stepping stones from the door out of the picture.
func paintOakPath(still *frame.Frame) {
	for _, stone := range [...][3]int{{35, 53, 5}, {32, 55, 5}, {29, 57, 5}, {31, 59, 5}, {27, 61, 6}, {30, 63, 6}} {
		still.FillRect(stone[0], stone[1], stone[2], 1, frame.Color{R: 84, G: 72, B: 84})
		still.FillRect(stone[0]+1, stone[1]+1, stone[2]-1, 1, frame.Color{R: 36, G: 32, B: 44})
	}
}

// paintOakStair winds the stair round the trunk: up to it from the left, across its face, and across again
// higher, to a landing under the crown.
func paintOakStair(still *frame.Frame) {
	tread, shadow := frame.Color{R: 176, G: 116, B: 62}, frame.Color{R: 22, G: 12, B: 18}
	flight := func(fromX, fromY, toX int) {
		for x := fromX; x <= toX; x++ {
			y := fromY - (x-fromX)/2
			still.Set(x, y, tread)
			still.Set(x, y+1, shadow)
			// The rail, on a post at every second tread
			if (x-fromX)%4 == 0 {
				still.Set(x, y-1, frame.Color{R: 98, G: 60, B: 38})
				still.Set(x, y-2, frame.Color{R: 128, G: 80, B: 46})
			}
		}
	}
	flight(19, 50, 28)
	flight(28, 42, 48)
	flight(29, 23, 47)
	still.FillRect(47, 14, 5, 1, tread)
	still.FillRect(48, 12, 1, 2, frame.Color{R: 128, G: 80, B: 46})
	still.FillRect(51, 12, 1, 2, frame.Color{R: 128, G: 80, B: 46})
}

// hangOakWashing ties a line from a post to the trunk and pegs out the week's wash.
func hangOakWashing(still *frame.Frame) []*woodlandLayer {
	still.FillRect(3, 33, 1, 22, frame.Color{R: 74, G: 44, B: 34})
	for x := 4; x < 31; x++ {
		share := float32(x-3) / 27
		still.Set(x, 33+int(2.6*4*share*(1-share)), frame.Color{R: 120, G: 96, B: 104})
	}
	cloths := []struct {
		x, y int
		rows []string
	}{
		{7, 35, []string{"aaaa", "aaaa", "bbbb", "aaaa", "aaaa"}},
		{13, 36, []string{"c.c", "ccc", ".cc", ".cc"}},
		{18, 36, []string{"ddddd", ".ddd.", ".ddd.", ".ded."}},
		{25, 35, []string{"ff", "ff", "f.", "ff"}},
	}
	inks := map[byte]frame.Color{'a': {R: 176, G: 160, B: 170}, 'b': {R: 180, G: 52, B: 60}, 'c': {R: 210, G: 130, B: 40},
		'd': {R: 70, G: 120, B: 190}, 'e': {R: 40, G: 80, B: 150}, 'f': {R: 190, G: 70, B: 110}}
	var washing []*woodlandLayer
	for _, cloth := range cloths {
		hung := newWoodlandLayer(cloth.x, cloth.y, len(cloth.rows[0]), len(cloth.rows))
		hung.print(newStamp(inks, cloth.rows...), cloth.x, cloth.y)
		washing = append(washing, hung.finish())
	}
	return washing
}

// oakBirds are a pair that goes home across the sunset, one that comes to rest on the line's post, and the owl
// that comes out after them.
func oakBirds() []woodlandJourney {
	swallow := newWoodlandSongbird(frame.Color{R: 120, G: 150, B: 235}, frame.Color{R: 190, G: 205, B: 255},
		frame.Color{R: 255, G: 170, B: 120})
	robin := newWoodlandSongbird(frame.Color{R: 170, G: 120, B: 86}, frame.Color{R: 220, G: 170, B: 124},
		frame.Color{R: 255, G: 86, B: 40})
	owl := newWoodlandOwl(frame.Color{R: 235, G: 225, B: 235})
	return []woodlandJourney{
		{swallow, []woodlandWaypoint{{120, -4, 34}, {200, 22, 28}, {300, 50, 31}, {360, 68, 24}}},
		{swallow, []woodlandWaypoint{{140, -4, 40}, {230, 24, 32}, {320, 50, 36}, {390, 68, 30}}},
		{robin, []woodlandWaypoint{{1300, 68, 18}, {1400, 30, 30}, {1460, 4, 32}, {1700, 4, 32}, {1770, 20, 27}, {1860, -5, 22}}},
		{owl, []woodlandWaypoint{{2380, -7, 26}, {2520, 24, 32}, {2640, 54, 29}, {2720, 72, 20}}},
		{swallow, []woodlandWaypoint{{3240, 68, 30}, {3330, 40, 35}, {3400, 22, 30}, {3480, -5, 34}}},
	}
}

// oakCreatures are those who live here and would rather not be noticed.
func oakCreatures() []woodlandPeep {
	// The Mossnib, a cushion of moss with two buds for horns, behind the roots
	mossnib := newWoodlandPeep(map[byte]frame.Color{'c': {R: 96, G: 150, B: 60}, 'e': {R: 255, G: 250, B: 210},
		'h': {R: 240, G: 120, B: 190}, 'd': {R: 60, G: 104, B: 48}}, 50, 48, "h...h", "dcccd", "cecec", "ccccc")
	mossnib.fromY, mossnib.bottom, mossnib.seen = 5, 51, []woodlandSpan{{1420, 1590}}
	// The Hobbin, lilac and long of ear, at the end of the landing under the crown
	hobbin := newWoodlandPeep(map[byte]frame.Color{'c': {R: 168, G: 120, B: 220}, 'e': {R: 190, G: 255, B: 240},
		'd': {R: 112, G: 76, B: 160}}, 47, 10, "d...", ".dcc", ".cec", ".ccc")
	hobbin.fromX, hobbin.left, hobbin.seen = -5, 46, []woodlandSpan{{2100, 2250}, {3380, 3500}}
	return []woodlandPeep{mossnib, hobbin}
}

func (o *lanternOak) draw(f *frame.Frame, step int) {
	f.CopyFrom(&o.still)
	for index := range o.stars {
		o.stars[index].draw(f, step)
	}
	o.moonlight.draw(f, step)
	for index := range o.windows {
		o.windows[index].draw(f, step)
	}
	o.door.draw(f, step)
	o.smoke.draw(f, step)
	for index := range o.birds {
		o.birds[index].draw(f, step)
	}
	wind := woodlandWind(step)
	for index, cloth := range o.washing {
		cloth.draw(f, 0, int(190*wind+150*sinTurn(woodlandTurn(step, 90)+index*230)))
	}
	for index := range o.hidden {
		o.hidden[index].draw(f, step)
	}
	o.crown.draw(f, 0, int(300*wind))
	for index := range o.lanterns {
		o.lanterns[index].draw(f, step)
	}
	for index := range o.moths {
		o.moths[index].draw(f, step)
	}
	for index := range o.mushrooms {
		o.mushrooms[index].draw(f, step)
	}
	for index := range o.animals {
		o.animals[index].draw(f, step)
	}
	for index := range o.bushes {
		o.bushes[index].draw(f, step)
	}
	for index := range o.fireflies {
		o.fireflies[index].draw(f, step)
	}
}
