package scene

import (
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// IconSize is the width and height of a weather icon.
const IconSize = 22

// sprite is hand drawn pixel art, a character a pixel: '.' is left as it is and every other character is a
// colour of iconPalette.
type sprite []string

// iconPalette is made for LEDs: strong colours, and nothing so dim that it would vanish. 'k' is unlit, for
// the edge that keeps a cloud apart from what is behind it.
var iconPalette = [128]frame.Color{
	'k': {},
	'S': {R: 255, G: 200, B: 50},
	's': {R: 255, G: 150, B: 30},
	'M': {R: 255, G: 240, B: 200},
	'm': {R: 190, G: 170, B: 150},
	'W': {R: 240, G: 245, B: 255},
	'w': {R: 175, G: 190, B: 225},
	'd': {R: 105, G: 120, B: 170},
	'G': {R: 140, G: 150, B: 190},
	'g': {R: 95, G: 105, B: 150},
	'n': {R: 60, G: 68, B: 115},
	'R': {R: 80, G: 165, B: 255},
	'r': {R: 40, G: 95, B: 210},
	'F': {R: 170, G: 185, B: 210},
	'f': {R: 95, G: 110, B: 145},
	'Y': {R: 255, G: 225, B: 90},
	'*': {R: 0xad, G: 0xd8, B: 0xe6},
}

var sunDisc = sprite{
	"...SSSS...",
	".SSSSSSSS.",
	".SSSSSSSS.",
	"SSSSSSSSSS",
	"SSSSSSSSSS",
	"SSSSSSSSSs",
	"SSSSSSSSSs",
	".SSSSSSSs.",
	".sSSSSSss.",
	"...ssss...",
}

// The sun's rays in their two positions, an eighth of a turn apart. Fading from one to the other and back
// turns them, on pixels too few to draw a turn between.
var sunRays = [2]sprite{{
	"..........SS..........",
	"..........SS..........",
	"..........SS..........",
	"...S..............S...",
	"....S............S....",
	".....S..........S.....",
	"......................",
	"......................",
	"......................",
	"......................",
	"SSS................SSS",
	"SSS................SSS",
	"......................",
	"......................",
	"......................",
	"......................",
	".....S..........S.....",
	"....S............S....",
	"...S..............S...",
	"..........SS..........",
	"..........SS..........",
	"..........SS..........",
}, {
	"......................",
	"......s........s......",
	".......s......s.......",
	".......s......s.......",
	"......................",
	"......................",
	".s..................s.",
	"..ss..............ss..",
	"......................",
	"......................",
	"......................",
	"......................",
	"......................",
	"......................",
	"..ss..............ss..",
	".s..................s.",
	"......................",
	"......................",
	".......s......s.......",
	".......s......s.......",
	"......s........s......",
	"......................",
}}

var moon = sprite{
	"......MMMM.......",
	"....MMMM.........",
	"...MMMM..........",
	"..MMMM...........",
	".MMMMM...........",
	".MMMM............",
	"MMMMM............",
	"MMMMM............",
	"MMMMM............",
	"MMMMMM...........",
	"mMMMMMM.........M",
	".MMMMMMMM.....MMM",
	".mMMMMMMMMMMMMMM.",
	"..mMMMMMMMMMMMm..",
	"...mmMMMMMMMmm...",
	".....mmmmmmm.....",
}

var largeStar = sprite{
	"..*..",
	"..*..",
	"*****",
	"..*..",
	"..*..",
}

var smallStar = sprite{
	".*.",
	"***",
	".*.",
}

// smallSun and smallMoon stand behind a cloud.
var smallSun = sprite{
	"......S......",
	".S....S....S.",
	"..S.......S..",
	"....SSSSS....",
	"...SSSSSSS...",
	"...SSSSSSS...",
	"SS.SSSSSSS.SS",
	"...SSSSSSS...",
	"...SSSSSSS...",
	"....SSSSS....",
}

var smallMoon = sprite{
	"....MMM.....",
	"..MMMM......",
	".MMMM.......",
	".MMM........",
	"MMMM........",
	"MMMM........",
	"MMMMM.......",
	"MMMMMMM...MM",
	".MMMMMMMMMM.",
	"..mMMMMMMm..",
}

// cloud is lit from above. Its unlit edge hides what it drifts over.
var cloud = sprite{
	"......kkkkkk........",
	"....kkkWWWWkkk......",
	"...kkWWWWWWWWkkkk...",
	"...kWWWWWWWWWWWWkkk.",
	".kkkWWWWWWWWWWWWWWk.",
	"kkWWWWWWWWWWWWWWWWkk",
	"kWWWWWWWWWWWWWWWWWWk",
	"kWWWWWWWWWWWWWWWWWWk",
	"kwWWWwwWWWWWwwwWWWwk",
	"kwwwwwwwwwwwwwwwwwwk",
	"kkwwdddwwwwdddddwwkk",
	".kkkkkkkkkkkkkkkkkk.",
}

// darkCloud carries heavy rain and thunder.
var darkCloud = sprite{
	"......kkkkkk........",
	"....kkkGGGGkkk......",
	"...kkGGGGGGGGkkkk...",
	"...kGGGGGGGGGGGGkkk.",
	".kkkGGGGGGGGGGGGGGk.",
	"kkGGGGGGGGGGGGGGGGkk",
	"kGGGGGGGGGGGGGGGGGGk",
	"kGGGGGGGGGGGGGGGGGGk",
	"kgGGGggGGGGGgggGGGgk",
	"kggggggggggggggggggk",
	"kkggnnnggggnnnnnggkk",
	".kkkkkkkkkkkkkkkkkk.",
}

// farCloud is the smaller, dimmer cloud behind the first.
var farCloud = sprite{
	"...gggg.......",
	"..gggggggg....",
	".gggggggggggg.",
	"gggggggggggggg",
	"gggggggggggggg",
	"gggggggggggggg",
	"gggggggggggggg",
}

var fogBank = [...]sprite{
	{"..FFFFFFFFFF......", "..FFFFFFFFFF......"},
	{"FFFFFFFFFFFFFFFF..", "FFFFFFFFFFFFFFFF.."},
	{"....ffffffffffffff", "....ffffffffffffff"},
	{"..ffffffffff......", "..ffffffffff......"},
}

var lightning = sprite{
	"....YYYY",
	"...YYYY.",
	"..YYYY..",
	".YYYYYY.",
	"...YYY..",
	"..YYY...",
	"..YY....",
	".YY.....",
	".Y......",
}

var (
	drizzleDrop = sprite{"R"}
	rainDrop    = sprite{"r", "R", "R"}
	heavyDrop   = sprite{"r", "r", "R", "R"}
	snowflake   = sprite{".w.", "wWw", ".w."}
	sleetPellet = sprite{"WW", "WW"}
)

// falling is one drop or flake of the weather under a cloud. It falls over and over, from wherever start
// says, so that the drops of an icon are never level with each other.
type falling struct {
	shape    sprite
	x, start int
}

var (
	drizzle = []falling{
		{drizzleDrop, 4, 0}, {drizzleDrop, 8, 6}, {drizzleDrop, 12, 2}, {drizzleDrop, 16, 8},
		{drizzleDrop, 6, 10}, {drizzleDrop, 14, 5},
	}
	rain = []falling{
		{rainDrop, 3, 1}, {rainDrop, 6, 8}, {rainDrop, 9, 4}, {rainDrop, 12, 10}, {rainDrop, 15, 2},
		{rainDrop, 18, 7},
	}
	heavyRain = []falling{
		{heavyDrop, 2, 3}, {heavyDrop, 4, 10}, {heavyDrop, 6, 6}, {heavyDrop, 8, 1}, {heavyDrop, 10, 8},
		{heavyDrop, 12, 4}, {heavyDrop, 14, 11}, {heavyDrop, 16, 5}, {heavyDrop, 18, 9},
	}
	sleet = []falling{
		{rainDrop, 3, 2}, {sleetPellet, 6, 8}, {rainDrop, 10, 5}, {sleetPellet, 13, 1}, {rainDrop, 17, 9},
	}
	snow = []falling{
		{snowflake, 2, 2}, {snowflake, 7, 9}, {snowflake, 11, 4}, {snowflake, 16, 11},
	}
	stormRain = []falling{
		{heavyDrop, 2, 3}, {heavyDrop, 5, 9}, {heavyDrop, 16, 5}, {heavyDrop, 19, 11},
	}
)

// WeatherIcon draws the picture of a condition with its top left pixel at (x, y). Only its lit pixels, and
// the unlit edges inside it, are painted. It moves with tick, at the pace of thirty ticks a second.
func WeatherIcon(condition sky.Condition, isDay bool, tick uint64, f *frame.Frame, x, y int) {
	switch condition {
	case sky.Clear:
		if isDay {
			drawSun(tick, f, x, y)
		} else {
			drawMoonAndStars(tick, f, x, y)
		}
	case sky.PartlyCloudy:
		behind := smallMoon
		if isDay {
			behind = smallSun
		}
		behind.draw(f, x+9, y+1, 255)
		cloud.draw(f, x+drift(tick), y+9, 255)
	case sky.Cloudy:
		farCloud.draw(f, x+8-drift(tick), y+3, 255)
		cloud.draw(f, x+drift(tick), y+8, 255)
	case sky.Fog:
		for index, bank := range fogBank {
			shift := drift(tick)
			if index%2 == 1 {
				shift = 2 - shift
			}
			bank.draw(f, x+1+shift, y+3+4*index, 255)
		}
	case sky.Drizzle:
		drawFalling(drizzle, 5, tick, f, x, y)
		cloud.draw(f, x+1, y-1, 255)
	case sky.Rain:
		drawFalling(rain, 3, tick, f, x, y)
		cloud.draw(f, x+1, y-1, 255)
	case sky.HeavyRain:
		drawFalling(heavyRain, 2, tick, f, x, y)
		darkCloud.draw(f, x+1, y-1, 255)
	case sky.Sleet:
		drawFalling(sleet, 4, tick, f, x, y)
		cloud.draw(f, x+1, y-1, 255)
	case sky.Snow:
		drawFalling(snow, 8, tick, f, x, y)
		cloud.draw(f, x+1, y-1, 255)
	case sky.Thunderstorm:
		drawFalling(stormRain, 2, tick, f, x, y)
		lightning.draw(f, x+7, y+10, lightningLevel(tick))
		darkCloud.draw(f, x+1, y-1, 255)
	}
}

func (art sprite) draw(f *frame.Frame, x, y int, level uint8) {
	for row, pixels := range art {
		for column := range len(pixels) {
			if pixel := pixels[column]; pixel != '.' {
				f.Set(x+column, y+row, iconPalette[pixel].Scaled(level))
			}
		}
	}
}

func drawSun(tick uint64, f *frame.Frame, x, y int) {
	sunDisc.draw(f, x+6, y+6, 255)
	turned := swell(tick, 120)
	sunRays[0].draw(f, x, y, 255-turned)
	sunRays[1].draw(f, x, y, turned)
}

func drawMoonAndStars(tick uint64, f *frame.Frame, x, y int) {
	const dimmest = 90
	moon.draw(f, x+1, y+5, 255)
	largeStar.draw(f, x+14, y+2, 255-uint8(uint(swell(tick, 150))*(255-dimmest)/255))
	smallStar.draw(f, x+12, y+10, dimmest+uint8(uint(swell(tick, 210))*(255-dimmest)/255))
}

// swell rises from 0 to 255 and falls back within a period of that many ticks, resting at both ends.
func swell(tick, period uint64) uint8 {
	place := int(tick%period) * 1024 / int(period)
	if place > 512 {
		place = 1024 - place
	}
	return uint8(min(255, max(0, place-128)))
}

// drift is a pixel to the right and back again, every four seconds.
func drift(tick uint64) int {
	return int(tick / 60 % 2)
}

// lightningLevel keeps the bolt in sight and lets it strike every four seconds.
func lightningLevel(tick uint64) uint8 {
	switch sinceStrike := tick % 120; {
	case sinceStrike < 4, sinceStrike >= 8 && sinceStrike < 20:
		return 255
	case sinceStrike < 8:
		return 60
	default:
		return 150
	}
}

// drawFalling draws what falls under a cloud, one pixel further down every ticksPerRow ticks.
func drawFalling(all []falling, ticksPerRow, tick uint64, f *frame.Frame, x, y int) {
	// It starts hidden behind the cloud and is gone for a moment at the bottom before it starts again
	const top, rows = 6, 16
	fallen := int(tick / ticksPerRow % rows)
	for _, one := range all {
		row := (one.start + fallen) % rows
		for part, pixels := range one.shape {
			if top+row+part >= IconSize {
				break
			}
			sprite{pixels}.draw(f, x+one.x, y+top+row+part, 255)
		}
	}
}

// glanceSize is the width and height of the weather in the corner of a photo.
const glanceSize = 7

var (
	glanceSun = sprite{
		"...S...",
		".S...S.",
		"..SSS..",
		"S.SSS.S",
		"..SSS..",
		".S...S.",
		"...S...",
	}
	glanceMoon = sprite{
		"..MM...",
		".MM....",
		"MM.....",
		"MM.....",
		"MMM...M",
		".MMMMM.",
		"..MMM..",
	}
	glancePartlyCloudyDay = sprite{
		"...S.S.",
		"....SS.",
		"..WWSSS",
		".WWWWS.",
		"WWWWWW.",
		"WWWWWWW",
		".......",
	}
	glancePartlyCloudyNight = sprite{
		"....MM.",
		"...MM..",
		"..WWMMM",
		".WWWWM.",
		"WWWWWW.",
		"WWWWWWW",
		".......",
	}
	glanceCloud = sprite{
		".......",
		"..WWW..",
		".WWWWW.",
		"WWWWWWW",
		"WWWWWWW",
		".wwwww.",
		".......",
	}
	glanceFog = sprite{
		".......",
		".FFFFF.",
		".......",
		"FFFFFFF",
		".......",
		".FFFFF.",
		".......",
	}
	glanceRain = sprite{
		"..WWW..",
		".WWWWW.",
		"WWWWWWW",
		".......",
		".R.R.R.",
		"R.R.R..",
		".......",
	}
	glanceSnow = sprite{
		"..WWW..",
		".WWWWW.",
		"WWWWWWW",
		".......",
		".W...W.",
		"...W...",
		".W...W.",
	}
	glanceStorm = sprite{
		"..WWW..",
		".WWWWW.",
		"WWWWWWW",
		"...YY..",
		"..YYY..",
		"...Y...",
		"..Y....",
	}
)

// drawGlance draws the weather as a mark of seven pixels a side, still, because it lies over a photo.
func drawGlance(f *frame.Frame, x, y int, now *Weather) {
	glanceOf(now).draw(f, x, y, 255)
}

func glanceOf(now *Weather) sprite {
	switch now.Condition {
	case sky.Clear:
		if now.IsDay {
			return glanceSun
		}
		return glanceMoon
	case sky.PartlyCloudy:
		if now.IsDay {
			return glancePartlyCloudyDay
		}
		return glancePartlyCloudyNight
	case sky.Fog:
		return glanceFog
	case sky.Drizzle, sky.Rain, sky.HeavyRain:
		return glanceRain
	case sky.Sleet, sky.Snow:
		return glanceSnow
	case sky.Thunderstorm:
		return glanceStorm
	default:
		return glanceCloud
	}
}
