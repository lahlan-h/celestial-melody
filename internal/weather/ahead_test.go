package weather

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/scene"
	"github.com/lahlan-h/celestial-melody/internal/sky"
)

// inForecast runs a test at 11:08 on 22 December 2026 in Melbourne, with the forecast that arrived then.
func inForecast(t *testing.T, test func(t *testing.T, w *world)) {
	inWorld(t, func(t *testing.T, w *world) {
		w.run()
		w.choose(&melbourne)
		test(t, w)
	})
}

// hour asks for an hour by its time as the dashboard has it.
func (w *world) hour(start string) *scene.Weather {
	w.t.Helper()
	return w.service.HourAhead(moment(w.t, start))
}

func (w *world) wantAhead(what string, got *scene.Weather, label string) {
	w.t.Helper()
	if got == nil {
		w.t.Errorf("%s: there is no weather, want %s", what, label)
	} else if got.Ahead != label {
		w.t.Errorf("%s is labelled %s, want %s", what, got.Ahead, label)
	}
}

func TestAComingHourHasItsOwnWeatherAndTheSunOfItsDay(t *testing.T) {
	inForecast(t, func(t *testing.T, w *world) {
		for start, want := range map[string]scene.Weather{
			"2026-12-22T14:00:00+11:00": {Ahead: "+3h", Condition: sky.Clear, IsDay: true, Temperature: 38.2, High: 38.8, Low: 27.1,
				Sunrise: moment(t, "2026-12-22T05:55:06+11:00"), Sunset: moment(t, "2026-12-22T20:42:13+11:00")},
			// After midnight, so all but the temperature is the next day's
			"2026-12-23T03:00:00+11:00": {Ahead: "+16h", Condition: sky.Drizzle, Temperature: 23.5, High: 32.5, Low: 12.6,
				Sunrise: moment(t, "2026-12-23T05:55:36+11:00"), Sunset: moment(t, "2026-12-23T20:42:42+11:00")},
		} {
			got := w.hour(start)
			if got == nil {
				t.Errorf("%s: there is no weather", start)
				continue
			}
			if !got.Sunrise.Equal(want.Sunrise) || !got.Sunset.Equal(want.Sunset) {
				t.Errorf("%s: the sun is up from %v to %v", start, got.Sunrise, got.Sunset)
			}
			got.Sunrise, got.Sunset, want.Sunrise, want.Sunset = time.Time{}, time.Time{}, time.Time{}, time.Time{}
			if *got != want {
				t.Errorf("%s: %+v\nwant %+v", start, *got, want)
			}
		}
	})
}

func TestAComingDayIsShownByDayAtItsWarmest(t *testing.T) {
	inForecast(t, func(t *testing.T, w *world) {
		got := w.service.DayAhead("2026-12-23")
		if got == nil {
			t.Fatal("there is no weather")
		}
		if got.Ahead != "+1d" || got.Condition != sky.HeavyRain || !got.IsDay || got.Temperature != 32.5 ||
			got.High != 32.5 || got.Low != 12.6 {
			t.Errorf("tomorrow is %+v", *got)
		}
		if got.Sunrise.Format("15:04") != "05:55" || got.Sunset.Format("2 15:04") != "23 20:42" {
			t.Errorf("the sun is up from %v to %v", got.Sunrise, got.Sunset)
		}
	})
}

func TestTheSunSetsBetweenTwoComingHours(t *testing.T) {
	inForecast(t, func(t *testing.T, w *world) {
		for start, isDay := range map[string]bool{
			"2026-12-22T20:00:00+11:00": true, "2026-12-22T21:00:00+11:00": false,
			"2026-12-23T05:00:00+11:00": false, "2026-12-23T06:00:00+11:00": true,
		} {
			if got := w.hour(start); got == nil || got.IsDay != isDay {
				t.Errorf("%s: %+v, want day %t", start, got, isDay)
			}
		}
	})
}

