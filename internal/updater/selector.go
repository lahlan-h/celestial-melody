package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// A selector verb reads a few small files and queues a restart; a minute means it is stuck.
const selectorLimit = time.Minute

// Outcome is the selector's record of how the last change of release ended.
type Outcome struct {
	At     string `json:"at"`
	From   string `json:"from"`
	To     string `json:"to"`
	Result string `json:"result"`
	Reason string `json:"reason"`
}

// Running is the release the selector chose for this generation.
type Running struct {
	ID        string `json:"id"`
	Directory string `json:"dir"`
	Slot      string `json:"slot"`
}

// SelectorStatus is what `selector status` prints, as far as the updater uses it.
type SelectorStatus struct {
	Current     string   `json:"current"`
	Previous    string   `json:"previous"`
	Pending     string   `json:"pending"`
	LastOutcome *Outcome `json:"last_outcome"`
	Running     *Running `json:"running"`
	DataUsable  bool     `json:"data_usable"`
}

// Selector is the frozen program that owns the release state. The updater reaches it only through
// these verbs.
type Selector interface {
	Status(ctx context.Context) (SelectorStatus, error)
	Switch(ctx context.Context, id string) error
	Commit(ctx context.Context) error
	Rollback(ctx context.Context, reason string) error
	Revert(ctx context.Context) error
}

type commandSelector struct {
	program string
	flags   []string
	run     RunProgram
}

// NewCommandSelector returns the Selector that runs the selector binary at the given absolute path.
func NewCommandSelector(program, dataDirectory, runDirectory string) Selector {
	flags := []string{"--data=" + dataDirectory, "--run=" + runDirectory}
	return commandSelector{program: program, flags: flags, run: Execute}
}

func (selector commandSelector) Status(ctx context.Context) (SelectorStatus, error) {
	output, err := selector.verb(ctx, "status")
	if err != nil {
		return SelectorStatus{}, err
	}
	var status SelectorStatus
	if err := json.Unmarshal([]byte(output.Stdout), &status); err != nil {
		return SelectorStatus{}, fmt.Errorf("selector status did not print the expected JSON: %w", err)
	}
	return status, nil
}

func (selector commandSelector) Switch(ctx context.Context, id string) error {
	_, err := selector.verb(ctx, "switch", id)
	return err
}

func (selector commandSelector) Commit(ctx context.Context) error {
	_, err := selector.verb(ctx, "commit")
	return err
}

func (selector commandSelector) Rollback(ctx context.Context, reason string) error {
	_, err := selector.verb(ctx, "rollback", "--reason="+reason)
	return err
}

func (selector commandSelector) Revert(ctx context.Context) error {
	_, err := selector.verb(ctx, "revert")
	return err
}

func (selector commandSelector) verb(ctx context.Context, arguments ...string) (Output, error) {
	// A verb that restarts the generation gets this updater stopped while it still runs. Stopping
	// the selector half-way in answer to that would be the one way to interrupt its work.
	ctx = context.WithoutCancel(ctx)
	output, err := selector.run(ctx, Command{
		Program:   selector.program,
		Arguments: append(append([]string{}, selector.flags...), arguments...),
		Limit:     selectorLimit,
	})
	if err != nil {
		if output.Stderr == "" {
			return output, fmt.Errorf("selector %s: %w", arguments[0], err)
		}
		return output, errors.New(summary(output.Stderr))
	}
	return output, nil
}
