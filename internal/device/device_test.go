package device

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// fixture returns a reader over one of the trees under testdata.
func fixture(name string) *System {
	root := filepath.Join("testdata", name)
	return NewSystem(filepath.Join(root, "proc"), filepath.Join(root, "sys"), root)
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// unavailable lists the metrics of a snapshot that hold no value, by their JSON names.
func unavailable(t *testing.T, snapshot Snapshot) map[string]string {
	t.Helper()

	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	var metrics map[string]map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &metrics); err != nil {
		t.Fatal(err)
	}

	reasons := map[string]string{}
	for name, metric := range metrics {
		if _, hasValue := metric["value"]; hasValue {
			continue
		}
		var reason string
		if err := json.Unmarshal(metric["unavailable"], &reason); err != nil {
			t.Fatalf("metric %s has neither a value nor a reason: %s", name, encoded)
		}
		reasons[name] = reason
	}
	return reasons
}

var _ Source = (*System)(nil)

var everyMetric = []string{
	"temperature_celsius", "uptime_seconds", "memory", "load", "disk", "throttle", "under_voltage", "wifi",
}

func TestAHealthyPiReportsEveryMetricItsKernelExposes(t *testing.T) {
	snapshot := fixture("healthy").Snapshot()

	want := Snapshot{
		TemperatureCelsius: Of(48.312),
		UptimeSeconds:      Of(4127.36),
		Memory:             Of(Memory{TotalBytes: 425484 * 1024, AvailableBytes: 268116 * 1024}),
		Load:               Of(Load{One: 0.52, Five: 0.61, Fifteen: 0.58}),
		Throttle:           Missing[Throttle]("unknown: this kernel does not expose get_throttled"),
		UnderVoltage:       Of(false),
		WiFi:               Of(WiFi{Interface: "wlan0", SignalDBm: -56}),
	}
	// The disk is the real one under the fixture, so only its plausibility can be checked
	disk := snapshot.Disk
	snapshot.Disk = Reading[Disk]{}

	if !reflect.DeepEqual(snapshot, want) {
		t.Fatalf("snapshot =\n%+v\nwant\n%+v", snapshot, want)
	}
	if !disk.Available || disk.Value.TotalBytes == 0 || disk.Value.FreeBytes > disk.Value.TotalBytes {
		t.Fatalf("disk = %+v, want a real filesystem with free space no larger than its size", disk)
	}
}

func TestTemperatureAloneMatchesTheSnapshot(t *testing.T) {
	system := fixture("healthy")

	if got := system.Temperature(); got != Of(48.312) {
		t.Fatalf("Temperature() = %+v, want 48.312", got)
	}
}

func TestMissingSourcesMakeEachMetricUnavailableWithItsOwnReason(t *testing.T) {
	root := t.TempDir()
	system := NewSystem(filepath.Join(root, "proc"), filepath.Join(root, "sys"), filepath.Join(root, "data"))

	snapshot := system.Snapshot()
	reasons := unavailable(t, snapshot)

	for _, metric := range everyMetric {
		if reasons[metric] == "" {
			t.Errorf("%s is not marked unavailable with a reason: %+v", metric, snapshot)
		}
	}
	if snapshot != (Snapshot{
		TemperatureCelsius: Missing[float64](snapshot.TemperatureCelsius.Reason),
		UptimeSeconds:      Missing[float64](snapshot.UptimeSeconds.Reason),
		Memory:             Missing[Memory](snapshot.Memory.Reason),
		Load:               Missing[Load](snapshot.Load.Reason),
		Disk:               Missing[Disk](snapshot.Disk.Reason),
		Throttle:           Missing[Throttle](snapshot.Throttle.Reason),
		UnderVoltage:       Missing[bool](snapshot.UnderVoltage.Reason),
		WiFi:               Missing[WiFi](snapshot.WiFi.Reason),
	}) {
		t.Fatalf("an unavailable metric carries a value: %+v", snapshot)
	}
	if !strings.HasPrefix(snapshot.Throttle.Reason, "unknown") {
		t.Errorf("throttle reason = %q, want it to say the flags are unknown", snapshot.Throttle.Reason)
	}
}

