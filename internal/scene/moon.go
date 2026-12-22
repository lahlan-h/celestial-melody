package scene

import (
	"math"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

var noon2000 = time.Date(2000, 1, 1, 12, 0, 0, 0, time.UTC)

// moonElongation is how far round from the sun the moon is, in degrees: 0 at new moon, 90 at first
// quarter, 180 at full moon. The terms are the largest of those in Meeus, "Astronomical Algorithms",
// chapter 48, and are good to a fraction of a degree.
func moonElongation(moment time.Time) float64 {
	const degrees = math.Pi / 180
	centuries := moment.Sub(noon2000).Hours() / 24 / 36525
	mean := 297.8501921 + 445267.1114034*centuries
	sun := (357.5291092 + 35999.0502909*centuries) * degrees
	moon := (134.9633964 + 477198.8675055*centuries) * degrees
	d := mean * degrees
	elongation := mean + 6.289*math.Sin(moon) - 2.100*math.Sin(sun) + 1.274*math.Sin(2*d-moon) +
		0.658*math.Sin(2*d) + 0.214*math.Sin(2*moon) + 0.110*math.Sin(d)
	if elongation = math.Mod(elongation, 360); elongation < 0 {
		elongation += 360
	}
	return elongation
}

const moonSize = 9

var (
	moonBright = frame.Color{R: 164, G: 158, B: 142}
	moonSea    = frame.Color{R: 104, G: 102, B: 98}
	moonShadow = frame.Color{R: 20, G: 26, B: 40}
)

// moonSeas are the moon's dark plains as they stand from the southern half of the world.
var moonSeas = [moonSize]string{
	".........",
	".........",
	".........",
	"......#..",
	".##..##..",
	"..#####..",
	"..##.##..",
	".........",
	".........",
}

// drawMoon draws the moon at an elongation, with the top left LED of its square at (x, y). From the south the
// growing moon is lit on its left and the shrinking moon on its right. From the north it all stands the other
// way up.
func drawMoon(f *frame.Frame, x, y int, elongation float64, southern bool) {
	const middle, radius = float64(moonSize-1) / 2, float64(moonSize) / 2
	edge := math.Cos(elongation * math.Pi / 180)
	for row := range moonSize {
		down := (float64(row) - middle) / radius
		half := math.Sqrt(1 - down*down)
		for column := range moonSize {
			across := (float64(column) - middle) / radius
			if across*across+down*down > 1 {
				continue
			}
			lit := -across > edge*half
			if elongation > 180 {
				lit = across > edge*half
			}
			c := moonBright
			switch {
			case !lit:
				c = moonShadow
			case moonSeas[row][column] == '#':
				c = moonSea
			}
			if southern {
				f.Set(x+column, y+row, c)
			} else {
				f.Set(x+moonSize-1-column, y+moonSize-1-row, c)
			}
		}
	}
}
