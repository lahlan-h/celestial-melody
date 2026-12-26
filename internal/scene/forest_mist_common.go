package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// What the forests of old giants in the mist are painted with. Everything in this file is worked out once, when
// a forest is made; forest_mist_common_life.go has what is drawn in every frame.

// How deep in the wood a thing stands. Whatever moves is hidden by all that is painted nearer than itself, and
// a bank of mist veils only what lies behind it.
const (
	mistNearest uint8 = iota
	mistNear
	mistMiddle
	mistBeyond
	mistFar
	mistGlow
)

// mistPainting is what never moves in a forest, and how deep in the wood each LED of it is.
type mistPainting struct {
	picture frame.Frame
	depth   [frame.Width * frame.Height]uint8
}

// mistOffset is where the LED at (x, y) is among a frame's levels.
func mistOffset(x, y int) uint16 { return uint16((y*frame.Width + x) * 3) }

func (p *mistPainting) put(x, y int, c frame.Color, depth uint8) {
	if uint(x) >= frame.Width || uint(y) >= frame.Height {
		return
	}
	p.picture.Set(x, y, c)
	p.depth[y*frame.Width+x] = depth
}

// hides reports whether something painted at (x, y) stands before a thing at that depth.
func (p *mistPainting) hides(x, y int, depth uint8) bool {
	return p.depth[y*frame.Width+x] < depth
}

// mistChance is a fixed value from 0 to 1 for each point of a grid.
func mistChance(x, y, seed int) float32 {
	hash := uint32(x)*374761393 + uint32(y)*668265263 + uint32(seed)*2246822519
	hash = (hash ^ hash>>13) * 1274126177
	return float32((hash^hash>>16)>>8) / (1 << 24)
}

// mistNoise is a smooth field from 0 to 1 whose hills are about one unit across. It repeats after across units
// to the right, if that is not 0.
func mistNoise(x, y float32, across, seed int) float32 {
	left, top := int(math.Floor(float64(x))), int(math.Floor(float64(y)))
	fx, fy := ease(x-float32(left)), ease(y-float32(top))
	right := left + 1
	if across > 0 {
		left, right = left%across, right%across
	}
	upper := mistChance(left, top, seed)*(1-fx) + mistChance(right, top, seed)*fx
	lower := mistChance(left, top+1, seed)*(1-fx) + mistChance(right, top+1, seed)*fx
	return upper*(1-fy) + lower*fy
}

// mistRamp is the colour a share of the way through a row of them, from 0 to 1.
func mistRamp(colors []frame.Color, share float32) frame.Color {
	along := clampUnit(share) * float32(len(colors)-1)
	from := min(int(along), len(colors)-2)
	return mixed(colors[from], colors[from+1], along-float32(from))
}

// paintGlow fills the whole painting with the light deep in the wood: the first of the colours at its heart, the
// last as far from it as reachX to the sides and reachY up and down.
func (p *mistPainting) paintGlow(heartX, heartY, reachX, reachY float32, colors []frame.Color) {
	for y := range frame.Height {
		for x := range frame.Width {
			away := float32(math.Hypot(float64((float32(x)-heartX)/reachX), float64((float32(y)-heartY)/reachY)))
			// Leaves far off break the light up, so that it is a wood that glows and not a lamp
			away += 0.22 * (mistNoise(float32(x)/3.2, float32(y)/2.6, 0, 11) - 0.5) * min(1, away*2)
			p.put(x, y, mistRamp(colors, away), mistGlow)
		}
	}
}

// mistTrunk is an old tree as it stands in the painting.
type mistTrunk struct {
	// foot is the middle of the trunk where it enters the ground, at groundY, and lean how far to the right the
	// trunk has come at the top of the panel.
	foot, groundY, lean float32
	// half is half the trunk's width above the roots, and flare how much wider it is at the ground.
	half, flare float32
	// dark and lit are the two sides of a ridge of the bark. rim is the light on the edge that faces the glow,
	// which is to the right for a rimSide of 1 and to the left for -1.
	dark, lit, rim frame.Color
	rimSide        float32
	// moss covers a share of the bark, from 0 to 1.
	moss      frame.Color
	mossShare float32
	// haze is the mist the trunk stands in, and hazeShare how much of it hides the foot. It thins upwards.
	haze      frame.Color
	hazeShare float32
	depth     uint8
	seed      int
}

