package device

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// throttleFile is where Raspberry Pi kernels up to 6.6 publish get_throttled, relative to /sys.
const throttleFile = "devices/platform/soc/soc:firmware/get_throttled"

// System reads the metrics of the computer it runs on. It is Linux only.
type System struct {
	procRoot string
	sysRoot  string
	diskPath string
}

// NewSystem returns a reader over the given /proc and /sys trees (tests pass fixture trees) that reports
// the disk holding diskPath.
func NewSystem(procRoot, sysRoot, diskPath string) *System {
	return &System{procRoot: procRoot, sysRoot: sysRoot, diskPath: diskPath}
}

// Temperature reads the SoC temperature.
func (system *System) Temperature() Reading[float64] {
	return read(filepath.Join(system.sysRoot, "class/thermal/thermal_zone0/temp"), parseTemperature)
}

// Snapshot reads every metric.
func (system *System) Snapshot() Snapshot {
	return Snapshot{
		TemperatureCelsius: system.Temperature(),
		UptimeSeconds:      read(filepath.Join(system.procRoot, "uptime"), parseUptime),
		Memory:             read(filepath.Join(system.procRoot, "meminfo"), parseMemory),
		Load:               read(filepath.Join(system.procRoot, "loadavg"), parseLoad),
		Disk:               system.disk(),
		Throttle:           system.throttle(),
		UnderVoltage:       system.underVoltage(),
		WiFi:               read(filepath.Join(system.procRoot, "net/wireless"), parseWireless),
	}
}

func read[T any](path string, parse func(content string) (T, error)) Reading[T] {
	content, err := os.ReadFile(path)
	if err != nil {
		return Missing[T](err.Error())
	}
	value, err := parse(string(content))
	if err != nil {
		return Missing[T](fmt.Sprintf("%s: %v", path, err))
	}
	return Of(value)
}

func (system *System) disk() Reading[Disk] {
	var filesystem syscall.Statfs_t
	if err := syscall.Statfs(system.diskPath, &filesystem); err != nil {
		return Missing[Disk](fmt.Sprintf("statfs %s: %v", system.diskPath, err))
	}

	// The block counts are in fragments, which is not always the "optimal transfer" size in Bsize
	fragmentBytes := uint64(filesystem.Frsize)
	return Of(Disk{
		TotalBytes: filesystem.Blocks * fragmentBytes,
		// Bavail, not Bfree: the blocks reserved for root are of no use to the app
		FreeBytes: filesystem.Bavail * fragmentBytes,
	})
}

// throttle reads the firmware driver's copy of get_throttled. Raspberry Pi kernels up to 6.6 have the
// file (already marked deprecated there); 6.12 and later do not, and there the only flag left in sysfs
// is the under-voltage alarm read by underVoltage.
func (system *System) throttle() Reading[Throttle] {
	path := filepath.Join(system.sysRoot, throttleFile)

	if _, err := os.Stat(path); errors.Is(err, fs.ErrNotExist) {
		return Missing[Throttle]("unknown: this kernel does not expose get_throttled")
	}
	return read(path, parseThrottle)
}

// underVoltage reads the alarm of the firmware voltage sensor. hwmon numbers its devices in the order
// their drivers load, so the sensor is found by name.
func (system *System) underVoltage() Reading[bool] {
	sensors := filepath.Join(system.sysRoot, "class/hwmon")

	entries, err := os.ReadDir(sensors)
	if err != nil {
		return Missing[bool](err.Error())
	}
	for _, entry := range entries {
		sensor := filepath.Join(sensors, entry.Name())

		name, err := os.ReadFile(filepath.Join(sensor, "name"))
		if err != nil || strings.TrimSpace(string(name)) != "rpi_volt" {
			continue
		}
		return read(filepath.Join(sensor, "in0_lcrit_alarm"), parseAlarm)
	}
	return Missing[bool]("unknown: no rpi_volt sensor in " + sensors)
}

// parseTemperature reads the kernel's millidegrees Celsius.
func parseTemperature(content string) (float64, error) {
	millidegrees, err := strconv.ParseInt(strings.TrimSpace(content), 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%q is not a temperature in millidegrees", strings.TrimSpace(content))
	}
	return float64(millidegrees) / 1000, nil
}

// parseUptime reads /proc/uptime: seconds since boot, then idle seconds.
func parseUptime(content string) (float64, error) {
	fields := strings.Fields(content)
	if len(fields) < 1 {
		return 0, errors.New("empty")
	}
	seconds, err := strconv.ParseFloat(fields[0], 64)
	if err != nil || seconds < 0 {
		return 0, fmt.Errorf("%q is not an uptime in seconds", fields[0])
	}
	return seconds, nil
}

