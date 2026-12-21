package updater

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
)

var errPowerCut = errors.New("power cut")

// cuttingFiles lets a number of filesystem steps through and then none: from that step on the
// process is, as far as the disk can tell, gone.
type cuttingFiles struct {
	files
	stepsLeft int
	taken     int
}

func (cutting *cuttingFiles) step() error {
	if cutting.stepsLeft == 0 {
		return errPowerCut
	}
	cutting.stepsLeft--
	cutting.taken++
	return nil
}

func (cutting *cuttingFiles) RemoveAll(path string) error {
	if err := cutting.step(); err != nil {
		return err
	}
	return cutting.files.RemoveAll(path)
}

func (cutting *cuttingFiles) MakeDirectory(path string) error {
	if err := cutting.step(); err != nil {
		return err
	}
	return cutting.files.MakeDirectory(path)
}

func (cutting *cuttingFiles) CreateNew(path string, permissions os.FileMode) (io.WriteCloser, error) {
	if err := cutting.step(); err != nil {
		return nil, err
	}
	file, err := cutting.files.CreateNew(path, permissions)
	if err != nil {
		return nil, err
	}
	return &cuttingWriter{WriteCloser: file, cutting: cutting}, nil
}

func (cutting *cuttingFiles) WriteAtomic(path string, content []byte) error {
	if err := cutting.step(); err != nil {
		return err
	}
	return cutting.files.WriteAtomic(path, content)
}

func (cutting *cuttingFiles) SyncFilesystem(path string) error {
	if err := cutting.step(); err != nil {
		return err
	}
	return cutting.files.SyncFilesystem(path)
}

func (cutting *cuttingFiles) Rename(from, to string) error {
	if err := cutting.step(); err != nil {
		return err
	}
	return cutting.files.Rename(from, to)
}

func (cutting *cuttingFiles) SyncDirectory(path string) error {
	if err := cutting.step(); err != nil {
		return err
	}
	return cutting.files.SyncDirectory(path)
}

// cuttingWriter makes every write a step of its own, so that a cut can leave a file created but
// empty, or half written.
type cuttingWriter struct {
	io.WriteCloser
	cutting *cuttingFiles
}

func (writer *cuttingWriter) Write(content []byte) (int, error) {
	if err := writer.cutting.step(); err != nil {
		return 0, err
	}
	return writer.WriteCloser.Write(content)
}

func snapshot(t *testing.T, directory string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(directory)
	if err != nil {
		t.Fatal(err)
	}
	contents := map[string]string{}
	for _, entry := range entries {
		content, err := os.ReadFile(filepath.Join(directory, entry.Name()))
		if err != nil {
			t.Fatal(err)
		}
		info, _ := entry.Info()
		contents[entry.Name()] = info.Mode().String() + " " + string(content)
	}
	return contents
}

func TestAPowerCutAtAnyStepOfAnInstallLeavesNothingBehindAndTheNextInstallWorks(t *testing.T) {
	// A whole install first, to count its steps
	counting := newDevice(t)
	counting.publish(registrytest.OCIIndex)
	u := counting.start()
	counter := &cuttingFiles{files: u.files, stepsLeft: -1}
	u.files = counter
	counting.install(u)
	if len(counting.selector.called("switch")) != 1 {
		t.Fatalf("the uncut install did not switch: %s", counting.log.String())
	}
	steps := counter.taken
	if steps < 15 {
		t.Fatalf("an install took only %d filesystem steps; the test is not seeing them", steps)
	}

	for cutAfter := 0; cutAfter < steps; cutAfter++ {
		d := newDevice(t)
		published := d.publish(registrytest.OCIIndex)
		before := snapshot(t, d.factory)

		u := d.start()
		u.files = &cuttingFiles{files: u.files, stepsLeft: cutAfter}
		d.install(u)
		if calls := d.selector.called(""); len(calls) != 0 {
			t.Fatalf("cut after step %d: the selector was still asked to %v", cutAfter, calls)
		}

		// The power is back: a fresh process starts
		next := d.start()
		if names := d.releaseNames(); len(names) != 0 {
			t.Errorf("cut after step %d: start-up left %v in the releases directory", cutAfter, names)
		}
		if after := snapshot(t, d.factory); len(after) != len(before) {
			t.Errorf("cut after step %d: the running release changed", cutAfter)
		} else {
			for name, content := range before {
				if after[name] != content {
					t.Errorf("cut after step %d: %s of the running release changed", cutAfter, name)
				}
			}
		}
		if cutAfter > 0 {
			result := next.Status().LastResult
			if result == nil || result.Result != resultInterrupted {
				t.Errorf("cut after step %d: last result = %+v, want interrupted", cutAfter, result)
			}
		}

		d.install(next)
		if calls := d.selector.called("switch " + published.ID); len(calls) != 1 {
			t.Fatalf("cut after step %d: the next install did not switch: %+v\n%s", cutAfter,
				next.Status().LastResult, d.log.String())
		}
		if err := bundle.VerifyHashes(filepath.Join(d.releases(), published.ID)); err != nil {
			t.Errorf("cut after step %d: the release installed afterwards does not verify: %v", cutAfter, err)
		}
	}
}
