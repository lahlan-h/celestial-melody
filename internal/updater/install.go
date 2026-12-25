package updater

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
	"github.com/lahlan-h/celestial-melody/internal/registry"
)

const (
	// An install needs room for the download and for the release it becomes.
	minFreeBytes = 150 << 20

	// The app keeps the panel off from 78 degrees. A release that starts that hot stays dark, and would be
	// rolled back for it, so an update waits for the device to cool.
	maxInstallCelsius = 75

	versionLimit = 5 * time.Second
	// The self-check downloads the release once more within a limit of its own, the same as this
	// install's. A shorter one here would refuse every update on a slow connection.
	selfCheckLimit = 5*time.Minute + 30*time.Second
	// What a staged program may find its tools with; nothing else of this process's environment
	// reaches it.
	stagedPath = "PATH=/usr/sbin:/usr/bin:/sbin:/bin"
)

// install runs one install from the first check to the switch, and records how it ended.
func (u *Updater) install(ctx context.Context) {
	attempt := Attempt{StartedAt: u.timestamp(), Phase: PhasePreparing}
	u.mutex.Lock()
	if u.found != nil {
		// What the owner was shown is the only release this may install
		attempt.TargetID, attempt.TargetVersion = u.found.ID, u.found.Version
	}
	u.mutex.Unlock()

	err := u.runInstall(ctx, &attempt)
	if err == nil || ctx.Err() != nil {
		// Switched, or stopped half-way: the next start reads the record and the selector's state
		return
	}

	attempt.Result, attempt.Reason = resultRefused, reasonOf(err)
	u.config.Log.Printf("install refused during %s: %v", attempt.Phase, err)
	u.mutex.Lock()
	dataUsable := u.selector.DataUsable
	u.lastResult = u.resultOfAttempt(attempt)
	u.mutex.Unlock()
	if !dataUsable {
		return
	}
	if err := u.files.RemoveAll(u.stagingDirectory()); err != nil {
		u.config.Log.Printf("remove the staging directory: %v", err)
	}
	if err := u.writeAttempt(attempt); err != nil {
		u.config.Log.Printf("record the refused attempt: %v", err)
	}
}

// runInstall returns nil once the selector has been told to switch, and otherwise the reason the
// install is refused. Until the switch it touches nothing but the staging directory.
func (u *Updater) runInstall(ctx context.Context, attempt *Attempt) error {
	status, err := u.refreshSelector(ctx)
	if err != nil {
		return fmt.Errorf("the selector did not answer: %w", err)
	}
	switch {
	case status.Pending != "":
		return errors.New("a new version is still being confirmed")
	case !status.DataUsable:
		return errors.New("the device's storage is unusable")
	}
	free, err := u.config.FreeSpace(u.config.Data)
	if err != nil {
		return fmt.Errorf("could not measure the free storage: %w", err)
	}
	if free < minFreeBytes {
		return fmt.Errorf("only %d MB of storage is free; an update needs %d MB", free>>20, minFreeBytes>>20)
	}
	if err := u.writeAttempt(*attempt); err != nil {
		return fmt.Errorf("could not record the attempt: %w", err)
	}

	release, err := u.resolve(ctx)
	if err != nil {
		return err
	}
	if attempt.TargetID != "" && attempt.TargetID != release.ID {
		// The channel moved since the check, which is also how a faulty release is withdrawn
		u.mutex.Lock()
		u.found = &release
		u.mutex.Unlock()
		return errors.New("the version on offer has changed since you last looked; look again before you install")
	}
	attempt.TargetID, attempt.TargetVersion = release.ID, release.Version
	if release.ID == u.runningID {
		return errors.New("already up to date")
	}

	if err := u.cleanUp(status); err != nil {
		return fmt.Errorf("could not clear what earlier installs left: %w", err)
	}
	final := filepath.Join(u.releasesDirectory(), release.ID)
	if _, err := os.Lstat(final); err == nil {
		// Everything unnamed was just deleted, so this is an installed release the device is not
		// running: the previous one, or one that kept failing. Asking for it again is a new try.
		problem := verifyRelease(final, release.Version)
		if problem == nil {
			if err := u.enter(ctx, attempt, PhaseTesting); err != nil {
				return err
			}
			if err := u.testStaged(ctx, final, release.Version); err != nil {
				return err
			}
			if err := u.enter(ctx, attempt, PhaseSwitching); err != nil {
				return err
			}
			return u.switchTo(ctx, release.ID)
		}
		u.config.Log.Printf("downloading release %s again, the copy on the device is damaged: %v", release.ID, problem)
		if err := u.files.RemoveAll(final); err != nil {
			return fmt.Errorf("could not remove the damaged copy on the device: %w", err)
		}
	}

	staging := u.stagingDirectory()
	if err := u.enter(ctx, attempt, PhaseDownloading); err != nil {
		return err
	}
	if err := u.files.MakeDirectory(staging); err != nil {
		return fmt.Errorf("could not create the staging directory: %w", err)
	}
	network, cancel := context.WithTimeout(ctx, u.config.Overall)
	defer cancel()
	create := func(name string, permissions os.FileMode) (io.WriteCloser, error) {
		return u.files.CreateNew(filepath.Join(staging, name), permissions)
	}
	if err := download(network, u.client, release.Layer, create); err != nil {
		return err
	}

	if err := u.enter(ctx, attempt, PhaseVerifying); err != nil {
		return err
	}
	if err := verifyRelease(staging, release.Version); err != nil {
		return err
	}
	digest := []byte("sha256:" + release.ID + "\n")
	if err := u.files.WriteAtomic(filepath.Join(staging, bundle.DigestName), digest); err != nil {
		return fmt.Errorf("could not record the digest: %w", err)
	}

	if err := u.enter(ctx, attempt, PhaseTesting); err != nil {
		return err
	}
	if err := u.testStaged(ctx, staging, release.Version); err != nil {
		return err
	}

	if err := u.enter(ctx, attempt, PhaseSwitching); err != nil {
		return err
	}
	// Every byte of the release is on the card before a name the selector trusts points at it
	if err := u.files.SyncFilesystem(u.releasesDirectory()); err != nil {
		return fmt.Errorf("could not flush the new release to storage: %w", err)
	}
	if err := u.files.Rename(staging, final); err != nil {
		return fmt.Errorf("could not move the new release into place: %w", err)
	}
	if err := u.files.SyncDirectory(u.releasesDirectory()); err != nil {
		return fmt.Errorf("could not flush the new release to storage: %w", err)
	}

	return u.switchTo(ctx, release.ID)
}