func TestMalformedSourcesMakeEachMetricUnavailableAndNeverAValue(t *testing.T) {
	system := fixture("malformed")
	// The throttle file sits in a directory with a colon in its name, which a Go module may not hold
	sysRoot := t.TempDir()
	if err := os.CopyFS(sysRoot, os.DirFS(filepath.Join("testdata", "malformed", "sys"))); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(sysRoot, throttleFile), "throttled=0x50005\n")
	system.sysRoot = sysRoot
	system.diskPath = filepath.Join("testdata", "malformed", "proc", "uptime", "not-a-directory")

	snapshot := system.Snapshot()
	reasons := unavailable(t, snapshot)

	for _, metric := range everyMetric {
		if reasons[metric] == "" {
			t.Errorf("%s was reported from malformed content: %+v", metric, snapshot)
		}
	}
}

func TestOneBrokenSourceLeavesTheOtherMetricsAlone(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join("testdata", "healthy"))); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(root, "proc", "meminfo"), "MemTotal: lots\n")

	snapshot := NewSystem(filepath.Join(root, "proc"), filepath.Join(root, "sys"), root).Snapshot()
	reasons := unavailable(t, snapshot)

	if len(reasons) != 2 || reasons["memory"] == "" || reasons["throttle"] == "" {
		t.Fatalf("unavailable metrics = %v, want only memory (broken) and throttle (absent on this kernel)",
			reasons)
	}
}

