package weather

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
)

const (
	// CacheFileName is the cache inside the data directory.
	CacheFileName = "weather.json"

	cacheVersion      = 1
	maximumCacheBytes = 2 * maximumAnswerBytes
)

// cacheFile keeps the service's own answer, so that a stored forecast is read by the same code, with
// the same checks, as a fresh one.
type cacheFile struct {
	Version   int             `json:"version"`
	Place     Place           `json:"place"`
	FetchedAt time.Time       `json:"fetched_at"`
	Forecast  json.RawMessage `json:"forecast"`
}

func writeCache(path string, place Place, fetchedAt time.Time, answer json.RawMessage) error {
	content, err := json.Marshal(cacheFile{cacheVersion, place, fetchedAt, answer})
	if err != nil {
		return err
	}
	return atomicfile.Write(path, append(content, '\n'), 0o644)
}

// readCache returns the stored forecast and its place, or nil when there is none that this version can
// read. A damaged file is moved aside; one from a newer version is left for the next refresh to replace,
// since nothing in it is worth more than a new forecast.
func readCache(path string) (*forecast, Place, error) {
	content, err := readLimited(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, Place{}, nil
	}
	if err != nil {
		return nil, Place{}, fmt.Errorf("read the stored weather: %w", err)
	}

	var file cacheFile
	err = json.Unmarshal(content, &file)
	if err == nil && file.Version > cacheVersion {
		return nil, Place{}, fmt.Errorf("the stored weather is from a newer version (%d)", file.Version)
	}
	var stored *forecast
	if err == nil {
		stored, err = decodeForecast(file.Forecast)
	}
	if err == nil && file.FetchedAt.IsZero() {
		err = errors.New("it does not say when it was fetched")
	}
	if err != nil {
		// One copy is kept as evidence, not one for every time it happens
		return nil, Place{}, errors.Join(fmt.Errorf("the stored weather is damaged: %w", err),
			os.Rename(path, path+".corrupt"))
	}
	stored.fetchedAt = file.FetchedAt
	return stored, file.Place, nil
}

// readLimited returns at most the first maximumCacheBytes of a file; a longer one is cut off, and so
// found to be damaged.
func readLimited(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	return io.ReadAll(io.LimitReader(file, maximumCacheBytes))
}