// switchTo tells the selector to run a release that is in place, which ends this process.
func (u *Updater) switchTo(ctx context.Context, id string) error {
	if err := u.config.Selector.Switch(ctx, id); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		// If the selector took the switch after all, the release stays; otherwise nothing names it
		if status, statusErr := u.refreshSelector(ctx); statusErr == nil {
			if cleanErr := u.cleanUp(status); cleanErr != nil {
				u.config.Log.Printf("remove the release that was not switched to: %v", cleanErr)
			}
		}
		return fmt.Errorf("the selector did not switch: %w", err)
	}
	u.awaitRestart(ctx)
	return nil
}

// enter moves the install to its next phase and records it, so that an install cut off by a power
// cut can say where it was.
func (u *Updater) enter(ctx context.Context, attempt *Attempt, phase Phase) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	attempt.Phase = phase
	u.setPhase(phase)
	if err := u.writeAttempt(*attempt); err != nil {
		return fmt.Errorf("could not record the attempt: %w", err)
	}
	return nil
}

// download streams a layer from the registry through its digest check straight into files.
func download(ctx context.Context, client *registry.Client, layer registry.Layer, create createFile) error {
	body, err := client.OpenLayer(ctx, layer)
	if err != nil {
		return err
	}
	defer body.Close()

	err = unpack(body, maxUnpackedBytes, create)
	if err != nil && registry.KindOf(err) == 0 {
		// The archive is wrong. If the bytes are not even the ones the manifest names, that is the
		// cause and the better reason; reading on to the end is what finds out.
		if _, downloadErr := io.Copy(io.Discard, body); registry.KindOf(downloadErr) != 0 {
			return downloadErr
		}
	}
	return err
}

// verifyRelease checks that a directory is a complete release of the expected version.
func verifyRelease(directory, version string) error {
	staged, err := bundle.ReadVersion(directory)
	if err != nil {
		return fmt.Errorf("the download has no usable VERSION: %w", err)
	}
	if staged != version {
		return fmt.Errorf("the image is labelled version %s but holds version %.40q", version, staged)
	}
	if err := bundle.VerifyHashes(directory); err != nil {
		return fmt.Errorf("the download is not a complete release: %w", err)
	}
	return nil
}

// testStaged runs the programs of a staged release before anything is switched: each must start on
// this device and be the version the release claims, and the new updater must reach the registry,
// because a release that cannot update is the one mistake a later release could not repair.
func (u *Updater) testStaged(ctx context.Context, staging, version string) error {
	for _, program := range bundle.Programs {
		output, err := u.config.RunProgram(ctx, Command{
			Program:     filepath.Join(staging, program),
			Arguments:   []string{"--version"},
			Environment: []string{stagedPath},
			Limit:       versionLimit,
		})
		if err != nil {
			return fmt.Errorf("the new %s did not answer --version (%v): %s", program, err, summary(output.Stderr))
		}
		if printed := strings.TrimSpace(output.Stdout); printed != version {
			return fmt.Errorf("the new %s says it is version %.40q; the release is version %s", program,
				printed, version)
		}
	}

	output, err := u.config.RunProgram(ctx, Command{
		Program:     filepath.Join(staging, "updater"),
		Arguments:   []string{"self-check"},
		Environment: append([]string{stagedPath}, u.config.StagedEnvironment...),
		Limit:       selfCheckLimit,
	})
	if err != nil {
		return fmt.Errorf("the new updater failed its self-check (%v): %s", err, summary(output.Stderr))
	}

	// Last, because the tests above warm the device. One that cannot be read is no reason to refuse.
	if celsius, readable := u.config.Temperature(); readable && celsius >= maxInstallCelsius {
		return fmt.Errorf("the device is too hot (%.0f °C); try again when it has cooled", celsius)
	}
	return nil
}