// parseMemory reads the MemTotal and MemAvailable lines of /proc/meminfo.
func parseMemory(content string) (Memory, error) {
	total, err := memoryLine(content, "MemTotal")
	if err != nil {
		return Memory{}, err
	}
	available, err := memoryLine(content, "MemAvailable")
	if err != nil {
		return Memory{}, err
	}
	return Memory{TotalBytes: total, AvailableBytes: available}, nil
}

func memoryLine(content, key string) (uint64, error) {
	for line := range strings.Lines(content) {
		value, found := strings.CutPrefix(line, key+":")
		if !found {
			continue
		}
		fields := strings.Fields(value)
		if len(fields) != 2 || fields[1] != "kB" {
			return 0, fmt.Errorf("%s line %q is not a size in kB", key, strings.TrimSpace(line))
		}
		kibibytes, err := strconv.ParseUint(fields[0], 10, 64)
		if err != nil {
			return 0, fmt.Errorf("%s line %q is not a size in kB", key, strings.TrimSpace(line))
		}
		return kibibytes * 1024, nil
	}
	return 0, fmt.Errorf("no %s line", key)
}

// parseLoad reads the three averages that start /proc/loadavg.
func parseLoad(content string) (Load, error) {
	fields := strings.Fields(content)
	if len(fields) < 3 {
		return Load{}, fmt.Errorf("%q holds fewer than three load averages", strings.TrimSpace(content))
	}

	var averages [3]float64
	for index := range averages {
		average, err := strconv.ParseFloat(fields[index], 64)
		if err != nil || average < 0 {
			return Load{}, fmt.Errorf("%q is not a load average", fields[index])
		}
		averages[index] = average
	}
	return Load{One: averages[0], Five: averages[1], Fifteen: averages[2]}, nil
}

// parseThrottle decodes get_throttled, which the kernel prints as hexadecimal without a prefix.
func parseThrottle(content string) (Throttle, error) {
	flags, err := strconv.ParseUint(strings.TrimSpace(content), 16, 32)
	if err != nil {
		return Throttle{}, fmt.Errorf("%q is not a hexadecimal get_throttled value", strings.TrimSpace(content))
	}

	bit := func(position uint) bool { return flags&(1<<position) != 0 }
	return Throttle{
		UnderVoltageNow:              bit(0),
		FrequencyCappedNow:           bit(1),
		ThrottledNow:                 bit(2),
		SoftTemperatureLimitNow:      bit(3),
		UnderVoltageOccurred:         bit(16),
		FrequencyCappedOccurred:      bit(17),
		ThrottledOccurred:            bit(18),
		SoftTemperatureLimitOccurred: bit(19),
	}, nil
}

// parseAlarm reads a hwmon alarm file: 1 while the alarm is raised.
func parseAlarm(content string) (bool, error) {
	switch strings.TrimSpace(content) {
	case "0":
		return false, nil
	case "1":
		return true, nil
	}
	return false, fmt.Errorf("%q is neither 0 nor 1", strings.TrimSpace(content))
}

// parseWireless reads /proc/net/wireless: two header lines, then one line per wireless interface.
func parseWireless(content string) (WiFi, error) {
	header, interfaces, _ := strings.Cut(content, "\n")
	if !strings.HasPrefix(header, "Inter-|") {
		return WiFi{}, errors.New("does not start with the wireless statistics header")
	}
	_, interfaces, _ = strings.Cut(interfaces, "\n")

	for line := range strings.Lines(interfaces) {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		// name: status link level noise ...; a trailing full stop marks a value updated since last read
		if len(fields) < 4 || !strings.HasSuffix(fields[0], ":") {
			return WiFi{}, fmt.Errorf("interface line %q is not in the expected form", strings.TrimSpace(line))
		}
		level, err := strconv.Atoi(strings.TrimSuffix(fields[3], "."))
		if err != nil {
			return WiFi{}, fmt.Errorf("signal level %q is not a number", fields[3])
		}
		// An interface with no network is listed with zeros, and a real signal in dBm is negative
		if level >= 0 {
			continue
		}
		return WiFi{Interface: strings.TrimSuffix(fields[0], ":"), SignalDBm: level}, nil
	}
	return WiFi{}, errors.New("no wireless interface is connected to a network")
}
