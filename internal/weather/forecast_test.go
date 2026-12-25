package weather

import (
	"strings"
	"testing"
	"time"
)

func decodeFixture(t *testing.T, name string) *forecast {
	t.Helper()
	decoded, err := decodeForecast(fixture(t, name))
	if err != nil {
		t.Fatal(err)
	}
	return decoded
}

func moment(t *testing.T, text string) time.Time {
	t.Helper()
	parsed, err := time.Parse(time.RFC3339, text)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestTheHourAndTheDayAreFoundAcrossMidnight(t *testing.T) {
	f := decodeFixture(t, "melbourne.json")
	for at, want := range map[string]struct{ hour, date string }{
		"2026-12-22T00:00:00+11:00": {"2026-12-22T00:00:00+11:00", "2026-12-22"},
		"2026-12-22T23:59:59+11:00": {"2026-12-22T23:00:00+11:00", "2026-12-22"},
		"2026-12-23T00:00:00+11:00": {"2026-12-23T00:00:00+11:00", "2026-12-23"},
		"2026-12-22T14:30:00Z":      {"2026-12-23T01:00:00+11:00", "2026-12-23"},
	} {
		hours, days := f.hoursFrom(moment(t, at)), f.daysFrom(moment(t, at))
		if len(hours) == 0 || hours[0].start.Format(time.RFC3339) != want.hour {
			t.Errorf("%s: wrong hour, want %s", at, want.hour)
		}
		if len(days) == 0 || days[0].date != want.date {
			t.Errorf("%s: wrong day, want %s", at, want.date)
		}
	}
}

func TestNothingIsFoundOutsideTheForecast(t *testing.T) {
	f := decodeFixture(t, "melbourne.json")
	for _, at := range []string{"2026-12-21T23:59:00+11:00", "2026-12-29T00:00:00+11:00"} {
		if len(f.hoursFrom(moment(t, at))) != 0 || len(f.daysFrom(moment(t, at))) != 0 {
			t.Errorf("%s: found an hour or a day", at)
		}
	}
}

// Melbourne's clocks went from 02:00 to 03:00 on 4 October 2026. The service answered with +11:00 for all
// three days, so its first two days start at 23:00 of the day before by Melbourne's own clock.
func TestTheHourAndTheDayAreFoundAcrossADaylightSavingChange(t *testing.T) {
	f := decodeFixture(t, "melbourne-clock-change.json")

	var dates []string
	for _, d := range f.days {
		dates = append(dates, d.date)
	}
	if got := strings.Join(dates, " "); got != "2026-10-03 2026-10-04 2026-10-05" {
		t.Errorf("days = %s", got)
	}
	for at, want := range map[string]struct {
		hour, date  string
		temperature float64
	}{
		"2026-10-03T00:30:00+10:00": {"2026-10-03T00:00:00+10:00", "2026-10-03", 13.5},
		"2026-10-04T01:59:00+10:00": {"2026-10-04T01:00:00+10:00", "2026-10-04", 11.6},
		"2026-10-04T03:00:00+11:00": {"2026-10-04T03:00:00+11:00", "2026-10-04", 11.2},
		"2026-10-05T00:00:00+11:00": {"2026-10-05T00:00:00+11:00", "2026-10-05", 11.2},
	} {
		hours, days := f.hoursFrom(moment(t, at)), f.daysFrom(moment(t, at))
		if len(hours) == 0 || len(days) == 0 {
			t.Errorf("%s: nothing found", at)
			continue
		}
		if hours[0].start.Format(time.RFC3339) != want.hour || hours[0].temperature != want.temperature ||
			days[0].date != want.date {
			t.Errorf("%s: %s, %v degrees, %s; want %+v", at, hours[0].start.Format(time.RFC3339),
				hours[0].temperature, days[0].date, want)
		}
	}
	if got := f.days[0].sunrise.Format("15:04"); got != "05:53" {
		t.Errorf("the sun rose at %s on the 3rd, want 05:53", got)
	}
	if got := f.days[1].sunrise.Format("15:04"); got != "06:51" {
		t.Errorf("the sun rose at %s on the 4th, want 06:51", got)
	}
}

func TestDayAndNightComeFromSunriseAndSunset(t *testing.T) {
	f := decodeFixture(t, "melbourne.json")
	for at, want := range map[string]bool{
		"2026-12-22T05:55:05+11:00": false,
		"2026-12-22T05:55:06+11:00": true,
		"2026-12-22T20:42:12+11:00": true,
		"2026-12-22T20:42:13+11:00": false,
		"2026-12-23T12:00:00+11:00": true,
	} {
		if f.isDay(moment(t, at)) != want {
			t.Errorf("%s: day = %v, want %v", at, !want, want)
		}
	}
}

func TestThePolarNightIsNightAndThePolarDayIsDay(t *testing.T) {
	for name, want := range map[string]bool{"polar-night.json": false, "polar-day.json": true} {
		f := decodeFixture(t, name)
		for _, h := range f.hours {
			if f.isDay(h.start) != want {
				t.Errorf("%s: day = %v at %v", name, !want, h.start)
			}
		}
		if f.days[0].sunRisesAndSets() {
			t.Errorf("%s has a sunrise and a sunset", name)
		}
	}
}

func TestTheChanceOfRainIsForTheHourThatFollows(t *testing.T) {
	// The fixture's list starts 20, 47, 69: the service's chances for the hour before each time
	f := decodeFixture(t, "melbourne-clock-change.json")
	if f.hours[0].precipitationChance != 47 || f.hours[1].precipitationChance != 69 {
		t.Errorf("chances = %d, %d", f.hours[0].precipitationChance, f.hours[1].precipitationChance)
	}
}

func TestAnHourWithoutNumbersIsLeftOut(t *testing.T) {
	good := string(fixture(t, "melbourne.json"))
	content := strings.Replace(good, `"temperature_2m":[30.4,`, `"temperature_2m":[null,`, 1)
	f, err := decodeForecast([]byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if len(f.hours) != 7*24-1 {
		t.Errorf("read %d hours, want one fewer than a week", len(f.hours))
	}
}

func TestAnUnknownZoneFallsBackOnTheOffset(t *testing.T) {
	good := string(fixture(t, "melbourne.json"))
	content := strings.Replace(good, "Australia/Melbourne", "Australia/Atlantis", 1)
	f, err := decodeForecast([]byte(content))
	if err != nil {
		t.Fatal(err)
	}
	if got := f.hours[0].start.Format(time.RFC3339); got != "2026-12-22T00:00:00+11:00" {
		t.Errorf("the first hour is %s", got)
	}
}
