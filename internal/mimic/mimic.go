// Package mimic draws a display that runs without its hardware in a terminal: the picture the panel would be sent,
// beside what the device says about itself. It reads both from the app's own API, as a dashboard does, and its keys
// turn the switches that the app has for what only hardware can do.
package mimic

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"
	"slices"
	"sync"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	clearScreen = "\x1b[2J"
	// Rows and columns count from 1
	moveToRow = "\x1b[%d;1H"

	// How often the window's size and the log are looked at while nothing else changes
	lookInterval = time.Second
)

// Window is what the mimic is drawn on: a Terminal.
type Window interface {
	io.Writer
	Size() (columns, rows int, err error)
}

// Config is everything the mimic is told at start. All of it is required.
type Config struct {
	// DeviceURL is where the app that runs without hardware answers, for example http://127.0.0.1:8080.
	DeviceURL string
	// DashboardAddress is where the person at the terminal opens the dashboard, for example localhost:8080.
	DashboardAddress string
	// PhoneAddress is where a phone on the same network opens it, or empty when nobody knows. Not required.
	PhoneAddress string
	Window       Window
	// Keys is what is typed at the terminal, a key at a time.
	Keys io.Reader
	// Log is what the device has logged.
	Log *RecentLog
}

// Run draws the device until the context ends or the key to quit is pressed.
func Run(ctx context.Context, config Config) error {
	ctx, stop := context.WithCancel(ctx)
	watched := device{url: config.DeviceURL, client: &http.Client{}}
	pictures := make(chan *frame.Frame)
	states := make(chan deviceState)

	var watchers sync.WaitGroup
	watchers.Go(func() { watched.watchPicture(ctx, pictures) })
	watchers.Go(func() { watched.watchState(ctx, states) })
	pressed := make(chan byte)
	go readKeys(ctx, config.Keys, pressed)
	watchers.Go(func() {
		watched.obeyKeys(ctx, pressed, states, config.Log)
		stop()
	})
	defer watchers.Wait()
	defer stop()

	look := time.NewTicker(lookInterval)
	defer look.Stop()

	painter := painter{window: bufio.NewWriter(config.Window)}
	// Until the device has sent a picture the panel is dark
	picture := &frame.Frame{}
	described := []line{{}, {text: "The mimic device is starting"}}
	for {
		columns, rows, err := config.Window.Size()
		if err != nil {
			return err
		}
		lines := withLog(described, config.Log.Lines(), pictureBoxRows, informationColumns(columns))
		if err := painter.paint(columns, rows, compose(columns, rows, picture, lines)); err != nil {
			return err
		}

		select {
		case <-ctx.Done():
			return nil
		case picture = <-pictures:
		case state := <-states:
			described = describe(state, config.DashboardAddress, config.PhoneAddress)
		case <-look.C:
		}
	}
}

// painter sends the window the rows that are not on it yet.
type painter struct {
	window        *bufio.Writer
	columns, rows int
	painted       []string
}

func (p *painter) paint(columns, rows int, screen []string) error {
	// A window that changed its size has moved what was on it, and a shorter screen leaves rows of the longer one
	if columns != p.columns || rows != p.rows || len(screen) != len(p.painted) {
		p.columns, p.rows, p.painted = columns, rows, make([]string, len(screen))
		p.window.WriteString(clearScreen)
	}
	for row, text := range screen {
		if text != p.painted[row] {
			fmt.Fprintf(p.window, moveToRow, row+1)
			p.window.WriteString(text)
		}
	}
	p.painted = slices.Clone(screen)
	return p.window.Flush()
}
