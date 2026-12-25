// Command updater installs releases on a device and serves the recovery page. It only parses
// arguments here; what it does is in internal/updater and internal/registry.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/buildinfo"
	"github.com/lahlan-h/celestial-melody/internal/bundle"
	"github.com/lahlan-h/celestial-melody/internal/device"
	"github.com/lahlan-h/celestial-melody/internal/httpguard"
	"github.com/lahlan-h/celestial-melody/internal/registry"
	"github.com/lahlan-h/celestial-melody/internal/updater"
)

// maxConnections is far more than a household's phones and laptops use, and little enough memory.
const maxConnections = 64

const (
	exitDone   = 0
	exitFailed = 1
	exitUsage  = 2

	// Everything one check or one download may ask of the registry.
	overallLimit    = 5 * time.Minute
	clockSyncedFlag = "/run/systemd/timesync/synchronized"
	systemctl       = "/usr/bin/systemctl"
	eraseDataUnit   = "celestial-erase-data.service"
)

const usage = `usage: updater <verb>

verbs:
  serve [flags]       run the updater: install releases, confirm them, serve the recovery page
  self-check          prove this program can fetch the channel's release from the registry
  verify <image-ref>  check that a pushed image is one a device would install
  manifest <dir>      write the MANIFEST of a release directory
  --version           print the version

The registry is set by the environment: ` + registry.EnvironmentImage + `, ` + registry.EnvironmentChannel + `, ` +
	registry.EnvironmentURL + `.

flags of serve:
`

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Getenv, os.Stdout, os.Stderr))
}

func run(ctx context.Context, arguments []string, getenv func(string) string, stdout, stderr io.Writer) int {
	serveFlags := flag.NewFlagSet("updater serve", flag.ContinueOnError)
	serveFlags.SetOutput(stderr)
	listen := serveFlags.String("listen", ":8081", "the address the status and the recovery page are served on")
	data := serveFlags.String("data", "/data", "the data filesystem")
	runDirectory := serveFlags.String("run", "/run/celestial", "the selector's run directory")
	selector := serveFlags.String("selector", "/usr/local/lib/celestial/selector", "the selector program")
	appURL := serveFlags.String("app-url", "http://127.0.0.1:80", "where the app of this release answers")

	usageError := func(message string) int {
		fmt.Fprintf(stderr, "updater: %s\n\n%s", message, usage)
		serveFlags.PrintDefaults()
		return exitUsage
	}
	failed := func(err error) int {
		fmt.Fprintf(stderr, "updater: %v\n", err)
		return exitFailed
	}
	if len(arguments) == 0 {
		return usageError("no verb given")
	}
	verb, rest := arguments[0], arguments[1:]

	switch verb {
	case "--version":
		fmt.Fprintln(stdout, buildinfo.Version)
		return exitDone

	case "manifest":
		if len(rest) != 1 {
			return usageError("manifest takes one release directory")
		}
		if err := bundle.WriteManifest(rest[0]); err != nil {
			return failed(err)
		}
		return exitDone

	case "self-check":
		if len(rest) != 0 {
			return usageError("self-check takes no arguments")
		}
		settings, err := registry.SettingsFromEnvironment(getenv)
		if err != nil {
			return failed(err)
		}
		selfCheck := func(ctx context.Context, client *registry.Client) (registry.Release, error) {
			return updater.SelfCheck(ctx, client, settings.Reference)
		}
		release, err := reach(ctx, settings, selfCheck)
		if err != nil {
			return failed(err)
		}
		fmt.Fprintf(stdout, "ok: %s is release %s, version %s\n", settings.Reference, release.ID, release.Version)
		return exitDone

	case "verify":
		if len(rest) != 1 {
			return usageError("verify takes one image reference")
		}
		settings, err := registry.SettingsForImage(rest[0], getenv)
		if err != nil {
			return failed(err)
		}
		if settings.Reference == "" {
			return usageError("verify needs a tag or a digest, as in ghcr.io/owner/name:1.2.3")
		}
		verify := func(ctx context.Context, client *registry.Client) (registry.Release, error) {
			scratch, err := os.MkdirTemp("", "updater-verify-")
			if err != nil {
				return registry.Release{}, err
			}
			defer os.RemoveAll(scratch)
			return updater.Verify(ctx, client, settings.Reference, scratch)
		}
		release, err := reach(ctx, settings, verify)
		if err != nil {
			return failed(fmt.Errorf("%s is not installable: %w", rest[0], err))
		}
		fmt.Fprintf(stdout, "ok: %s is release %s, version %s\n", rest[0], release.ID, release.Version)
		return exitDone

	case "serve":
		if err := serveFlags.Parse(rest); err != nil {
			if errors.Is(err, flag.ErrHelp) {
				return exitDone
			}
			return exitUsage
		}
		if serveFlags.NArg() != 0 {
			return usageError("serve takes flags only")
		}
		if err := serve(ctx, getenv, stderr, *listen, *data, *runDirectory, *selector, *appURL); err != nil {
			return failed(err)
		}
		return exitDone
	}
	return usageError("unknown verb " + verb)
}

// reach runs one registry task under the overall limit.
func reach(ctx context.Context, settings registry.Settings,
	task func(context.Context, *registry.Client) (registry.Release, error)) (registry.Release, error) {
	client, err := registry.New(settings, registry.DefaultTimeouts)
	if err != nil {
		return registry.Release{}, err
	}
	ctx, cancel := context.WithTimeout(ctx, overallLimit)
	defer cancel()
	return task(ctx, client)
}

func serve(ctx context.Context, getenv func(string) string, stderr io.Writer,
	listen, data, runDirectory, selector, appURL string) error {
	settings, err := registry.SettingsFromEnvironment(getenv)
	if err != nil {
		return err
	}
	// Release paths are handed to other programs, so they must mean the same from anywhere
	for _, path := range []*string{&data, &runDirectory, &selector} {
		if *path, err = filepath.Abs(*path); err != nil {
			return err
		}
	}

	// The staged updater's self-check must try the registry this updater was told to use
	var stagedEnvironment []string
	for _, key := range []string{registry.EnvironmentImage, registry.EnvironmentChannel, registry.EnvironmentURL} {
		if value := getenv(key); value != "" {
			stagedEnvironment = append(stagedEnvironment, key+"="+value)
		}
	}

	service, err := updater.New(updater.Config{
		Version:           buildinfo.Version,
		Data:              data,
		AppURL:            appURL,
		Registry:          settings,
		Timeouts:          registry.DefaultTimeouts,
		Overall:           overallLimit,
		Selector:          updater.NewCommandSelector(selector, data, runDirectory),
		RunProgram:        updater.Execute,
		StagedEnvironment: stagedEnvironment,
		IsMounted:         updater.IsMounted,
		EraseData: func(ctx context.Context) error {
			_, err := updater.Execute(ctx, updater.Command{
				Program:   systemctl,
				Arguments: []string{"start", "--no-block", eraseDataUnit},
				Limit:     30 * time.Second,
			})
			return err
		},
		Clock:           updater.SystemClock{},
		ClockSyncedFlag: clockSyncedFlag,
		FreeSpace:       updater.FreeSpace,
		SyncFilesystem:  updater.SyncFilesystem,
		Temperature: func() (float64, bool) {
			reading := device.NewSystem("/proc", "/sys", data).Temperature()
			return reading.Value, reading.Available
		},
		Log: log.New(stderr, "updater: ", 0),
	})
	if err != nil {
		return err
	}

	listener, err := net.Listen("tcp", listen)
	if err != nil {
		return err
	}
	return service.Serve(ctx, httpguard.LimitConnections(listener, maxConnections))
}