func TestThrottleFlagsAreDecodedOnAKernelThatStillExposesThem(t *testing.T) {
	cases := []struct {
		name    string
		content string
		want    Throttle
	}{
		{"nothing has happened", "0\n", Throttle{}},
		{"under-voltage and throttling, now and earlier", "50005\n", Throttle{
			UnderVoltageNow: true, ThrottledNow: true, UnderVoltageOccurred: true, ThrottledOccurred: true,
		}},
		{"only past events", "f0000\n", Throttle{
			UnderVoltageOccurred: true, FrequencyCappedOccurred: true, ThrottledOccurred: true,
			SoftTemperatureLimitOccurred: true,
		}},
		{"every current flag", "f\n", Throttle{
			UnderVoltageNow: true, FrequencyCappedNow: true, ThrottledNow: true, SoftTemperatureLimitNow: true,
		}},
		{"the soft temperature limit alone", "80008\n", Throttle{
			SoftTemperatureLimitNow: true, SoftTemperatureLimitOccurred: true,
		}},
		{"frequency capping alone", "20002\n", Throttle{
			FrequencyCappedNow: true, FrequencyCappedOccurred: true,
		}},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			root := t.TempDir()
			writeFile(t, filepath.Join(root, "sys", throttleFile), test.content)

			got := NewSystem(filepath.Join(root, "proc"), filepath.Join(root, "sys"), root).Snapshot().Throttle
			if got != Of(test.want) {
				t.Fatalf("throttle = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestUnderVoltageIsReadFromTheVoltageSensorWhateverItsNumber(t *testing.T) {
	root := t.TempDir()
	hwmon := filepath.Join(root, "sys", "class", "hwmon")
	writeFile(t, filepath.Join(hwmon, "hwmon0", "name"), "cpu_thermal\n")
	writeFile(t, filepath.Join(hwmon, "hwmon0", "in0_lcrit_alarm"), "0\n")
	writeFile(t, filepath.Join(hwmon, "hwmon3", "name"), "rpi_volt\n")
	writeFile(t, filepath.Join(hwmon, "hwmon3", "in0_lcrit_alarm"), "1\n")

	got := NewSystem(filepath.Join(root, "proc"), filepath.Join(root, "sys"), root).Snapshot().UnderVoltage
	if got != Of(true) {
		t.Fatalf("under-voltage = %+v, want the alarm of the rpi_volt sensor", got)
	}
}

func TestParsersRefuseContentTheyDoNotUnderstand(t *testing.T) {
	refuses := func(t *testing.T, err error, content string) {
		t.Helper()
		if err == nil {
			t.Errorf("accepted %q", content)
		}
	}

	for _, content := range []string{"", "\n", "warm", "48.3", "0x1f", "99999999999999999999"} {
		_, err := parseTemperature(content)
		refuses(t, err, content)
	}
	for _, content := range []string{"", "soon 12.5", "-4.0 1.0"} {
		_, err := parseUptime(content)
		refuses(t, err, content)
	}
	for _, content := range []string{
		"",
		"MemTotal: 425484 kB\n",
		"MemAvailable: 268116 kB\n",
		"MemTotal: 425484\nMemAvailable: 268116 kB\n",
		"MemTotal: 425484 MB\nMemAvailable: 268116 kB\n",
		"MemTotal: -1 kB\nMemAvailable: 268116 kB\n",
	} {
		_, err := parseMemory(content)
		refuses(t, err, content)
	}
	for _, content := range []string{"", "0.5 0.6", "0.5 0.6 high 1/100 7", "-1 0 0"} {
		_, err := parseLoad(content)
		refuses(t, err, content)
	}
	for _, content := range []string{"", "0x50005", "throttled=0x0", "fffffffff", "-1"} {
		_, err := parseThrottle(content)
		refuses(t, err, content)
	}
	for _, content := range []string{"", "2", "on", "-1"} {
		_, err := parseAlarm(content)
		refuses(t, err, content)
	}
}

const wirelessHeader = "Inter-| sta-|   Quality        |   Discarded packets               | Missed | WE\n" +
	" face | tus | link level noise |  nwid  crypt   frag  retry   misc | beacon | 22\n"

func TestWirelessStatisticsGiveTheSignalOfTheConnectedInterface(t *testing.T) {
	cases := []struct {
		name       string
		interfaces string
		want       WiFi
		wantError  bool
	}{
		{
			name:       "one connected interface",
			interfaces: " wlan0: 0000   54.  -56.  -256        0      0      0      0      0        0\n",
			want:       WiFi{Interface: "wlan0", SignalDBm: -56},
		},
		{
			name:       "values not updated since the last read have no full stop",
			interfaces: " wlan0: 0000   31   -79   -256        0      0      0      0      0        0\n",
			want:       WiFi{Interface: "wlan0", SignalDBm: -79},
		},
		{
			name: "an interface without a network is passed over for one that has a signal",
			interfaces: "   ap0: 0000    0     0     0        0      0      0      0      0        0\n" +
				" wlan0: 0000   40.  -70.  -256        0      0      0      0      0        0\n",
			want: WiFi{Interface: "wlan0", SignalDBm: -70},
		},
		{
			name:       "an interface without a network is not a signal of zero",
			interfaces: " wlan0: 0000    0     0     0        0      0      0      0      0        0\n",
			wantError:  true,
		},
		{name: "no wireless interface at all", interfaces: "", wantError: true},
		{name: "a truncated line", interfaces: " wlan0: 0000   54.\n", wantError: true},
		{name: "a level that is not a number", interfaces: " wlan0: 0000   54.  good  -256\n", wantError: true},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseWireless(wirelessHeader + test.interfaces)
			if (err != nil) != test.wantError {
				t.Fatalf("error = %v, want an error: %v", err, test.wantError)
			}
			if got != test.want {
				t.Fatalf("wifi = %+v, want %+v", got, test.want)
			}
		})
	}

	if _, err := parseWireless("wlan0: -56\n"); err == nil {
		t.Fatal("content without the kernel's header was accepted")
	}
}

func TestAReadingIsWrittenAsAValueOrAReasonNeverBoth(t *testing.T) {
	cases := []struct {
		name    string
		reading any
		want    string
	}{
		{"a number", Of(48.312), `{"value":48.312}`},
		{"a real zero stays a value", Of(0.0), `{"value":0}`},
		{"a structure", Of(WiFi{Interface: "wlan0", SignalDBm: -56}),
			`{"value":{"interface":"wlan0","signal_dbm":-56}}`},
		{"a missing metric", Missing[float64]("no sensor"), `{"unavailable":"no sensor"}`},
		{"a metric nobody filled in", Reading[Memory]{}, `{"unavailable":""}`},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			got, err := json.Marshal(test.reading)
			if err != nil {
				t.Fatal(err)
			}
			if string(got) != test.want {
				t.Fatalf("JSON = %s, want %s", got, test.want)
			}
		})
	}
}

func TestTheFakeReportsWhatWasSet(t *testing.T) {
	var source Source = NewFake()

	if reasons := unavailable(t, source.Snapshot()); len(reasons) != 1 || reasons["throttle"] == "" {
		t.Fatalf("a new fake leaves %v unavailable, want only throttle, as on the real kernel", reasons)
	}

	fake := source.(*Fake)
	hot := fake.Snapshot()
	hot.TemperatureCelsius = Of(82.0)
	hot.WiFi = Missing[WiFi]("no wireless interface is connected to a network")
	fake.Set(hot)

	if got := source.Temperature(); got != Of(82.0) {
		t.Fatalf("Temperature() = %+v, want the 82 that was set", got)
	}
	if got := source.Snapshot(); got != hot {
		t.Fatalf("Snapshot() = %+v, want %+v", got, hot)
	}
}
