package scene

import (
	"math"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

// The Earth is seen from far off, as a globe whose middle is below the panel. Whoever looks is over the
// Southern Ocean, north up, so that Australia lies in the visible half. From further south it would be wider on
// the panel, but squashed; from further north Tasmania would fall off the foot.
const (
	globeX, globeTop = 31.5, 22
	globeRadius      = 45
	globeY           = globeTop + globeRadius
	viewLongitude    = 134
	viewLatitude     = -50
	// firstGlobeRow is a little above the globe's top, for the LEDs it only partly fills
	firstGlobeRow = globeTop - 2
)

const radiansPerDegree = math.Pi / 180

// tint is a colour while it is being mixed, in levels of 0 to 255.
type tint [3]float64

func (from tint) toward(to tint, share float64) tint {
	share = min(1, max(0, share))
	for channel := range from {
		from[channel] += (to[channel] - from[channel]) * share
	}
	return from
}

func (from tint) color() frame.Color {
	return frame.Color{R: uint8(from[0]), G: uint8(from[1]), B: uint8(from[2])}
}

// What the ground is made of: the red centre, the green coasts and the ranges by day, and by night the land just
// told from the sea.
var (
	desertTint     = tint{206, 92, 34}
	scrubTint      = tint{186, 124, 52}
	forestTint     = tint{58, 118, 40}
	jungleTint     = tint{26, 98, 40}
	oceanTint      = tint{4, 26, 92}
	shelfTint      = tint{10, 62, 128}
	nightLandTint  = tint{30, 62, 112}
	nightOceanTint = tint{3, 10, 36}
	dayAirTint     = tint{70, 156, 255}
	nightAirTint   = tint{56, 122, 216}
)

var cityColor = frame.Color{R: 255, G: 166, B: 62}

// cities are the lights of the night side, each at its level.
var cities = []struct {
	at    earthPlace
	level int
}{
	{earthPlace{151.0, -33.8}, 255}, {earthPlace{145.0, -37.7}, 255}, {earthPlace{152.9, -27.5}, 220},
	{earthPlace{116.0, -32.0}, 210}, {earthPlace{138.7, -34.9}, 190}, {earthPlace{130.95, -12.6}, 130},
	{earthPlace{147.2, -42.8}, 130}, {earthPlace{146.6, -19.4}, 120}, {earthPlace{149.1, -35.3}, 140},
	{earthPlace{133.9, -23.7}, 90}, {earthPlace{145.6, -17.0}, 100}, {earthPlace{151.6, -32.8}, 160},
}

// suburbsFrom is the level from which a city is large enough to light a second LED.
const suburbsFrom = 190

// globePixel is an LED of the Earth.
type globePixel struct {
	x, y       uint8
	day, night frame.Color
	// filled is how much of the LED the globe fills, sunlight how brightly a cloud there is lit, and haze how
	// much of the air's edge lies before it, where no cloud shows. All are out of 256.
	filled, sunlight, haze int
	// cloudU and cloudV are where on the map of clouds it lies, in 1/256ths of a cell.
	cloudU, cloudV int
	// inland is how far into the continent it lies, out of 256: weather gathers there.
	inland int
}

// project turns a place into a position on the panel. facing is above 0 on the side that is seen.
func project(at earthPlace) (x, y, facing float64) {
	const tilt = viewLatitude * radiansPerDegree
	sinEast, cosEast := math.Sincos((at.longitude - viewLongitude) * radiansPerDegree)
	sinNorth, cosNorth := math.Sincos(at.latitude * radiansPerDegree)
	x = globeX + globeRadius*cosNorth*sinEast
	y = globeY - globeRadius*(math.Cos(tilt)*sinNorth-math.Sin(tilt)*cosNorth*cosEast)
	return x, y, math.Sin(tilt)*sinNorth + math.Cos(tilt)*cosNorth*cosEast
}

// unproject is the place seen at a position on the panel. Beside the globe it is the nearest one on its edge.
func unproject(x, y float64) earthPlace {
	const tilt = viewLatitude * radiansPerDegree
	across, up := fromGlobeMiddle(x, y)
	inward := max(1, math.Hypot(across, up)*1.0001)
	across, up = across/inward, up/inward
	toward := math.Sqrt(1 - across*across - up*up)
	north := math.Asin(toward*math.Sin(tilt) + up*math.Cos(tilt))
	east := math.Atan2(across, toward*math.Cos(tilt)-up*math.Sin(tilt))
	return earthPlace{viewLongitude + east/radiansPerDegree, north / radiansPerDegree}
}

// fromGlobeMiddle is how far a position is from the middle of the globe, as shares of its radius.
func fromGlobeMiddle(x, y float64) (across, up float64) {
	return (x - globeX) / globeRadius, (globeY - y) / globeRadius
}

// groundAt is what a place looks like by day and by night, and whether it is land.
func groundAt(at earthPlace) (day, night tint, isLand bool) {
	if at.isInside(mainland) {
		// Dry in the middle and the west; green along the east, the north and the far south-west
		const middleLongitude, middleLatitude = 131, -25
		reach := 16.0
		if at.longitude > middleLongitude {
			reach = 19
		}
		fromDesert := math.Hypot((at.longitude-middleLongitude)/reach, (at.latitude-middleLatitude)/9)
		day = desertTint.toward(scrubTint, (fromDesert-0.55)*2).toward(forestTint, (fromDesert-1.0)*3.2)
		return day, nightLandTint, true
	}
	if at.isInside(tasmania) {
		return forestTint, nightLandTint, true
	}
	for _, coast := range otherLands {
		if at.isInside(coast) {
			return jungleTint, nightLandTint, true
		}
	}
	return oceanTint, nightOceanTint, false
}

// paintGlobe works out every LED of the Earth.
func paintGlobe() []globePixel {
	var globe []globePixel
	for y := firstGlobeRow; y < frame.Height; y++ {
		for x := range frame.Width {
			if pixel, isGlobe := globePixelAt(x, y); isGlobe {
				globe = append(globe, pixel)
			}
		}
	}
	lightCities(globe)
	findInland(globe)
	return globe
}

// globePixelAt takes the ground at many points of the LED, so that a coast is as soft as it is far away.
func globePixelAt(x, y int) (pixel globePixel, isGlobe bool) {
	const pointsAcross = 5
	const points = pointsAcross * pointsAcross
	var day, night tint
	filled, hasLand := 0, false
	for point := range points {
		pointX := float64(x) + (float64(point%pointsAcross)+0.5)/pointsAcross - 0.5
		pointY := float64(y) + (float64(point/pointsAcross)+0.5)/pointsAcross - 0.5
		if across, up := fromGlobeMiddle(pointX, pointY); across*across+up*up >= 1 {
			continue
		}
		filled++
		byDay, byNight, isLand := groundAt(unproject(pointX, pointY))
		hasLand = hasLand || isLand
		for channel := range day {
			day[channel] += byDay[channel]
			night[channel] += byNight[channel]
		}
	}
	if filled == 0 {
		return globePixel{}, false
	}
	for channel := range day {
		day[channel] /= float64(filled)
		night[channel] /= float64(filled)
	}

	at := unproject(float64(x), float64(y))
	if !hasLand && isNearCoast(at) {
		day = day.toward(shelfTint, 0.8)
	}
	// The air is thickest where the eye passes through most of it, at the edge
	air := min(1, max(0, (math.Hypot(fromGlobeMiddle(float64(x), float64(y)))-0.93)/0.07))
	return globePixel{
		x: uint8(x), y: uint8(y),
		day:      day.toward(dayAirTint, air*air*0.95).color(),
		night:    night.toward(nightAirTint, air*0.95).color(),
		filled:   filled * 256 / points,
		sunlight: int(256 * (1 - 0.45*air)),
		haze:     int(256 * air),
		cloudU:   int((at.longitude + 360) * 0.7 * 256),
		cloudV:   int((at.latitude + 90) * 1.05 * 256),
	}, true
}

func isNearCoast(at earthPlace) bool {
	for _, by := range [...]earthPlace{{1.6, 0}, {-1.6, 0}, {0, 1.8}, {0, -1.8}} {
		near := earthPlace{at.longitude + by.longitude, at.latitude + by.latitude}
		if near.isInside(mainland) || near.isInside(tasmania) {
			return true
		}
	}
	return false
}

func lightCities(globe []globePixel) {
	for _, city := range cities {
		x, y, _ := project(city.at)
		column, row := int(x+0.5), int(y+0.5)
		// The largest cities are on the coasts, and their suburbs spread away from the sea
		suburbs := column + 1
		if x > globeX {
			suburbs = column - 1
		}
		for index := range globe {
			pixel := &globe[index]
			switch {
			case int(pixel.y) != row:
			case int(pixel.x) == column:
				pixel.night = scaled(cityColor, city.level)
			case int(pixel.x) == suburbs && city.level >= suburbsFrom:
				pixel.night = scaled(cityColor, city.level*5/8)
			}
		}
	}
}

// findInland works out how much of the mainland lies round each LED.
func findInland(globe []globePixel) {
	const around = 3
	const whole = (2*around + 1) * (2*around + 1)
	var land [frame.Height][frame.Width]int
	for _, pixel := range globe {
		if pixel.filled == 256 && unproject(float64(pixel.x), float64(pixel.y)).isInside(mainland) {
			land[pixel.y][pixel.x] = 1
		}
	}
	for index := range globe {
		pixel := &globe[index]
		left, right := max(0, int(pixel.x)-around), min(frame.Width-1, int(pixel.x)+around)
		top, bottom := max(0, int(pixel.y)-around), min(frame.Height-1, int(pixel.y)+around)
		found := 0
		for y := top; y <= bottom; y++ {
			for x := left; x <= right; x++ {
				found += land[y][x]
			}
		}
		// With land on half of the LEDs round it a place counts as wholly inland
		pixel.inland = min(256, found*2*256/whole)
	}
}
