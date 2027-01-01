package app

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/color"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/books"
	"github.com/lahlan-h/celestial-melody/internal/settings"
)

const (
	// demoPlace is where the preview's weather is for until another place is chosen.
	demoPlace = "Melbourne"
	// demoSide is more than the dashboard ever shows of a photo.
	demoSide = 640
)

// furnishPreview gives a preview that has never been used something to show: a few drawn photos, with the
// planets and the weather between them often enough to see all of it in a minute, and books for the garden.
func (a *App) furnishPreview() {
	_, err := os.Stat(filepath.Join(a.config.DataDirectory, settings.FileName))
	if !errors.Is(err, fs.ErrNotExist) {
		return
	}
	a.preview.isNew = true

	if err := a.settings.Patch([]byte(
		`{"layout":"photos","photos":{"interval_seconds":10,"info_every":2,"overlay":"clock"}}`)); err != nil {
		a.config.Log.Printf("the preview keeps the usual layout: %v", err)
	}
	a.furnishBooks()
	if len(a.library.Albums()) > 0 {
		return
	}
	album, err := a.library.CreateAlbum("Skies")
	if err != nil {
		a.config.Log.Printf("the preview has no demo photos: %v", err)
		return
	}
	for _, sky := range []func(x, y float64) color.NRGBA{sunset, moonrise, aurora, morning} {
		content, err := paint(sky)
		if err == nil {
			_, err = a.library.AddPhoto(album.ID, content)
		}
		if err != nil {
			a.config.Log.Printf("a demo photo is missing: %v", err)
		}
	}
}

// demoBooks are classics that belong to everybody. finishedDaysAgo is how long before today each was finished.
var demoBooks = []struct {
	title, author   string
	published       int
	state           books.State
	finishedDaysAgo int
}{
	{"Middlemarch", "George Eliot", 1871, books.Planned, 0},
	{"The Moonstone", "Wilkie Collins", 1868, books.Planned, 0},
	{"Walden", "Henry David Thoreau", 1854, books.Planned, 0},
	{"Jane Eyre", "Charlotte Brontë", 1847, books.Reading, 0},
	{"The Time Machine", "H. G. Wells", 1895, books.Reading, 0},
	{"Pride and Prejudice", "Jane Austen", 1813, books.Read, 0},
	{"Frankenstein", "Mary Shelley", 1818, books.Read, 1},
	{"Persuasion", "Jane Austen", 1817, books.Read, 3},
	{"My Brilliant Career", "Miles Franklin", 1901, books.Read, 6},
	{"The War of the Worlds", "H. G. Wells", 1898, books.Read, 9},
	{"Great Expectations", "Charles Dickens", 1861, books.Read, 14},
	{"Wuthering Heights", "Emily Brontë", 1847, books.Read, 21},
	{"Dracula", "Bram Stoker", 1897, books.Read, 400},
	{"Cranford", "Elizabeth Gaskell", 1853, books.Read, 430},
}

// demoTarget is few enough books for the garden of a new preview to be well on its way.
const demoTarget = 12

// furnishBooks gives a new preview a year of reading that has begun, and something of an earlier one.
func (a *App) furnishBooks() {
	today := books.DateOf(time.Now())
	err := a.books.SetTarget(today.Year(), new(demoTarget))
	for _, demo := range demoBooks {
		book := books.Book{State: demo.state,
			Details: books.Details{Title: demo.title, Author: demo.author, FirstPublished: &demo.published}}
		if demo.state == books.Read {
			finished := today.AddDate(0, 0, -demo.finishedDaysAgo)
			if demo.finishedDaysAgo < 365 && finished.Year() < today.Year() {
				// Early in January they were all read today, or the garden would be empty
				finished = today.Time
			}
			book.FinishedOn = &books.Date{Time: finished}
		}
		_, added := a.books.Add(book, today)
		err = errors.Join(err, added)
	}
	if err != nil {
		a.config.Log.Printf("a demo book is missing: %v", err)
	}
}