// edges is the left and right side of the trunk on a row.
func (t *mistTrunk) edges(y float32) (left, right float32) {
	above := max(t.groundY-y, 0)
	middle := t.foot + t.lean*above/t.groundY
	spread := t.half + t.flare*float32(math.Exp(-float64(above)/(3+float64(t.half)*0.7)))
	wobble := (mistNoise(y/9, 0.5, 0, t.seed) - 0.5) * t.half * 0.35
	return middle - spread + wobble, middle + spread + wobble
}

func (p *mistPainting) paintTrunk(t mistTrunk) {
	for y := range int(t.groundY) + 1 {
		row := float32(y)
		left, right := t.edges(row)
		for x := int(math.Ceil(float64(left))); float32(x) <= right; x++ {
			across := (float32(x)-left)/(right-left)*2 - 1
			// The bark runs up the trunk in ridges that follow its edges
			ridge := mistNoise(across*t.half*0.95+20, row/8, 0, t.seed+1)
			ridge = ridge*0.75 + 0.25*mistNoise(across*t.half*1.7+20, row/2.5, 0, t.seed+2)
			facing := clampUnit(0.5 + 0.5*across*t.rimSide)
			c := mixed(t.dark, t.lit, clampUnit((ridge-0.25)*1.5)*(0.25+0.75*facing))
			if t.mossShare > 0 {
				grown := mistNoise(float32(x)/3.5, row/5, 0, t.seed+3) + 0.35*(row/t.groundY-0.5)
				if grown > 1-t.mossShare {
					c = mixed(c, scaled(t.moss, 130+int(170*ridge)), 0.85)
				}
			}
			fromRim := right - float32(x)
			if t.rimSide < 0 {
				fromRim = float32(x) - left
			}
			if fromRim < 1 {
				c = mixed(c, t.rim, clampUnit(1.5*mistNoise(3, row/4, 0, t.seed+4)-0.25))
			}
			c = mixed(c, t.haze, t.hazeShare*(0.45+0.55*row/t.groundY))
			p.put(x, y, c, t.depth)
		}
	}
}

// paintBough draws a branch from one point to another that sags on the way, thickest where it begins.
func (p *mistPainting) paintBough(fromX, fromY, toX, toY, sag, thickness float32, dark, lit frame.Color,
	depth uint8) {
	const points = 80
	for point := range points {
		along := float32(point) / (points - 1)
		x := fromX + (toX-fromX)*along
		y := fromY + (toY-fromY)*along + sag*4*along*(1-along)
		thick := max(1, int(thickness*(1-along)+0.5))
		for row := range thick {
			c := dark
			if row == 0 {
				c = lit
			}
			p.put(int(x+0.5), int(y+0.5)+row, c, depth)
		}
	}
}

// mistCanopy is a mass of leaves that hangs from the top of the panel.
type mistCanopy struct {
	// reaches is how far down the leaves come in each column.
	reaches func(x float32) float32
	// dark is the heart of the leaves and lit those the light comes through, near the lower edge.
	dark, lit frame.Color
	depth     uint8
	seed      int
}

func (p *mistPainting) paintCanopy(canopy mistCanopy) {
	for x := range frame.Width {
		for y := range frame.Height {
			clump := mistNoise(float32(x)/4.5, float32(y)/3.5, 0, canopy.seed)
			leaf := mistChance(x, y, canopy.seed+1)
			inside := canopy.reaches(float32(x)) + (clump-0.5)*13 + (leaf-0.5)*3 - float32(y)
			if inside < 0 {
				continue
			}
			light := (1 - clampUnit(inside/9)) * (0.25 + 0.75*leaf)
			p.put(x, y, mixed(canopy.dark, canopy.lit, light), canopy.depth)
		}
	}
}

// paintGround fills everything below a line with mossy earth: lit along the line, darker and rougher below it.
func (p *mistPainting) paintGround(top func(x float32) float32, lit, moss, dark frame.Color, depth uint8, seed int) {
	for x := range frame.Width {
		from := top(float32(x)) + 1.6*(mistNoise(float32(x)/3, 0.5, 0, seed)-0.5)
		for y := max(int(from), 0); y < frame.Height; y++ {
			below := float32(y) - from
			rough := mistNoise(float32(x)/2.4, float32(y)/1.7, 0, seed+1)
			c := mixed(moss, dark, clampUnit(below/9+0.9*(rough-0.45)))
			if below < 1 {
				c = mixed(c, lit, 0.4+0.6*rough)
			}
			p.put(x, y, c, depth)
		}
	}
}

