// Command app draws the display and serves the device's pages. It only parses arguments here; what
// it does is in internal/app.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	// The device has no zone files, and the display is in the zone of the place chosen for the weather
	_ "time/tzdata"

	"github.com/lahlan-h/celestial-melody/internal/app"
	"github.com/lahlan-h/celestial-melody/internal/buildinfo"
	"github.com/lahlan-h/celestial-melody/internal/httpguard"
)

// maxConnections is far more than a household's phones and laptops use, and little enough memory.
const maxConnections = 64

const (
	exitDone   = 0
	exitFailed = 1
	exitUsage  = 2

	deviceListenAddress = ":80"
	devListenAddress    = ":8080"

	// The Pi has 415 MB for everything. Two of the worst photos the library accepts, padded to the largest upload
	// and sent at once, bring this process to about 80 MB. The limit only keeps garbage from piling up beyond that.
	memoryLimitBytes = 120 << 20
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, arguments []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("app", flag.ContinueOnError)
	flags.SetOutput(stderr)
	dev := flags.Bool("dev", false,
		"run without a panel or a Pi: a 30 Hz ticker asks for the frames and the rest of the device is made up")
	listen := flags.String("listen", "",
		"the address the pages are served on (default "+deviceListenAddress+", or "+devListenAddress+
			" with --dev)")
	data := flags.String("data", "/data/app", "the directory the settings and the photos are kept in")
	panelSocket := flags.String("panel-socket", "/run/celestial/panel.sock", "the panel's socket")
	updaterURL := flags.String("updater-url", "http://127.0.0.1:8081",
		"where the updater of this release answers")
	version := flags.Bool("version", false, "print the version and exit")

	if err := flags.Parse(arguments); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitDone
		}
		return exitUsage
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "app: unexpected argument %q\n", flags.Arg(0))
		flags.Usage()
		return exitUsage
	}
	if *version {
		fmt.Fprintln(stdout, buildinfo.Version)
		return exitDone
	}
	if *listen == "" {
		*listen = deviceListenAddress
		if *dev {
			*listen = devListenAddress
		}
	}

	// GOMEMLIMIT, where it is set, has already been obeyed
	if os.Getenv("GOMEMLIMIT") == "" {
		debug.SetMemoryLimit(memoryLimitBytes)
	}

	logger := log.New(stderr, "app: ", 0)
	listener, err := net.Listen("tcp", *listen)
	if err != nil {
		logger.Print(err)
		return exitFailed
	}
	program, err := app.New(app.Config{
		Version:       buildinfo.Version,
		Notes:         buildinfo.Notes,
		Dev:           *dev,
		DataDirectory: *data,
		PanelSocket:   *panelSocket,
		UpdaterURL:    *updaterURL,
		Port:          listener.Addr().(*net.TCPAddr).Port,
		Getenv:        os.Getenv,
		Transport:     http.DefaultTransport,
		Log:           logger,
	})
	if err != nil {
		listener.Close()
		logger.Print(err)
		return exitFailed
	}

	logger.Printf("version %s, serving on %s", buildinfo.Version, listener.Addr())
	if err := program.Run(ctx, httpguard.LimitConnections(listener, maxConnections)); err != nil {
		logger.Print(err)
		return exitFailed
	}
	return exitDone
}
