// Package panelclient is the app's side of the panel protocol: the panel asks for one frame at each
// frame boundary, and the app answers with exactly one. panel/PROTOCOL.md is the protocol's reference.
package panelclient

import (
	"encoding/binary"
	"fmt"

	"github.com/lahlan-h/celestial-melody/internal/frame"
)

const (
	helloMagic = "CMP1"

	// Message types the panel sends
	typeHello = 0x01
	typeTick  = 0x02
	typeStats = 0x03

	// Message types the app sends
	typeFrame = 0x01
	typeOff   = 0x02

	helloSize = 10
	tickSize  = 5
	statsSize = 32
	frameSize = 2 + frame.Width*frame.Height*3

	// Larger than any message the panel sends, so an over-long one is seen as such, not cut to fit
	receiveBufferSize = 64

	minBrightness = 1
	maxBrightness = 100
)

// Hello is what the panel says about itself when the app connects.
type Hello struct {
	// RefreshHz is how many times a second the panel redraws its LEDs.
	RefreshHz int `json:"refresh_hz"`
	// RefreshesPerFrame is how many of those redraws each frame is shown for.
	RefreshesPerFrame int `json:"refreshes_per_frame"`
	Width             int `json:"width"`
	Height            int `json:"height"`
}

// State says whether the panel is lit.
type State uint8

const (
	// StateRunning means the panel is showing frames.
	StateRunning State = 0
	// StateOffByRequest means the app asked for the panel to be off.
	StateOffByRequest State = 1
	// StateOffOverTemperature means the panel turned itself off because the Pi was too hot.
	StateOffOverTemperature State = 2
)

// Stats is the panel's account of its last period, about a second long. A boundary is the moment one
// frame's time on the panel ends.
type Stats struct {
	// Ticks is the boundaries in the period.
	Ticks int `json:"ticks"`
	// FramesShown is the boundaries at which a new frame from the app was shown.
	FramesShown int `json:"frames_shown"`
	// LateTicks is the boundaries that came more than a millisecond late.
	LateTicks                int `json:"late_ticks"`
	WorstOverrunMicroseconds int `json:"worst_overrun_us"`
	OverrunSumMicroseconds   int `json:"overrun_sum_us"`
	// LongestRepeatRun is the most boundaries in a row without a new frame.
	LongestRepeatRun int `json:"longest_repeat_run"`
	// MajorFaults is how often the panel process has waited on the SD card for its own memory.
	MajorFaults int `json:"major_faults"`
	// TemperatureMillidegrees is the Pi's processor temperature, or -1 if the panel could not read it.
	TemperatureMillidegrees int   `json:"temperature_mc"`
	State                   State `json:"state"`
}

// decodeHello checks the panel's first message. A panel of another size is refused, because every
// frame this app draws is frame.Width by frame.Height.
func decodeHello(message []byte) (Hello, error) {
	if len(message) != helloSize || message[0] != typeHello {
		return Hello{}, fmt.Errorf("the panel's first message is %s, want a HELLO of %d bytes",
			describe(message), helloSize)
	}
	if magic := string(message[1:5]); magic != helloMagic {
		return Hello{}, fmt.Errorf("the panel's HELLO begins %q, want %q", magic, helloMagic)
	}

	hello := Hello{
		RefreshHz:         int(binary.LittleEndian.Uint16(message[5:7])),
		RefreshesPerFrame: int(message[7]),
		Width:             int(message[8]),
		Height:            int(message[9]),
	}
	if hello.Width != frame.Width || hello.Height != frame.Height {
		return Hello{}, fmt.Errorf("the panel is %dx%d, this app draws %dx%d",
			hello.Width, hello.Height, frame.Width, frame.Height)
	}
	if hello.RefreshHz == 0 || hello.RefreshesPerFrame == 0 {
		return Hello{}, fmt.Errorf("the panel's HELLO gives %d Hz and %d refreshes a frame, want both over 0",
			hello.RefreshHz, hello.RefreshesPerFrame)
	}
	return hello, nil
}

func encodeHello(hello Hello) []byte {
	message := make([]byte, 0, helloSize)
	message = append(message, typeHello)
	message = append(message, helloMagic...)
	message = binary.LittleEndian.AppendUint16(message, uint16(hello.RefreshHz))
	return append(message, uint8(hello.RefreshesPerFrame), uint8(hello.Width), uint8(hello.Height))
}

// decodeStats reads a STATS message, whose type and length the caller has checked.
func decodeStats(message []byte) Stats {
	return Stats{
		Ticks:                    int(binary.LittleEndian.Uint32(message[1:5])),
		FramesShown:              int(binary.LittleEndian.Uint32(message[5:9])),
		LateTicks:                int(binary.LittleEndian.Uint32(message[9:13])),
		WorstOverrunMicroseconds: int(binary.LittleEndian.Uint32(message[13:17])),
		OverrunSumMicroseconds:   int(binary.LittleEndian.Uint32(message[17:21])),
		LongestRepeatRun:         int(binary.LittleEndian.Uint16(message[21:23])),
		MajorFaults:              int(binary.LittleEndian.Uint32(message[23:27])),
		TemperatureMillidegrees:  int(int32(binary.LittleEndian.Uint32(message[27:31]))),
		State:                    State(message[31]),
	}
}

func encodeStats(stats Stats) []byte {
	message := make([]byte, 0, statsSize)
	message = append(message, typeStats)
	message = binary.LittleEndian.AppendUint32(message, uint32(stats.Ticks))
	message = binary.LittleEndian.AppendUint32(message, uint32(stats.FramesShown))
	message = binary.LittleEndian.AppendUint32(message, uint32(stats.LateTicks))
	message = binary.LittleEndian.AppendUint32(message, uint32(stats.WorstOverrunMicroseconds))
	message = binary.LittleEndian.AppendUint32(message, uint32(stats.OverrunSumMicroseconds))
	message = binary.LittleEndian.AppendUint16(message, uint16(stats.LongestRepeatRun))
	message = binary.LittleEndian.AppendUint32(message, uint32(stats.MajorFaults))
	message = binary.LittleEndian.AppendUint32(message, uint32(int32(stats.TemperatureMillidegrees)))
	return append(message, uint8(stats.State))
}

func encodeTick(sequence uint32) []byte {
	return binary.LittleEndian.AppendUint32([]byte{typeTick}, sequence)
}

// describe names a message that should not have arrived, for an error.
func describe(message []byte) string {
	if len(message) == 0 {
		return "an empty message"
	}
	return fmt.Sprintf("a message of type 0x%02x and %d bytes", message[0], len(message))
}