// mistPlant is something rooted that sways: every LED of it moves sideways by its own bend.
type mistPlant struct{ leaves []mistLeaf }

type mistLeaf struct {
	x, y int16
	// bend is how far the LED goes when the plant leans by one, out of 256.
	bend int16
	c    frame.Color
}

// add puts one more leaf on the plant, over any that is there.
func (p *mistPlant) add(x, y, bend float32, c frame.Color) {
	leaf := mistLeaf{int16(math.Round(float64(x))), int16(math.Round(float64(y))), int16(bend * 256), c}
	for index := range p.leaves {
		if p.leaves[index].x == leaf.x && p.leaves[index].y == leaf.y {
			p.leaves[index].c = c
			return
		}
	}
	p.leaves = append(p.leaves, leaf)
}

// newMistFern grows a fern with its root at (x, y): fronds that rise, arch over and droop at the tips, the
// outermost behind and the upright ones before them. It leans over by the angle to, in radians to the right.
func newMistFern(x, y, size, to float32, fronds int, dark, lit frame.Color, seed int) *mistPlant {
	fern := &mistPlant{}
	shade := scaled(dark, 110)
	for nth := range fronds {
		// From the outside in, on one side and then the other
		side := float32(1)
		if nth%2 == 1 {
			side = -1
		}
		angle := float64(side*1.15*(1-float32(nth/2)/(float32(fronds)/2)) + to)
		long := size * (0.8 + 0.35*mistChance(nth, 3, seed))
		sin, cos := math.Sincos(angle)
		droop := 0.55 * float32(math.Abs(sin))
		stem := func(along float32) (stemX, stemY float32) {
			share := along / long
			return x + float32(sin)*along, y - float32(cos)*along + share*share*long*droop
		}
		for along := float32(0); along <= long; along += 0.5 {
			share := along / long
			stemX, stemY := stem(along)
			nextX, nextY := stem(along + 0.5)
			bend := max((y-stemY)/size, 0)
			isLevel := math.Abs(float64(nextX-stemX)) > 0.8*math.Abs(float64(nextY-stemY))
			// Leaflets on every other LED like the teeth of a comb, with shade between them so that one frond
			// stands clear of the next. They hang from a stem that is level, and stand out from one that rises
			leaflet, place := mixed(dark, lit, 0.15+0.6*share), int(math.Round(float64(stemY)))
			if isLevel {
				place = int(math.Round(float64(stemX)))
			}
			if place%2 != 0 {
				leaflet = shade
			}
			for out := float32(1); out <= size*0.24*(1-share)+0.6 && share > 0.2; out++ {
				if isLevel {
					fern.add(stemX, stemY+out, bend, leaflet)
				} else {
					fern.add(stemX+out, stemY+0.4*out, bend, leaflet)
					fern.add(stemX-out, stemY+0.4*out, bend, leaflet)
				}
			}
			fern.add(stemX, stemY, bend, mixed(dark, lit, 0.3+0.7*share))
		}
	}
	return fern
}

// newMistVine hangs a strand from (x, y). With leaves it is a creeper; without, a beard of moss that thins out.
func newMistVine(x, y float32, long int, hasLeaves bool, dark, lit frame.Color, seed int) *mistPlant {
	vine := &mistPlant{}
	for down := range long {
		share := float32(down) / float32(long)
		bend := share * share
		wander := 1.6 * (mistNoise(float32(down)/6, 0.5, 0, seed) - 0.5)
		row := y + float32(down)
		vine.add(x+wander, row, bend, mixed(dark, lit, 0.2+0.6*mistChance(down, 0, seed)*share))
		switch {
		case hasLeaves && down%3 == 1:
			side := float32(1)
			if down%2 == 0 {
				side = -1
			}
			vine.add(x+wander+side, row, bend, mixed(dark, lit, 0.5+0.5*mistChance(down, 1, seed)))
			vine.add(x+wander+2*side, row+1, bend, mixed(dark, lit, 0.4+0.6*mistChance(down, 2, seed)))
		case !hasLeaves && share < 0.6 && mistChance(down, 1, seed) > share:
			vine.add(x+wander+1, row, bend, mixed(dark, lit, 0.5*mistChance(down, 2, seed)))
		}
	}
	return vine
}

// mistBank is mist that drifts through the wood at one depth, over all that stands behind it.
type mistBank struct {
	color frame.Color
	// drifts is how many times the bank's whole pattern passes in a loop, to the left if it is negative.
	drifts  int
	pattern *[mistBankRows][mistBankColumns]uint8
	veiled  []mistVeiled
}

