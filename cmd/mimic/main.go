// Command mimic is a display without its hardware, in a terminal: it runs the app as `app --dev` does, and draws the
// picture the panel would show beside what the device says about itself. The dashboard is served as usual.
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
	"syscall"
	// The display is in the zone of the place chosen for the weather, and the container has no zone files
	_ "time/tzdata"

	"github.com/lahlan-h/celestial-melody/internal/app"
	"github.com/lahlan-h/celestial-melody/internal/buildinfo"
	"github.com/lahlan-h/celestial-melody/internal/mimic"
)

const (
	exitDone   = 0
	exitFailed = 1
	exitUsage  = 2
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(ctx context.Context, arguments []string, terminalInput, terminalOutput *os.File, stderr io.Writer) int {
	flags := flag.NewFlagSet("mimic", flag.ContinueOnError)
	flags.SetOutput(stderr)
	listen := flags.String("listen", ":8080", "the address the dashboard is served on")
	data := flags.String("data", "build/dev-data", "the directory the settings and the photos are kept in")

	if err := flags.Parse(arguments); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitDone
		}
		return exitUsage
	}
	if flags.NArg() != 0 {
		fmt.Fprintf(stderr, "mimic: unexpected argument %q\n", flags.Arg(0))
		flags.Usage()
		return exitUsage
	}

	terminal, err := mimic.OpenTerminal(terminalInput, terminalOutput)
	if err != nil {
		fmt.Fprintf(stderr, "mimic: %v\n", err)
		return exitFailed
	}
	// While the mimic is drawn, a line written to the terminal would land in the picture
	recentLog := &mimic.RecentLog{}
	log.SetOutput(recentLog)
	err = errors.Join(runDevice(ctx, *listen, *data, terminal, recentLog), terminal.Close())
	if err != nil {
		for _, logged := range recentLog.Lines() {
			fmt.Fprintln(stderr, logged)
		}
		fmt.Fprintf(stderr, "mimic: %v\n", err)
		return exitFailed
	}
	return exitDone
}

// runDevice runs the app and draws it until the context ends or either of them fails.
func runDevice(
	ctx context.Context, listenAddress, dataDirectory string, terminal *mimic.Terminal, recentLog *mimic.RecentLog,
) error {
	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		return err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	program, err := app.New(app.Config{
		Version:       buildinfo.Version,
		Dev:           true,
		DataDirectory: dataDirectory,
		Port:          port,
		Getenv:        os.Getenv,
		Transport:     http.DefaultTransport,
		Log:           log.New(recentLog, "", 0),
	})
	if err != nil {
		listener.Close()
		return err
	}

	ctx, stop := context.WithCancel(ctx)
	defer stop()
	appStopped := make(chan error, 1)
	go func() {
		appStopped <- program.Run(ctx, listener)
		// Without the app there is nothing to draw
		stop()
	}()
	drawingErr := mimic.Run(ctx, mimic.Config{
		// The app trusts what comes from the device itself, so the mimic is let in during the set-up and behind a PIN
		DeviceURL:    fmt.Sprintf("http://127.0.0.1:%d", port),
		DashboardURL: fmt.Sprintf("http://localhost:%d", port),
		Window:       terminal,
		Log:          recentLog,
	})
	stop()
	return errors.Join(drawingErr, <-appStopped)
}
