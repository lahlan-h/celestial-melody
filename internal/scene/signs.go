package scene

import (
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// SignSize is the width and height of a weather sign.
const SignSize = 9

var signInks = map[byte]frame.Color{
	'y': {R: 255, G: 176, B: 56},
	'w': {R: 176, G: 196, B: 212},
	'g': {R: 78, G: 96, B: 118},
	'b': {R: 48, G: 132, B: 255},
	's': {R: 230, G: 240, B: 255},
	'p': {R: 128, G: 172, B: 204},
}

var signs = [...]*stamp{
	sky.Clear: newStamp(signInks,
		"....y....", ".y.....y.", "...yyy...", "..yyyyy..", "y.yyyyy.y", "..yyyyy..", "...yyy...", ".y.....y.", "....y...."),
	sky.PartlyCloudy: newStamp(signInks,
		"......y..", "..y.....y", ".....yy..", "....yyyy.", "..www.yy.", ".wwwww.y.", "wwwwwwww.", "wwwwwwww.", ".gggggg.."),
	sky.Cloudy: newStamp(signInks,
		".....gg..", "....gggg.", "..ww.gggg", ".wwww.ggg", "wwwwww.g.", "wwwwwwww.", "wwwwwwww.", ".gggggg..", "........."),
	sky.Fog: newStamp(signInks,
		"..wwwww..", ".........", "wwwwwww..", ".........", "..wwwwwww", ".........", "wwwwwww..", ".........", "..wwwww.."),
	sky.Drizzle: newStamp(signInks,
		"...ww....", ".wwwwww..", "wwwwwwwww", ".ggggggg.", ".........", "..b...b..", ".........", "....b....", "........."),
	sky.Rain: newStamp(signInks,
		"...ww....", ".wwwwww..", "wwwwwwwww", ".ggggggg.", ".........", "..b..b..b", ".b..b..b.", ".........", "...b..b.."),
	sky.HeavyRain: newStamp(signInks,
		"...gg....", ".gggggg..", "ggggggggg", ".ggggggg.", "..b.b.b.b", ".b.b.b.b.", "b.b.b.b..", "...b.b.b.", "..b.b.b.."),
	sky.Sleet: newStamp(signInks,
		"...ww....", ".wwwwww..", "wwwwwwwww", ".ggggggg.", ".........", ".s..b..s.", "sss.b.sss", ".s.....s.", "....b...."),
	sky.Snow: newStamp(signInks,
		"....s....", ".s..s..s.", "..s.s.s..", "...sss...", "sssssssss", "...sss...", "..s.s.s..", ".s..s..s.", "....s...."),
	sky.Thunderstorm: newStamp(signInks,
		"...gg....", ".gggggg..", "ggggggggg", ".ggggggg.", "....yy...", "...yy....", "..yyyy...", "....y....", "...y....."),
}

// The clear night is the stars of the logo and not a moon, because the moon has a widget of its own
// that shows its true shape.
var (
	clearNight = newStamp(signInks,
		"...s.....", "...s.....", "..sss....", "sssssss..", "..sss....", "...s...p.", "...s..ppp", ".......p.", ".........")
	cloudyNight = newStamp(signInks,
		"......s..", "......s..", "....sssss", "......s..", "..ww..s..", ".wwww....", "wwwwwww..", "wwwwwwww.", ".gggggg..")
)

// DrawSign draws the sign of a condition with its top left LED at (x, y). Only its lit LEDs are drawn.
func DrawSign(f *frame.Frame, x, y int, condition sky.Condition, isDay bool) {
	signOf(condition, isDay).draw(f, x, y)
}

func signOf(condition sky.Condition, isDay bool) *stamp {
	switch {
	case !isDay && condition == sky.Clear:
		return clearNight
	case !isDay && condition == sky.PartlyCloudy:
		return cloudyNight
	}
	return signs[condition]
}
