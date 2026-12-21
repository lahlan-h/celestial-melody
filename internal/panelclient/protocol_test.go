package panelclient

import (
	"strings"
	"testing"
)

var testHello = Hello{RefreshHz: 120, RefreshesPerFrame: 4, Width: 64, Height: 64}

func TestHelloIsReadFromItsTenBytes(t *testing.T) {
	// 300 Hz is 0x012c, low byte first
	message := []byte{0x01, 'C', 'M', 'P', '1', 0x2c, 0x01, 10, 64, 64}

	hello, err := decodeHello(message)

	if err != nil {
		t.Fatal(err)
	}
	if want := (Hello{RefreshHz: 300, RefreshesPerFrame: 10, Width: 64, Height: 64}); hello != want {
		t.Fatalf("hello = %+v, want %+v", hello, want)
	}
}

func TestAWrongHelloIsRefused(t *testing.T) {
	cases := []struct {
		name       string
		message    []byte
		wantReason string
	}{
		{"wrong magic", []byte{0x01, 'C', 'M', 'P', '2', 120, 0, 4, 64, 64}, `"CMP2"`},
		{"too short", []byte{0x01, 'C', 'M', 'P', '1', 120, 0, 4, 64}, "9 bytes"},
		{"too long", []byte{0x01, 'C', 'M', 'P', '1', 120, 0, 4, 64, 64, 0}, "11 bytes"},
		{"empty", []byte{}, "empty"},
		{"another message type", []byte{0x02, 'C', 'M', 'P', '1', 120, 0, 4, 64, 64}, "type 0x02"},
		{"a panel of another width", []byte{0x01, 'C', 'M', 'P', '1', 120, 0, 4, 32, 64}, "32x64"},
		{"a panel of another height", []byte{0x01, 'C', 'M', 'P', '1', 120, 0, 4, 64, 32}, "64x32"},
		{"no refresh rate", []byte{0x01, 'C', 'M', 'P', '1', 0, 0, 4, 64, 64}, "0 Hz"},
		{"no refreshes a frame", []byte{0x01, 'C', 'M', 'P', '1', 120, 0, 0, 64, 64}, "0 refreshes"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			hello, err := decodeHello(test.message)

			if err == nil {
				t.Fatalf("accepted as %+v", hello)
			}
			if !strings.Contains(err.Error(), test.wantReason) {
				t.Fatalf("the error %q does not mention %q", err, test.wantReason)
			}
		})
	}
}

func TestHelloSurvivesEncodingAndDecoding(t *testing.T) {
	decoded, err := decodeHello(encodeHello(testHello))

	if err != nil {
		t.Fatal(err)
	}
	if decoded != testHello {
		t.Fatalf("decoded %+v, want %+v", decoded, testHello)
	}
}

func TestStatsAreReadFromTheirThirtyTwoBytes(t *testing.T) {
	message := []byte{
		0x03,
		30, 0, 0, 0, // ticks
		29, 0, 0, 0, // frames shown
		2, 0, 0, 0, // late ticks
		0xdc, 0x05, 0, 0, // worst overrun: 1500 µs
		0x10, 0x27, 0, 0, // overrun sum: 10000 µs
		1, 0, // longest repeat run
		7, 0, 0, 0, // major faults
		0x58, 0xc0, 0, 0, // temperature: 49240 millidegrees
		1, // off by request
	}
	if len(message) != statsSize {
		t.Fatalf("the test's message is %d bytes, want %d", len(message), statsSize)
	}

	want := Stats{
		Ticks: 30, FramesShown: 29, LateTicks: 2,
		WorstOverrunMicroseconds: 1500, OverrunSumMicroseconds: 10000,
		LongestRepeatRun: 1, MajorFaults: 7, TemperatureMillidegrees: 49240,
		State: StateOffByRequest,
	}
	if got := decodeStats(message); got != want {
		t.Fatalf("stats = %+v, want %+v", got, want)
	}
}

func TestStatsSurviveEncodingAndDecoding(t *testing.T) {
	cases := []struct {
		name  string
		stats Stats
	}{
		{"nothing to report", Stats{}},
		{"an unreadable temperature", Stats{Ticks: 30, FramesShown: 30, TemperatureMillidegrees: -1}},
		{"the largest values", Stats{
			Ticks: 1<<32 - 1, FramesShown: 1<<32 - 1, LateTicks: 1<<32 - 1,
			WorstOverrunMicroseconds: 1<<32 - 1, OverrunSumMicroseconds: 1<<32 - 1,
			LongestRepeatRun: 1<<16 - 1, MajorFaults: 1<<32 - 1, TemperatureMillidegrees: 1<<31 - 1,
			State: StateOffOverTemperature,
		}},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			if got := decodeStats(encodeStats(test.stats)); got != test.stats {
				t.Fatalf("decoded %+v, want %+v", got, test.stats)
			}
		})
	}
}