// placePreview chooses a place for the weather of a new preview, if the internet can be reached.
func (a *App) placePreview(ctx context.Context) {
	if !a.preview.isNew {
		return
	}
	places, err := a.places.SearchPlaces(ctx, demoPlace)
	if err != nil || len(places) == 0 {
		a.config.Log.Printf("the preview has no weather until a place is chosen: %v", err)
		return
	}
	// The search took a moment, and whoever chose a place meanwhile meant it
	if a.settings.Current().Weather.Place != nil {
		return
	}
	patch, err := json.Marshal(map[string]any{"weather": map[string]any{"place": places[0]}})
	if err == nil {
		err = a.settings.Patch(patch)
	}
	if err != nil {
		a.config.Log.Printf("the preview has no weather until a place is chosen: %v", err)
		return
	}
	a.applySettings()
}

// paint draws a picture from a function of its place, x and y going from 0 at the top left to 1.
func paint(colorAt func(x, y float64) color.NRGBA) ([]byte, error) {
	picture := image.NewNRGBA(image.Rect(0, 0, demoSide, demoSide))
	for y := range demoSide {
		for x := range demoSide {
			picture.SetNRGBA(x, y, colorAt(float64(x)/demoSide, float64(y)/demoSide))
		}
	}
	var encoded bytes.Buffer
	err := png.Encode(&encoded, picture)
	return encoded.Bytes(), err
}

func sunset(x, y float64) color.NRGBA {
	const horizon = 0.62
	sky := blend(rgb(52, 24, 92), rgb(255, 128, 52), y/horizon)
	if y < horizon {
		return blend(rgb(255, 226, 120), sky, edge(math.Hypot(x-0.5, y-0.5), 0.17))
	}
	// The sun's reflection breaks up into bands on the water
	band := 0.5 + 0.5*math.Sin((y-horizon)*150)
	glitter := band * (1 - edge(math.Abs(x-0.5), 0.05+0.25*(y-horizon)))
	return blend(blend(rgb(120, 46, 84), rgb(20, 16, 52), (y-horizon)/(1-horizon)), rgb(255, 170, 80), glitter)
}

func moonrise(x, y float64) color.NRGBA {
	sky := blend(rgb(6, 8, 34), rgb(44, 58, 122), y)
	moon := edge(math.Hypot(x-0.66, y-0.32), 0.15)
	shadow := 1 - edge(math.Hypot(x-0.59, y-0.28), 0.15)
	sky = blend(rgb(250, 240, 208), sky, math.Max(moon, shadow))
	return blend(rgb(8, 10, 24), sky, edge(ridge(x, 0.76, 0.09)-y, 0))
}

func aurora(x, y float64) color.NRGBA {
	curtain := 0.36 + 0.1*math.Sin(x*7) + 0.04*math.Sin(x*17+1)
	glow := math.Exp(-math.Pow((y-curtain)/0.17, 2))
	sky := blend(rgb(5, 7, 28), blend(rgb(40, 240, 150), rgb(150, 60, 220), 1-y/curtain), glow)
	return blend(rgb(4, 12, 18), sky, edge(ridge(x+0.4, 0.8, 0.06)-y, 0))
}

func morning(x, y float64) color.NRGBA {
	sky := blend(rgb(86, 168, 244), rgb(255, 232, 196), y*1.3)
	for _, hill := range []struct {
		height, offset float64
		color          color.NRGBA
	}{
		{0.56, 0, rgb(130, 172, 190)}, {0.68, 0.5, rgb(66, 134, 112)}, {0.82, 0.9, rgb(30, 86, 62)},
	} {
		sky = blend(hill.color, sky, edge(ridge(x+hill.offset, hill.height, 0.07)-y, 0))
	}
	return sky
}

// ridge is the height of a line of hills.
func ridge(x, height, swing float64) float64 {
	return height + swing*(math.Sin(x*6.5)+0.4*math.Sin(x*15+2))
}

// edge goes from 0 to 1 over a few pixels where the distance passes the limit.
func edge(distance, limit float64) float64 {
	return min(max((distance-limit)*demoSide/3, 0), 1)
}

func rgb(r, g, b uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: 255} }

// blend goes from one colour to another as the share goes from 0 to 1.
func blend(from, to color.NRGBA, share float64) color.NRGBA {
	share = min(max(share, 0), 1)
	mix := func(from, to uint8) uint8 { return uint8(float64(from) + (float64(to)-float64(from))*share) }
	return rgb(mix(from.R, to.R), mix(from.G, to.G), mix(from.B, to.B))
}
