package app

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/director"
	"github.com/lahlan-h/celestial-melody/internal/frame"
	"github.com/lahlan-h/celestial-melody/internal/special"
)

var discardLog = log.New(io.Discard, "", 0)

// aPlaceInTheSouth is no town.
const aPlaceInTheSouth = `"weather":{"place":{"name":"Nowhere","latitude":-36,"longitude":140,` +
	`"timezone":"Australia/Adelaide"}}`

func (r *running) plays(piece string) {
	r.t.Helper()
	r.statusBecomes("the piece "+piece, "display", func(display map[string]any) bool {
		return display["because"] == "special" && display["showing"] == "special" && display["piece"] == piece
	})
}

func TestEachPieceIsPlayedWhenItIsAskedForAndRefusedWithAReason(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.connectPanel()
	refused := func(piece string, code int, reason string) {
		t.Helper()
		got, body := r.post("/api/display/special", `{"piece":"`+piece+`"}`)
		if said, _ := body["error"].(string); got != code || !strings.Contains(said, reason) {
			t.Errorf("%s answered %d %v, want %d and %q", piece, got, body, code, reason)
		}
	}
	refused("easter", http.StatusBadRequest, "piece must be one of")
	refused("birthday", http.StatusConflict, "date of the birthday")
	refused("anniversary", http.StatusConflict, "date of the anniversary")
	refused("valentines", http.StatusConflict, "place")

	// Anything that stands before the layouts ends the start-up, which a piece would wait for
	r.set(`{"power":"off"}`)
	r.shows("off", "power")
	r.set(`{"power":"on","special_days":{"birthday":"2001-02-28","anniversary":"2011-11-11"},` + aPlaceInTheSouth + `}`)
	r.shows("planets", "chosen")
	for _, piece := range special.Pieces {
		if code, body := r.post("/api/display/special", `{"piece":"`+string(piece)+`"}`); code != http.StatusOK {
			t.Fatalf("%s answered %d %v", piece, code, body)
		}
		r.plays(string(piece))
	}

	r.set(`{"power":"off"}`)
	r.shows("off", "power")
	refused("birthday", http.StatusConflict, "The display is off")
	r.set(`{"power":"on","test_pattern":"grey"}`)
	r.shows("test", "test")
	refused("birthday", http.StatusConflict, "test pattern")
	if strings.Contains(r.log.String(), "2001") || strings.Contains(r.log.String(), "2011") {
		t.Errorf("a date is in the log: %s", r.log)
	}
}

func TestAPieceEndsWhenItIsStoppedAndWhenAnotherScreenIsAskedFor(t *testing.T) {
	r := startApp(t, false, clockIsSet)
	r.connectPanel()
	r.set(`{"power":"off"}`)
	r.shows("off", "power")
	r.set(`{"power":"on"}`)
	r.shows("planets", "chosen")

	r.post("/api/display/special", `{"piece":"new-year"}`)
	r.plays("new-year")
	if code, body := r.change(http.MethodDelete, "/api/display/special", `{}`); code != http.StatusOK {
		t.Fatalf("stopping it answered %d %v", code, body)
	}
	r.shows("planets", "chosen")

	r.post("/api/display/special", `{"piece":"new-year"}`)
	r.plays("new-year")
	r.post("/api/display", `{"brightness":50}`)
	r.plays("new-year")
	r.post("/api/display", `{"layout":"weather"}`)
	r.shows("weather", "chosen")
}

// The date and the place are taken as they are, so the person has to hear at once that the day will pass without a piece.
func TestTheDaysThatHaveNoPieceAreNamedWithTheReason(t *testing.T) {
	r := startApp(t, false, nil)
	const inTheNorth = `"weather":{"place":{"name":"Nowhere","latitude":50,"longitude":10,"timezone":"Europe/Berlin"}}`
	for _, test := range []struct {
		change                  string
		anniversary, valentines string
	}{
		{`{}`, "", "Choose a place"},
		{`{"special_days":{"anniversary":"2024-03-09"}}`, "Choose a place", "Choose a place"},
		{"{" + inTheNorth + "}", "Southern Cross", "between the equator"},
		{"{" + aPlaceInTheSouth + "}", "", ""},
		{`{"weather":{"place":{"name":"Nowhere","latitude":-16,"longitude":145,"timezone":"Australia/Brisbane"}},` +
			`"special_days":{"anniversary":"2024-09-09"}}`, "Southern Cross", ""},
		{`{"special_days":{"anniversary":null}}`, "", ""},
		{"{" + inTheNorth + `,"special_days":{"valentines":false}}`, "", ""},
	} {
		r.set(test.change)
		var report struct{ Refusals map[string]string }
		if code, body := r.get("/api/special-days"); code != http.StatusOK || json.Unmarshal(body, &report) != nil {
			t.Fatalf("answered %d %s", code, body)
		}
		for piece, want := range map[string]string{"anniversary": test.anniversary, "valentines": test.valentines} {
			if got := report.Refusals[piece]; (got == "") != (want == "") || !strings.Contains(got, want) {
				t.Errorf("after %s: %s: %q, want %q", test.change, piece, got, want)
			}
		}
	}
}

