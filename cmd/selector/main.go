// Command selector decides which release a device runs. It is installed once and never updated, so
// it only parses arguments here; everything it decides is in internal/release.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/buildinfo"
	"github.com/lahlan-h/celestial-melody/internal/release"
)

const (
	exitDone    = 0
	exitRefused = 1
	exitUsage   = 2
)

const usage = `usage: selector [flags] <verb>

verbs:
  select                    start one generation: choose the release to run
  status                    print the release state as JSON
  switch <id>               make an installed release pending and restart the generation
  commit                    make the running pending release the current one
  rollback --reason=<text>  give the pending release up and restart the generation
  revert                    go back to the previous release and restart the generation
  deadline                  roll the running pending release back if it is still unconfirmed
  fallback <unit>           take the running release out of service after a unit kept failing

flags:
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(arguments []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("selector", flag.ContinueOnError)
	flags.SetOutput(stderr)
	flags.Usage = func() {
		fmt.Fprint(stderr, usage)
		flags.PrintDefaults()
	}
	data := flags.String("data", "/data", "the data filesystem")
	runDirectory := flags.String("run", "/run/celestial", "where the symlink current and select.json are written")
	factory := flags.String("factory", "/usr/local/lib/celestial/factory", "the factory release")
	systemctl := flags.String("systemctl", "/usr/bin/systemctl", "the systemctl program")
	requireMount := flags.Bool("require-mount", true, "use the data directory only if it is a mount point")
	fallbackWait := flags.Duration("fallback-wait", 30*time.Second,
		"how long fallback waits before it restarts a failing factory release")
	version := flags.Bool("version", false, "print the version and exit")

	if err := flags.Parse(arguments); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return exitDone
		}
		return exitUsage
	}
	if *version {
		fmt.Fprintln(stdout, buildinfo.Version)
		return exitDone
	}

	config := release.Config{
		RequireMount: *requireMount,
		Systemctl:    *systemctl,
		RunCommand:   runCommand,
		FallbackWait: *fallbackWait,
		Sleep:        time.Sleep,
		Now:          time.Now,
		Log:          stderr,
	}
	// The symlink holds these paths, so they must mean the same from every working directory
	for _, path := range []struct {
		given    string
		absolute *string
	}{{*data, &config.Data}, {*runDirectory, &config.Run}, {*factory, &config.Factory}} {
		absolute, err := filepath.Abs(path.given)
		if err != nil {
			fmt.Fprintf(stderr, "selector: %v\n", err)
			return exitRefused
		}
		*path.absolute = absolute
	}
	selector := release.New(config)

	verb, rest := flags.Arg(0), flags.Args()
	if len(rest) > 0 {
		rest = rest[1:]
	}
	usageError := func(message string) int {
		fmt.Fprintf(stderr, "selector: %s\n\n", message)
		flags.Usage()
		return exitUsage
	}
	withoutArguments := func(action func() error) int {
		if len(rest) != 0 {
			return usageError(verb + " takes no arguments")
		}
		return finish(stderr, verb, action())
	}

	switch verb {
	case "select":
		return withoutArguments(selector.Select)
	case "status":
		return withoutArguments(func() error { return selector.Status(stdout) })
	case "commit":
		return withoutArguments(selector.Commit)
	case "revert":
		return withoutArguments(selector.Revert)
	case "deadline":
		return withoutArguments(selector.Deadline)
	case "switch":
		if len(rest) != 1 {
			return usageError("switch takes one release id")
		}
		return finish(stderr, verb, selector.Switch(rest[0]))
	case "fallback":
		if len(rest) != 1 || rest[0] == "" {
			return usageError("fallback takes the name of the unit that kept failing")
		}
		return finish(stderr, verb, selector.Fallback(rest[0]))
	case "rollback":
		rollbackFlags := flag.NewFlagSet("rollback", flag.ContinueOnError)
		rollbackFlags.SetOutput(io.Discard)
		reason := rollbackFlags.String("reason", "", "")
		err := rollbackFlags.Parse(rest)
		if err != nil || rollbackFlags.NArg() != 0 || strings.TrimSpace(*reason) == "" {
			return usageError("rollback takes --reason=<text> and nothing else")
		}
		return finish(stderr, verb, selector.Rollback(*reason))
	case "":
		return usageError("no verb given")
	}
	return usageError("unknown verb " + verb)
}

// finish turns a verb's result into the exit code, with the reason for a refusal on one line.
func finish(stderr io.Writer, verb string, err error) int {
	if err != nil {
		reason := strings.ReplaceAll(err.Error(), "\n", " ")
		fmt.Fprintf(stderr, "selector: %s refused: %s\n", verb, reason)
		return exitRefused
	}
	return exitDone
}

func runCommand(program string, arguments ...string) error {
	output, err := exec.Command(program, arguments...).CombinedOutput()
	if err != nil {
		said := strings.TrimSpace(string(output))
		return fmt.Errorf("%s %s: %w: %s", program, strings.Join(arguments, " "), err, said)
	}
	return nil
}
