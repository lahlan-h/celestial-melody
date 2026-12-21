package updater

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"errors"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/lahlan-h/celestial-melody/internal/bundle"
)

const (
	// The directory of the image that holds the release.
	layerDirectory = "release/"
	// The most the files of a release may unpack to.
	maxUnpackedBytes = 128 << 20
	// Room for the tar headers and the padding around five files.
	tarOverheadBytes = 1 << 20
)

// releaseFiles are the only files a layer may hold, with the permissions each is given on disk.
// Nothing in the archive decides a name, a place or a mode.
var releaseFiles = map[string]os.FileMode{
	"app": 0o755, "panel": 0o755, "updater": 0o755, bundle.VersionName: 0o644, bundle.ManifestName: 0o644,
}

// createFile makes one new, empty file of the release being unpacked.
type createFile func(name string, permissions os.FileMode) (io.WriteCloser, error)

// unpack reads a release layer (one gzip member holding one tar archive) to its very last byte and
// writes its files through create. It refuses everything that is not exactly a release: the archive
// comes from the network and this runs as root.
func unpack(layer io.Reader, limit int64, create createFile) error {
	// gzip reads no further than its own end only from a reader that can hand out single bytes;
	// the check for bytes after that end depends on it
	compressed := bufio.NewReader(layer)
	inflating, err := gzip.NewReader(compressed)
	if err != nil {
		return fmt.Errorf("the layer is not a gzip archive: %w", err)
	}
	inflating.Multistream(false)
	inflated := &budgetReader{source: inflating, remaining: limit + tarOverheadBytes}

	archive := tar.NewReader(inflated)
	seen := map[string]bool{}
	var total int64
	for {
		header, err := archive.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("the layer is not a valid tar archive: %w", err)
		}

		isOwnDirectory := header.Typeflag == tar.TypeDir && header.Name == layerDirectory
		name, inside := strings.CutPrefix(header.Name, layerDirectory)
		permissions, isReleaseFile := releaseFiles[name]
		switch {
		case isOwnDirectory && !seen[layerDirectory]:
			seen[layerDirectory] = true
			continue
		case header.Typeflag != tar.TypeReg || !inside || !isReleaseFile:
			return fmt.Errorf("the layer holds %s named %.80q, which is not part of a release",
				entryKind(header.Typeflag), header.Name)
		case seen[name]:
			return fmt.Errorf("the layer holds %s twice", name)
		}
		seen[name] = true

		// Subtracted, because adding a size near the largest number there is would wrap around
		if header.Size < 0 || header.Size > limit-total {
			return fmt.Errorf("the layer unpacks to more than %d MB", limit>>20)
		}
		total += header.Size
		if err := writeFile(create, name, permissions, archive, header.Size); err != nil {
			return err
		}
	}

	var missing []string
	for name := range releaseFiles {
		if !seen[name] {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("the layer has no %s", strings.Join(missing, ", "))
	}

	// A tar archive may be padded with zeros after its end, and with nothing else
	if err := onlyZeros(inflated); err != nil {
		return err
	}
	// Reaching the end of the compressed stream is also what makes the download check its digest
	switch _, err := compressed.ReadByte(); {
	case err == nil:
		return errors.New("the layer has more data after the end of its gzip archive")
	case err != io.EOF:
		return err
	}
	return nil
}

func writeFile(create createFile, name string, permissions os.FileMode, content io.Reader, size int64) error {
	file, err := create(name, permissions)
	if err != nil {
		return fmt.Errorf("create %s: %w", name, err)
	}
	written, err := io.Copy(file, content)
	if err != nil {
		file.Close()
		return fmt.Errorf("unpack %s: %w", name, err)
	}
	if written != size {
		file.Close()
		return fmt.Errorf("unpack %s: %d bytes where the archive says %d", name, written, size)
	}
	if err := file.Close(); err != nil {
		return fmt.Errorf("unpack %s: %w", name, err)
	}
	return nil
}

func onlyZeros(rest io.Reader) error {
	buffer := make([]byte, 32<<10)
	for {
		count, err := rest.Read(buffer)
		for _, value := range buffer[:count] {
			if value != 0 {
				return errors.New("the layer has more data after the end of its tar archive")
			}
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return fmt.Errorf("the layer is not a valid gzip archive: %w", err)
		}
	}
}

func entryKind(typeflag byte) string {
	switch typeflag {
	case tar.TypeReg:
		return "a file"
	case tar.TypeDir:
		return "a directory"
	case tar.TypeSymlink:
		return "a symbolic link"
	case tar.TypeLink:
		return "a hard link"
	case tar.TypeChar, tar.TypeBlock, tar.TypeFifo:
		return "a device or pipe"
	}
	return fmt.Sprintf("an entry of type %q", typeflag)
}

var errTooMuchData = errors.New("the layer unpacks to more data than a release can hold")

// budgetReader stops a stream that inflates to more than a release could ever be, so that a small
// download cannot be used to fill the memory or the card.
type budgetReader struct {
	source    io.Reader
	remaining int64
}

func (reader *budgetReader) Read(buffer []byte) (int, error) {
	if reader.remaining <= 0 {
		// A stream that ends exactly at the limit is within it
		var probe [1]byte
		if count, err := reader.source.Read(probe[:]); count == 0 && err != nil {
			return 0, err
		}
		return 0, errTooMuchData
	}
	if int64(len(buffer)) > reader.remaining {
		buffer = buffer[:reader.remaining]
	}
	count, err := reader.source.Read(buffer)
	reader.remaining -= int64(count)
	return count, err
}