// The dashboard asks for what it was given, so every entry but the present ones has to be found.
func TestEveryEntryOfTheDashboardButThePresentOnesIsAhead(t *testing.T) {
	inForecast(t, func(t *testing.T, w *world) {
		view := w.service.View(false)
		for index, entry := range view.Hourly {
			got := w.service.HourAhead(entry.Time)
			if index == 0 {
				if got != nil {
					t.Errorf("the present hour is %s ahead", got.Ahead)
				}
				continue
			}
			w.wantAhead(entry.Time.String(), got, fmt.Sprintf("+%dh", index))
			if got != nil && (got.Condition.String() != entry.Condition || got.IsDay != entry.IsDay ||
				tenths(got.Temperature) != entry.Temperature) {
				t.Errorf("the panel has %+v, the dashboard %+v", *got, entry)
			}
		}
		for index, entry := range view.Daily {
			got := w.service.DayAhead(entry.Date)
			if index == 0 {
				if got != nil {
					t.Errorf("today is %s ahead", got.Ahead)
				}
				continue
			}
			w.wantAhead(entry.Date, got, fmt.Sprintf("+%dd", index))
			if got != nil && got.Condition.String() != entry.Condition {
				t.Errorf("the panel has %+v, the dashboard %+v", *got, entry)
			}
		}
	})
}

func TestWhatIsNotAheadInTheForecastIsRefused(t *testing.T) {
	inForecast(t, func(t *testing.T, w *world) {
		for what, start := range map[string]string{
			"an hour ago":                 "2026-12-22T10:00:00+11:00",
			"the present hour":            "2026-12-22T11:00:00+11:00",
			"between two hours":           "2026-12-22T14:30:00+11:00",
			"an hour the dashboard lacks": "2026-12-23T12:00:00+11:00",
			"an hour after the forecast":  "2026-12-29T00:00:00+11:00",
		} {
			if got := w.hour(start); got != nil {
				t.Errorf("%s is %s ahead", what, got.Ahead)
			}
		}
		if got := w.service.HourAhead(time.Time{}); got != nil {
			t.Errorf("no time at all is %s ahead", got.Ahead)
		}
		for what, date := range map[string]string{
			"yesterday": "2026-12-21", "today": "2026-12-22", "a day after the forecast": "2026-12-29",
			"no day of the calendar": "2026-12-32", "no date": "tomorrow", "nothing": "",
			"an hour": "2026-12-23T00:00:00+11:00",
		} {
			if got := w.service.DayAhead(date); got != nil {
				t.Errorf("%s is %s ahead", what, got.Ahead)
			}
		}
	})
}

func TestAnHourIsFoundWhateverZoneItIsWrittenIn(t *testing.T) {
	inForecast(t, func(t *testing.T, w *world) {
		for _, start := range []string{
			"2026-12-22T14:00:00+11:00", "2026-12-22T03:00:00Z", "2026-12-21T17:00:00-10:00", "2026-12-22T08:30:00+05:30",
		} {
			w.wantAhead(start, w.hour(start), "+3h")
		}
	})
}

func TestTheLabelCountsFromNowAsTimePasses(t *testing.T) {
	inForecast(t, func(t *testing.T, w *world) {
		const three, tomorrow, dayAfter = "2026-12-22T14:00:00+11:00", "2026-12-23", "2026-12-24"
		w.wantAhead("at 11:08", w.hour(three), "+3h")
		w.wait(51 * time.Minute)
		w.wantAhead("at 11:59", w.hour(three), "+3h")
		w.wait(time.Minute)
		w.wantAhead("at 12:00", w.hour(three), "+2h")
		w.wait(time.Hour)
		w.wantAhead("at 13:00", w.hour(three), "+1h")
		w.wait(time.Hour)
		if got := w.hour(three); got != nil {
			t.Errorf("at 14:00 the present hour is %s ahead", got.Ahead)
		}

		w.wantAhead("in the afternoon", w.service.DayAhead(tomorrow), "+1d")
		w.wantAhead("in the afternoon", w.service.DayAhead(dayAfter), "+2d")
		w.wait(10 * time.Hour)
		if got := w.service.DayAhead(tomorrow); got != nil {
			t.Errorf("after midnight today is %s ahead", got.Ahead)
		}
		w.wantAhead("after midnight", w.service.DayAhead(dayAfter), "+1d")
	})
}