func TestAPieceIsRefusedWhileNobodyKnowsTheDate(t *testing.T) {
	r := startApp(t, false, func(a *App) { a.isClockSet = func() bool { return false } })
	r.connectPanel()
	if code, body := r.post("/api/display/special", `{"piece":"new-year"}`); code != http.StatusConflict {
		t.Errorf("answered %d %v", code, body)
	}
}

func TestTheDaysPieceIsHandedToTheDirectorAheadOfItsTimeAndWithdrawnWithItsDate(t *testing.T) {
	directory := t.TempDir()
	notNew(t, directory)
	a, err := New(Config{Dev: true, DataDirectory: directory, Transport: noInternet,
		Getenv: func(string) string { return "" }, Log: discardLog})
	if err != nil {
		t.Fatal(err)
	}
	patch := func(change string) {
		t.Helper()
		if err := a.settings.Patch([]byte(change)); err != nil {
			t.Fatal(err)
		}
		a.applySettings()
	}
	patch(`{"special_days":{"birthday":"2001-02-28"}}`)
	morning := time.Date(2026, time.February, 28, 7, 59, 0, 0, time.UTC)

	a.offerSpecial(morning)
	if a.director.HasOffer() {
		t.Fatal("the piece is there a minute early")
	}
	a.offerSpecial(morning.Add(58 * time.Second))
	if !a.director.HasOffer() || a.offered.due.Piece != special.Birthday {
		t.Fatalf("two seconds before eight the offer is %+v", a.offered)
	}
	patch(`{"special_days":{"birthday":null}}`)
	a.offerSpecial(morning.Add(59 * time.Second))
	if a.director.HasOffer() {
		t.Error("the piece is still there without a date")
	}

	// In the north the sky pieces cannot be drawn, which must not keep the others from their turn
	patch(`{"special_days":{"birthday":"2001-02-28","anniversary":"2011-02-28"},` +
		`"weather":{"place":{"name":"Nowhere","latitude":50,"longitude":10,"timezone":"UTC"}}}`)
	a.agenda = special.Agenda{}
	a.offerSpecial(morning.Add(time.Minute))
	a.offerSpecial(morning.Add(61 * time.Second))
	if a.offered.due.Piece != special.Birthday {
		t.Errorf("the offer is %+v, want the birthday", a.offered)
	}
}

func TestTheEndOfTheYearInterruptsAPieceThatSomebodyAskedFor(t *testing.T) {
	directory := t.TempDir()
	notNew(t, directory)
	a := idleApp(t, directory)
	night := time.Date(2026, time.December, 31, 23, 59, 48, 0, time.UTC)
	var picture frame.Frame
	a.director.GoDark()
	a.offerSpecial(night)
	a.director.PlaySpecial(&director.SpecialPiece{
		Name: "birthday", Scene: special.NewBirthday(night.AddDate(-30, 0, 0)), Until: night.Add(time.Minute),
	})
	a.director.Render(&picture, night.Add(time.Second), true, 30)
	if got := a.director.Status().Piece; got != "birthday" {
		t.Fatalf("playing %q, want the birthday", got)
	}
	a.director.Render(&picture, night.Add(2*time.Second), true, 30)
	if got := a.director.Status().Piece; got != "new-year" {
		t.Errorf("ten seconds before midnight %q plays", got)
	}
}

func TestTheEndOfTheYearPlaysOutWhenTheScheduleSwitchesTheDisplayOffAtMidnight(t *testing.T) {
	directory := t.TempDir()
	notNew(t, directory)
	a := idleApp(t, directory,
		`{"schedule":{"enabled":true,"entries":[{"from":"00:00","to":"07:00","show":"off"}]}}`)
	midnight := time.Date(2027, time.January, 1, 0, 0, 0, 0, time.UTC)
	const framesPerSecond = 30
	var picture frame.Frame
	a.director.GoDark()
	a.offerSpecial(midnight.Add(-special.YearsEndLead - 2*time.Second))

	frames := 0
	renderUntil := func(end time.Time) (off bool) {
		for ; ; frames++ {
			now := midnight.Add(-special.YearsEndLead + time.Duration(frames)*time.Second/framesPerSecond)
			if now.After(end) {
				return off
			}
			off = a.director.Render(&picture, now, true, framesPerSecond)
		}
	}
	for _, second := range []time.Duration{-1, 0, 4} {
		off := renderUntil(midnight.Add(second * time.Second))
		if got := a.director.Status().Piece; got != "new-year" || off {
			t.Fatalf("%d seconds after midnight %q plays and off is %t, want the end of the year on a lit panel",
				second, got, off)
		}
	}
	if off := renderUntil(midnight.Add(6 * time.Second)); !off || a.director.Status().Because != director.BecauseSchedule {
		t.Errorf("when the piece is over off is %t because of %q, want the schedule to have the display off",
			off, a.director.Status().Because)
	}
}
