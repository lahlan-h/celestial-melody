package special

import (
	"math"
	"time"
)

// vector is a direction. In the equatorial frame x points to the March equinox and z to the north
// celestial pole; over a place on Earth x is east, y north and z straight up.
type vector struct{ x, y, z float64 }

func (a vector) dot(b vector) float64 { return a.x*b.x + a.y*b.y + a.z*b.z }

func (a vector) cross(b vector) vector {
	return vector{a.y*b.z - a.z*b.y, a.z*b.x - a.x*b.z, a.x*b.y - a.y*b.x}
}

func (a vector) toward(b vector, t float64) vector {
	return vector{a.x + (b.x-a.x)*t, a.y + (b.y-a.y)*t, a.z + (b.z-a.z)*t}
}

func (a vector) normal() vector {
	l := math.Sqrt(a.dot(a))
	return vector{a.x / l, a.y / l, a.z / l}
}

const radiansPerDegree = math.Pi / 180

// eclipticTilt is the Earth's axial tilt at J2000.
const eclipticTilt = 23.43928 * radiansPerDegree

func fromEquatorial(ascension, declination float64) vector {
	sinA, cosA := math.Sincos(ascension * radiansPerDegree)
	sinD, cosD := math.Sincos(declination * radiansPerDegree)
	return vector{cosD * cosA, cosD * sinA, sinD}
}

func fromEcliptic(v vector) vector {
	sin, cos := math.Sincos(eclipticTilt)
	return vector{v.x, v.y*cos - v.z*sin, v.y*sin + v.z*cos}
}

// Place is where on Earth the sky is seen from.
type Place struct {
	// Latitude and Longitude are in degrees north and east.
	Latitude, Longitude float64
	// Zone is the time its clocks show.
	Zone *time.Location
}

// earthTurnsInADay is counted against the stars, which is why they come round four minutes earlier each
// night.
const earthTurnsInADay = 1.00273781191135448

// turned is how far the Earth has turned under the J2000 stars at a place, in degrees, never wrapped:
// the right ascension then on its meridian. days counts from noon UTC on 1 January 2000.
func (p Place) turned(days float64) float64 {
	return 360*(0.7790572732640+earthTurnsInADay*days) + p.Longitude
}

// overhead is the turn from the equatorial frame to a place's east, north and up.
type overhead struct{ sinT, cosT, sinL, cosL float64 }

func (p Place) overhead(turned float64) overhead {
	var o overhead
	o.sinT, o.cosT = math.Sincos(math.Mod(turned, 360) * radiansPerDegree)
	o.sinL, o.cosL = math.Sincos(p.Latitude * radiansPerDegree)
	return o
}

func (o *overhead) see(v vector) vector {
	meridian := v.x*o.cosT + v.y*o.sinT
	east := v.y*o.cosT - v.x*o.sinT
	return vector{east, o.cosL*v.z - o.sinL*meridian, o.cosL*meridian + o.sinL*v.z}
}