func TestADayThatIsLeftOutOfTheForecastIsStillCounted(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		good := string(fixture(t, "melbourne.json"))
		content := strings.Replace(good, `"temperature_2m_max":[38.8,32.5,`, `"temperature_2m_max":[38.8,null,`, 1)
		if content == good {
			t.Fatal("the fixture has no such days")
		}
		w.respond(func(*http.Request) (*http.Response, error) { return w.answer(http.StatusOK, []byte(content)) })
		w.run()
		w.choose(&melbourne)
		if got := w.service.DayAhead("2026-12-23"); got != nil {
			t.Errorf("a day without numbers is shown as %+v", *got)
		}
		if got := w.hour("2026-12-23T03:00:00+11:00"); got != nil {
			t.Errorf("an hour of it is shown as %+v", *got)
		}
		w.wantAhead("the day after it", w.service.DayAhead("2026-12-24"), "+2d")
	})
}

func TestThePolarDayHasNoSunriseToShowAhead(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		forecast := decodeFixture(t, "polar-day.json")
		seen := snapshot{forecast: forecast, moment: forecast.hours[0].start}
		got := seen.hourAhead(forecast.hours[1].start)
		if got == nil || !got.Sunrise.IsZero() || !got.Sunset.IsZero() || !got.IsDay {
			t.Errorf("the next hour is %+v", got)
		}
	})
}

func TestNothingIsAheadWithoutAPlaceOrAForecast(t *testing.T) {
	inWorld(t, func(t *testing.T, w *world) {
		wantNothing := func(when string) {
			t.Helper()
			if w.hour("2026-12-22T14:00:00+11:00") != nil || w.service.DayAhead("2026-12-23") != nil {
				t.Errorf("%s there is weather ahead", when)
			}
		}
		wantNothing("without a place")
		w.fail()
		w.run()
		w.choose(&melbourne)
		wantNothing("without a forecast")
		w.recover()
		w.wait(5 * time.Minute)
		w.wantAhead("with one", w.hour("2026-12-22T14:00:00+11:00"), "+3h")
		w.fail()
		w.choose(&hobart)
		wantNothing("with one for another place")
		w.choose(nil)
		wantNothing("with the place taken away")
	})
}

func TestAStoredForecastIsLookedThroughWithoutANetwork(t *testing.T) {
	inForecast(t, func(t *testing.T, w *world) {
		w.respond(func(*http.Request) (*http.Response, error) { return nil, io.ErrUnexpectedEOF })
		w.wait(3 * time.Hour)
		w.restart()
		w.run()
		w.choose(&melbourne)
		if w.service.HasFetched() {
			t.Fatal("the forecast is not from the card")
		}
		// 14:08
		w.wantAhead("after three hours", w.hour("2026-12-22T16:00:00+11:00"), "+2h")
		w.wantAhead("after three hours", w.service.DayAhead("2026-12-23"), "+1d")

		w.wait(30 * time.Hour)
		if w.service.Panel() != nil {
			t.Fatal("the forecast is not too old for the live weather")
		}
		// 20:08 the next day
		w.wantAhead("after 33 hours", w.hour("2026-12-23T22:00:00+11:00"), "+2h")
		w.wantAhead("after 33 hours", w.service.DayAhead("2026-12-24"), "+1d")
		if w.hour("2026-12-22T22:00:00+11:00") != nil || w.service.DayAhead("2026-12-23") != nil {
			t.Error("what has passed is still ahead")
		}

		w.wait(8 * 24 * time.Hour)
		if w.hour("2026-12-28T23:00:00+11:00") != nil || w.service.DayAhead("2026-12-28") != nil {
			t.Error("a forecast that has run out has weather ahead")
		}
	})
}
