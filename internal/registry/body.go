package registry

import (
	"encoding/hex"
	"fmt"
	"hash"
	"io"
)

// verifiedReader passes a blob through while it counts and hashes it. It reports io.EOF only when
// the blob had exactly the promised size and digest, so a caller that reads to the end has the proof.
type verifiedReader struct {
	what     string
	source   io.Reader
	expected string
	size     int64
	hash     hash.Hash

	// progressed is called whenever bytes arrived; failed turns a read error into the one to report.
	progressed func()
	failed     func(error) error

	received int64
	// ended is the first end the reader reached, repeated on every later call.
	ended error
}

func (reader *verifiedReader) Read(buffer []byte) (int, error) {
	if reader.ended != nil {
		return 0, reader.ended
	}

	count, err := reader.source.Read(buffer)
	if count > 0 {
		reader.hash.Write(buffer[:count])
		reader.received += int64(count)
		reader.progressed()
	}

	switch {
	case reader.received > reader.size:
		reader.ended = wrongShape("%s is longer than the %d bytes its manifest gives", reader.what, reader.size)
	case err == io.EOF:
		reader.ended = reader.verdict()
	case err != nil:
		reader.ended = reader.failed(err)
	}
	return count, reader.ended
}

func (reader *verifiedReader) verdict() error {
	if reader.received < reader.size {
		reason := fmt.Sprintf("the download of %s was cut short (%d of %d bytes)", reader.what,
			reader.received, reader.size)
		return &Error{Kind: Interrupted, Reason: reason}
	}
	if "sha256:"+hex.EncodeToString(reader.hash.Sum(nil)) != reader.expected {
		return &Error{Kind: Damaged, Reason: reader.what + " does not match its digest"}
	}
	return io.EOF
}
