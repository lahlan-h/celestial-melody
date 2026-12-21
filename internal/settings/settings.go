// Package settings keeps what the user chose, in settings.json in the app's data directory.
//
// The device cannot be opened up or logged into, so nothing stored there may ever stop the app from
// starting: whatever the file holds, Load answers with usable settings.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
)

const (
	// FileName is the settings file inside the data directory.
	FileName = "settings.json"

	// DefaultBrightness is the panel brightness, in percent, before the user chooses one.
	DefaultBrightness = 60
	// DefaultScene is the scene shown before the user chooses one.
	DefaultScene = "startup"

	brightnessField = "brightness"
	sceneField      = "scene"

	// A real settings file is a few hundred bytes. The limit keeps a file that damage has made enormous
	// from being read into the little memory the device has.
	maximumFileBytes = 1 << 20
)

// Settings is everything the user can choose.
type Settings struct {
	// Brightness is the panel brightness in percent, 1 to 100.
	Brightness int `json:"brightness"`
	// Scene names what the panel shows. Whether a scene of that name exists is for the caller to judge.
	Scene string `json:"scene"`
}

// Defaults returns the settings of a device nobody has configured.
func Defaults() Settings {
	return Settings{Brightness: DefaultBrightness, Scene: DefaultScene}
}

func (settings Settings) validate() error {
	if settings.Brightness < 1 || settings.Brightness > 100 {
		return fmt.Errorf("brightness %d is outside 1..100", settings.Brightness)
	}
	if settings.Scene == "" {
		return errors.New("the scene has no name")
	}
	return nil
}

// Store holds the current settings and writes changes to the disk. Any number of goroutines may read
// while one updates.
type Store struct {
	path     string
	readOnly bool
	warnings []string

	// Readers load this pointer and never take the lock, so a slow write to the SD card cannot hold up
	// the render loop. What it points at is never modified.
	current atomic.Pointer[Settings]

	// updating serialises Update and guards newerFields.
	updating sync.Mutex
	// newerFields are the fields of the file this version does not know. A newer version wrote them,
	// and they are written back so that rolling back and updating again loses nothing.
	newerFields map[string]json.RawMessage
}

// Load reads the settings in the directory. It always succeeds: a missing file gives the defaults, a
// file that cannot be read or understood is moved aside and gives the defaults, and a single bad field
// gives that field's default. Warnings says what, if anything, had to be put right.
func Load(directory string) *Store {
	store := &Store{path: filepath.Join(directory, FileName)}

	settings := store.read()
	store.current.Store(&settings)

	if err := probeWritable(directory); err != nil {
		store.readOnly = true
		store.warn("settings cannot be saved: %v", err)
	}
	return store
}

// Current returns the settings as of the last successful update. It never blocks.
func (store *Store) Current() Settings {
	return *store.current.Load()
}

// ReadOnly reports whether the data directory refused a write when the settings were loaded, which
// means changes will not be kept.
func (store *Store) ReadOnly() bool {
	return store.readOnly
}

// Warnings lists what Load had to put right or could not do, for the log.
func (store *Store) Warnings() []string {
	return store.warnings
}

// Update applies a change and saves it. The change becomes current only once it is safely on the disk:
// if it is invalid or cannot be saved, the settings stay as they were and the error says why.
func (store *Store) Update(change func(settings *Settings)) error {
	store.updating.Lock()
	defer store.updating.Unlock()

	previous := store.Current()
	next := previous
	change(&next)

	if err := next.validate(); err != nil {
		return fmt.Errorf("settings refused: %w", err)
	}
	// Saving what is already saved would only wear the SD card
	if next == previous {
		return nil
	}
	if err := store.save(next); err != nil {
		return fmt.Errorf("settings not saved: %w", err)
	}
	store.current.Store(&next)
	return nil
}

func (store *Store) warn(format string, arguments ...any) {
	store.warnings = append(store.warnings, fmt.Sprintf(format, arguments...))
}

func (store *Store) save(settings Settings) error {
	fields := maps.Clone(store.newerFields)
	if fields == nil {
		fields = map[string]json.RawMessage{}
	}

	var err error
	if fields[brightnessField], err = json.Marshal(settings.Brightness); err != nil {
		return err
	}
	if fields[sceneField], err = json.Marshal(settings.Scene); err != nil {
		return err
	}

	content, err := json.MarshalIndent(fields, "", "  ")
	if err != nil {
		return err
	}
	return atomicfile.Write(store.path, append(content, '\n'), 0o644)
}

// read returns the stored settings, or the defaults where the file gives none.
func (store *Store) read() Settings {
	settings := Defaults()

	content, err := readLimited(store.path)
	if errors.Is(err, fs.ErrNotExist) {
		return settings
	}
	var fields map[string]json.RawMessage
	if err == nil {
		err = json.Unmarshal(content, &fields)
	}
	if err == nil && fields == nil {
		err = errors.New("it does not hold a JSON object")
	}
	if err != nil {
		store.warn("%s is unusable, so the default settings are in use: %v", store.path, err)
		store.moveAside()
		return settings
	}

	if raw, present := fields[brightnessField]; present {
		var brightness *int
		if err := json.Unmarshal(raw, &brightness); err != nil || brightness == nil {
			store.warn("stored brightness %s is not a whole number; using %d", raw, DefaultBrightness)
		} else {
			// A number outside the range still says which way the user leant, so it is clamped
			settings.Brightness = min(max(*brightness, 1), 100)
		}
	}
	if raw, present := fields[sceneField]; present {
		var scene string
		if err := json.Unmarshal(raw, &scene); err != nil || scene == "" {
			store.warn("stored scene %s is not a name; using %q", raw, DefaultScene)
		} else {
			settings.Scene = scene
		}
	}

	delete(fields, brightnessField)
	delete(fields, sceneField)
	store.newerFields = fields
	return settings
}

func readLimited(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	content, err := io.ReadAll(io.LimitReader(file, maximumFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(content) > maximumFileBytes {
		return nil, fmt.Errorf("it is larger than %d bytes", maximumFileBytes)
	}
	return content, nil
}

// moveAside renames an unusable settings file to settings.json.corrupt-<n>, so that the evidence is
// kept and the next save starts clean.
func (store *Store) moveAside() {
	for number := 1; ; number++ {
		aside := fmt.Sprintf("%s.corrupt-%d", store.path, number)

		if _, err := os.Lstat(aside); err == nil {
			continue
		} else if !errors.Is(err, fs.ErrNotExist) {
			store.warn("could not move %s aside: %v", store.path, err)
			return
		}

		if err := os.Rename(store.path, aside); err != nil {
			store.warn("could not move %s aside: %v", store.path, err)
			return
		}
		store.warn("moved %s aside to %s", store.path, aside)
		return
	}
}

// probeWritable proves the directory takes a new file, the first step of every save.
func probeWritable(directory string) error {
	probe, err := os.CreateTemp(directory, ".write-probe-*")
	if err != nil {
		return err
	}
	probe.Close()
	return os.Remove(probe.Name())
}