// mistVeiled is one LED under a bank of mist and how much of its thickness reaches it, out of 256.
type mistVeiled struct {
	x, y uint8
	// offset is where the LED is in the frame.
	offset uint16
	level  uint16
}

const (
	mistBankColumns = 128
	mistBankRows    = frame.Height
)

// newMistBank lays a bank over all of the painting that is deeper than depth. It is thickest on the row middle
// and gone by reach rows above and below it, and at its thickest hides the share thickest, out of 256.
func newMistBank(p *mistPainting, color frame.Color, middle func(x float32) float32, reach float32, thickest int,
	depth uint8, drifts, seed int) *mistBank {
	bank := &mistBank{color: color, drifts: drifts, pattern: new([mistBankRows][mistBankColumns]uint8)}
	for row := range mistBankRows {
		for column := range mistBankColumns {
			u, v := float32(column), float32(row)
			thick := 0.65*mistNoise(u/16, v/5, mistBankColumns/16, seed) + 0.35*mistNoise(u/8, v/2.5,
				mistBankColumns/8, seed+1)
			bank.pattern[row][column] = uint8(255 * ease((thick-0.28)*2.1))
		}
	}
	for y := range frame.Height {
		for x := range frame.Width {
			away := (float32(y) - middle(float32(x))) / reach
			level := int(float32(thickest) * ease(1-away*away))
			if level >= faintest && p.depth[y*frame.Width+x] > depth {
				bank.veiled = append(bank.veiled, mistVeiled{uint8(x), uint8(y), mistOffset(x, y), uint16(level)})
			}
		}
	}
	return bank
}

// mistSunlight is light that comes through gaps in the leaves, and shifts as the trees sway. It falls where two
// layers of leaves both let it through, each swaying to a rhythm of its own.
type mistSunlight struct {
	color                  frame.Color
	upperGaps, lowerGaps   mistGaps
	upperSways, lowerSways int
	lit                    []mistLit
}

// mistLit is one LED the light can reach: where it is in the frame, the places in the two layers its light comes
// through, in quarters of an LED, and how much of it arrives, out of 256.
type mistLit struct {
	offset       uint16
	upper, lower uint8
	level        uint16
}

const (
	mistGapPlaces = 256
	// mistFaintestLight is the least share of the light worth working out: less is hardly ever seen.
	mistFaintestLight = 0.08
)

// newMistSunlight cuts the gaps. The two numbers are how often each layer of leaves sways in a loop.
func newMistSunlight(color frame.Color, upperSways, lowerSways int, seed int) *mistSunlight {
	light := &mistSunlight{color: color, upperSways: upperSways, lowerSways: lowerSways}
	for place := range mistGapPlaces {
		along := float32(place) / 16
		light.upperGaps[place] = uint8(255 * ease((mistNoise(along, 0.5, 16, seed)-0.3)*2.2))
		light.lowerGaps[place] = uint8(255 * ease((mistNoise(along*2, 0.5, 32, seed+1)-0.15)*1.8))
	}
	return light
}

// addShafts lets the light fall in shafts that move slope LEDs to the right for each LED down. reaches is how
// much of it is seen at a place, from 0 to 1: shafts show in the mist, and hardly on the trunks before it.
func (l *mistSunlight) addShafts(p *mistPainting, slope float32, reaches func(x, y float32) float32) {
	for y := range frame.Height {
		for x := range frame.Width {
			level := reaches(float32(x), float32(y))
			switch p.depth[y*frame.Width+x] {
			case mistNearest, mistNear:
				level *= 0.12
			case mistMiddle:
				level *= 0.4
			}
			if level < mistFaintestLight {
				continue
			}
			across := int((float32(x) - slope*float32(y)) * 4)
			l.lit = append(l.lit, mistLit{mistOffset(x, y), uint8(across), uint8(across), uint16(level * 256)})
		}
	}
}

// addDapples lets the light fall in patches on the ground and the trunks near by, and on what grows there.
func (l *mistSunlight) addDapples(p *mistPainting, reaches func(x, y float32) float32) {
	for y := range frame.Height {
		for x := range frame.Width {
			level := reaches(float32(x), float32(y))
			if level < mistFaintestLight || p.depth[y*frame.Width+x] > mistNear {
				continue
			}
			l.lit = append(l.lit, mistLit{mistOffset(x, y), uint8(x*5 + y*9), uint8(x*4 - y*11), uint16(level * 256)})
		}
	}
}
