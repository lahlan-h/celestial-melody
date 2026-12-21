package release

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
)

// The slots a generation can run from, in the order select tries them.
const (
	SlotPending  = "pending"
	SlotCurrent  = "current"
	SlotPrevious = "previous"
	SlotFactory  = "factory"

	// FactoryID is what select.json holds as the id of the factory release, which has none.
	FactoryID = "factory"
)

// Selection is the content of select.json: what one generation runs.
type Selection struct {
	ID         string `json:"id"`
	Directory  string `json:"dir"`
	Slot       string `json:"slot"`
	DataUsable bool   `json:"data_usable"`
	Note       string `json:"note"`
}

// Facts is everything a decision depends on besides the state.
type Facts struct {
	DataUsable bool
	// DataProblem says why the data filesystem is unusable. Empty when it is usable.
	DataProblem string
	// ForceFactory is whether the marker <run>/force-factory exists.
	ForceFactory bool
	// Complete maps each release the state names whose directory passes bundle.VerifySizes to that
	// directory. It is the only source of release paths, so a path exists only for a verified id.
	Complete map[string]string
	Factory  string
	// FactoryProblem says why the factory directory fails bundle.VerifySizes. Empty when it passes.
	FactoryProblem string
	// Running is what the last select chose, nil when select.json is missing or unreadable.
	Running *Selection
}

// inspector gathers the facts. The tests replace it to state facts that are hard to stage on a disk.
type inspector interface {
	Gather(state State) Facts
	// Intact says why a release cannot be switched to, after checking the content of every file.
	Intact(id string) error
}

// device is the inspector of the real directories.
type device struct {
	data         string
	run          string
	factory      string
	requireMount bool
	files        files
}

func (d device) Gather(state State) Facts {
	facts := Facts{Complete: map[string]string{}, Factory: d.factory}

	if err := d.dataProblem(); err != nil {
		facts.DataProblem = err.Error()
	} else {
		facts.DataUsable = true
	}

	if _, err := os.Lstat(filepath.Join(d.run, forceFactoryName)); err == nil {
		facts.ForceFactory = true
	}

	for _, id := range []string{state.Pending, state.Current, state.Previous} {
		directory, err := d.releaseDirectory(id)
		if err == nil && bundle.VerifySizes(directory) == nil {
			facts.Complete[id] = directory
		}
	}
	if err := bundle.VerifySizes(d.factory); err != nil {
		facts.FactoryProblem = err.Error()
	}

	facts.Running = readRunning(filepath.Join(d.run, selectName))
	return facts
}

func (d device) Intact(id string) error {
	directory, err := d.releaseDirectory(id)
	if err != nil {
		return err
	}
	return bundle.VerifyHashes(directory)
}

// releaseDirectory is the one place a release path is built, and it builds one only from a valid id.
func (d device) releaseDirectory(id string) (string, error) {
	if !ValidID(id) {
		return "", errors.New("the release id is not 64 lowercase hex characters")
	}
	return filepath.Join(d.data, "releases", id), nil
}

// dataProblem says why the data filesystem cannot be used, or nil when it can.
func (d device) dataProblem() error {
	data, err := os.Stat(d.data)
	if err != nil {
		return err
	}
	if !data.IsDir() {
		return fmt.Errorf("%s is not a directory", d.data)
	}

	if d.requireMount {
		// When the mount failed, the path is an empty directory of the root filesystem, and state
		// written there would vanish the day the mount works again.
		parent, err := os.Stat(filepath.Join(d.data, ".."))
		if err != nil {
			return err
		}
		dataDevice, dataKnown := data.Sys().(*syscall.Stat_t)
		parentDevice, parentKnown := parent.Sys().(*syscall.Stat_t)
		if !dataKnown || !parentKnown || dataDevice.Dev == parentDevice.Dev {
			return fmt.Errorf("%s is not a mount point", d.data)
		}
	}

	stateDirectory := filepath.Join(d.data, "state")
	if err := d.files.MakeDirectories(stateDirectory); err != nil {
		return err
	}
	probe := filepath.Join(stateDirectory, ".probe")
	if err := d.files.CreateFlushed(probe); err != nil {
		return err
	}
	// `status` probes without the lock, so another selector may have removed the file first
	if err := d.files.Remove(probe); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// readRunning returns what select.json says, or nil unless it is exactly what select writes.
func readRunning(path string) *Selection {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var selection Selection
	if err := json.Unmarshal(content, &selection); err != nil {
		return nil
	}

	switch selection.Slot {
	case SlotFactory:
		if selection.ID != FactoryID {
			return nil
		}
	case SlotPending, SlotCurrent, SlotPrevious:
		if !ValidID(selection.ID) {
			return nil
		}
	default:
		return nil
	}
	return &selection
}
