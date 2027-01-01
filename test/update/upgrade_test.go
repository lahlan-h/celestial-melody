package update_test

import (
	"bytes"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/lahlan-h/celestial-melody/internal/registry/registrytest"
)

const (
	// previousVersion is what the devices in the field run. Its programs are built from its own source, which
	// `make test-update` puts in previousSource.
	previousVersion = "0.5.4"
	previousSource  = "../../build/previous"

	ownersPIN = "2468"
)

// The settings that the previous version does not know, as they are on a device that has just been updated.
var newSettings = map[string]any{"planets.book_corners": []any{"none", "none", "none", "none"}}

// What the previous version's app says at its start of an owner who has chosen the garden and put it in the schedule.
// Only the journal has it: the dashboard says nothing.
var gardenComplaints = []string{
	"stored layout must be one of", "stored schedule.entries has a mistake in number 3: show must be one of",
}

// upgradePrograms are the previous version's programs and this source's, or a skipped test without the former.
func upgradePrograms(t *testing.T) programs {
	t.Helper()
	programs := buildPrograms(t)
	if programs.app[previousVersion] == "" {
		message := "the previous version's source is not in build/previous: run `make test-update`, which puts it there"
		if *requirePrevious {
			t.Fatal(message)
		}
		t.Skip(message)
	}
	return programs
}

// phone is one on the home network, where the PIN counts. The device's own programs are never asked for it.
type phone struct {
	t       *testing.T
	address string
	session *http.Cookie
}

func (d *device) newPhone() *phone { return &phone{t: d.t, address: d.onTheNetwork(d.appURL)} }

func (p *phone) send(method, path, contentType string, body []byte) (code int, answer string) {
	p.t.Helper()
	request, err := http.NewRequest(method, p.address+path, bytes.NewReader(body))
	if err != nil {
		p.t.Fatal(err)
	}
	request.Header.Set("X-Celestial", "1")
	request.Header.Set("Content-Type", contentType)
	if p.session != nil {
		request.AddCookie(p.session)
	}
	response, err := httpClient.Do(request)
	if err != nil {
		p.t.Fatal(err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		p.t.Fatal(err)
	}
	if cookies := response.Cookies(); len(cookies) > 0 {
		p.session = cookies[0]
	}
	return response.StatusCode, string(content)
}

// ask sends a request that has to succeed and returns the answer.
func (p *phone) ask(method, path, body string) string {
	p.t.Helper()
	return p.mustSend(method, path, "application/json", []byte(body))
}

func (p *phone) mustSend(method, path, contentType string, body []byte) string {
	p.t.Helper()
	code, answer := p.send(method, path, contentType, body)
	if code < 200 || code > 299 {
		p.t.Fatalf("%s %s answered %d: %s", method, path, code, answer)
	}
	return answer
}

func (p *phone) read(path string, into any) {
	p.t.Helper()
	decode(p.t, p.ask(http.MethodGet, path, ""), into)
}

func decode(t *testing.T, content string, into any) {
	t.Helper()
	if err := json.Unmarshal([]byte(content), into); err != nil {
		t.Fatalf("%q: %v", content, err)
	}
}

// settings returns every setting by its path, such as "photos.order".
func (p *phone) settings() map[string]any {
	p.t.Helper()
	return settingsIn(p.t, p.ask(http.MethodGet, "/api/settings", ""))
}

func settingsIn(t *testing.T, content string) map[string]any {
	t.Helper()
	var groups map[string]any
	decode(t, content, &groups)
	byPath := map[string]any{}
	for name, value := range groups {
		group, isGroup := value.(map[string]any)
		if !isGroup {
			byPath[name] = value
			continue
		}
		for member, value := range group {
			byPath[name+"."+member] = value
		}
	}
	return byPath
}

// change sets the settings with these paths.
func (p *phone) change(byPath map[string]any) {
	p.t.Helper()
	groups := map[string]any{}
	for path, value := range byPath {
		name, member, isGrouped := strings.Cut(path, ".")
		if !isGrouped {
			groups[name] = value
			continue
		}
		group, _ := groups[name].(map[string]any)
		if group == nil {
			group = map[string]any{}
			groups[name] = group
		}
		group[member] = value
	}
	body, err := json.Marshal(groups)
	if err != nil {
		p.t.Fatal(err)
	}
	p.ask(http.MethodPatch, "/api/settings", string(body))
}

// belongings is what the owner has on the device, as it was before the update.
type belongings struct {
	settings map[string]any
	// served is what the app answers about the albums and the photos, by path.
	served map[string]string
	// forecastFrom is when the forecast was fetched.
	forecastFrom time.Time
	// card is every file in the app's directory.
	card map[string]string
}

// newOwnedDevice is a device as the ones in the field are: made with the previous version, running it, and set up
// and filled by its owner through that version's own API. Its internet is gone by the time this returns.
func newOwnedDevice(t *testing.T, programs programs) (*device, *phone, belongings) {
	t.Helper()
	d := provision(t, programs, previousVersion)
	internet := newInternet(t)
	app := d.units["app"]
	app.environment = append(app.environment, internet.environment()...)
	// The app writes this once a phone has opened the dashboard over the home Wi-Fi, of which there is none here
	writeFile(t, filepath.Join(d.data, "app", "dashboard-opened"), "", 0o644)
	d.bootFromFactory()

	owner := d.newPhone()
	owner.ask(http.MethodPut, "/api/pin", `{"current":"","new":"`+ownersPIN+`"}`)
	owner.chooseEverySetting()
	paths := owner.addPhotos()
	owner.linkSpotify()

	var had belongings
	awaitThat(t, "the forecast on the card and the moment of switching off", func() bool {
		_, err := os.Stat(filepath.Join(d.data, "app", "weather.json"))
		had.settings = owner.settings()
		return err == nil && had.settings["switched_off_at"] != nil
	})
	internet.cut()

	had.forecastFrom = owner.forecastFrom()
	had.served = owner.readAll(paths)
	had.card = d.card()
	return d, owner, had
}

// chooseEverySetting moves every setting of the previous version away from its default, but for the test pattern,
// which would hide everything else.
func (p *phone) chooseEverySetting() {
	p.t.Helper()
	defaults := p.settings()
	for path := range newSettings {
		if _, isKnown := defaults[path]; isKnown {
			p.t.Fatalf("the previous version already has the setting %s, so it is not the previous version", path)
		}
	}
	p.change(map[string]any{
		"brightness":                  35,
		"layout":                      "photos",
		"power":                       "off",
		"forest.background":           "moon-ring",
		"forest.clock_shown":          false,
		"forest.clock_position":       "top-right",
		"forest.clock_size":           "large",
		"forest.clock_color":          "gold",
		"forest.clock_seconds":        true,
		"forest.clock_date":           true,
		"planets.view":                "galaxy",
		"planets.orbits":              false,
		"planets.trails":              true,
		"planets.corners":             []string{"high-low", "sunrise", "sunset", "none"},
		"planets.christmas_countdown": "bottom-left",
		"photos.overlay":              "clock-weather",
		"photos.interval_seconds":     45,
		"photos.order":                "shuffled",
		"photos.transition":           "fade",
		"photos.info_every":           3,
		"clock.twenty_four_hour":      true,
		"weather.place": map[string]any{
			"name": "Melbourne", "region": "Victoria", "country": "Australia",
			"latitude": -37.814, "longitude": 144.96332, "timezone": ownersZone,
		},
		"weather.units":    "fahrenheit",
		"music.takes_over": false,
		"schedule.enabled": true,
		// Hours away, because every change of the schedule ends what was chosen by hand
		"schedule.entries": []any{
			scheduled(p.t, 8, 9, "off", 20), scheduled(p.t, 10, 11, "weather", 55),
		},
		"special_days.birthday":              "1990-02-28",
		"special_days.anniversary":           "2015-06-20",
		"special_days.valentines":            false,
		"special_days.new_year":              false,
		"special_days.christmas_decorations": false,
		"special_days.birthday_decorations":  false,
	})

	chosen := p.settings()
	for path, byDefault := range defaults {
		// The app notes the moment of switching off by itself, a moment later
		if path == "test_pattern" || path == "switched_off_at" {
			continue
		}
		if reflect.DeepEqual(chosen[path], byDefault) {
			p.t.Fatalf("%s still has its default, so nothing would show that it was lost", path)
		}
	}
}

const ownersZone = "Australia/Melbourne"

// scheduled is an entry of the schedule from so many hours from now until so many, as the app answers it.
func scheduled(t *testing.T, from, to int, show string, brightness float64) map[string]any {
	t.Helper()
	zone, err := time.LoadLocation(ownersZone)
	if err != nil {
		t.Fatal(err)
	}
	in := func(hours int) string {
		return time.Now().In(zone).Add(time.Duration(hours) * time.Hour).Format("15:04")
	}
	return map[string]any{"from": in(from), "to": in(to), "show": show, "brightness": brightness}
}

// chooseTheGarden makes the garden the owner's screen and gives it a time in the schedule, which is now, and puts a
// widget of the books into a corner beside the ordinary ones. It returns all settings as they are to be from then on.
func (p *phone) chooseTheGarden(settings map[string]any) map[string]any {
	p.t.Helper()
	entries := slices.Clone(settings["schedule.entries"].([]any))
	chosen := map[string]any{
		"layout":               "garden",
		"schedule.entries":     append(entries, scheduled(p.t, -1, 1, "garden", 45)),
		"planets.book_corners": []any{"none", "books-read", "none", "none"},
		"brightness":           70.0,
		"power":                "on",
	}
	for path, byDefault := range newSettings {
		if value, isChosen := chosen[path]; !isChosen || reflect.DeepEqual(value, byDefault) {
			p.t.Fatalf("%s still has its default, so nothing would show that it was lost", path)
		}
	}
	p.change(chosen)
	settings = maps.Clone(settings)
	maps.Copy(settings, chosen)
	return settings
}

// keepBooks puts books on all three lists, of this year and an earlier one, and sets a target. From then on they are
// among what the owner had on the card. It returns what the dashboard is told of them.
func (p *phone) keepBooks(d *device, had belongings) (told string) {
	p.t.Helper()
	for _, book := range []string{
		`{"title":"Persuasion","author":"Jane Austen","first_published":1817,"state":"read"}`,
		`{"title":"Dracula","author":"Bram Stoker","first_published":1897,"state":"read","finished_on":"2019-05-04"}`,
		`{"title":"Jane Eyre","author":"Charlotte Brontë","first_published":1847,"state":"reading"}`,
		`{"title":"Walden","author":"","first_published":null,"state":"planned"}`,
	} {
		p.ask(http.MethodPost, "/api/books", book)
	}
	p.ask(http.MethodPut, "/api/books/target", `{"target":24}`)
	had.card["books.json"] = d.card()["books.json"]
	if had.card["books.json"] == "" {
		p.t.Fatal("the books are not on the card")
	}
	return p.ask(http.MethodGet, "/api/books", "")
}

// checkBooks compares what the dashboard is told of the books with what it was told before.
func (p *phone) checkBooks(where, told string) {
	p.t.Helper()
	if now := p.ask(http.MethodGet, "/api/books", ""); now != told {
		p.t.Errorf("%s: the books are %s, want %s", where, now, told)
	}
}

// withoutTheGarden returns the settings as the previous version has them, and writes them once it saves any change: it
// falls back to the planets, and the garden's time is gone from the schedule.
func withoutTheGarden(settings map[string]any) map[string]any {
	known := maps.Clone(settings)
	known["layout"] = "planets"
	known["schedule.entries"] = slices.DeleteFunc(slices.Clone(settings["schedule.entries"].([]any)),
		func(entry any) bool { return entry.(map[string]any)["show"] == "garden" })
	return known
}

// withoutNewSettings returns the settings that the previous version answers with. It keeps the others in the file.
func withoutNewSettings(settings map[string]any) map[string]any {
	known := maps.Clone(settings)
	for path := range newSettings {
		delete(known, path)
	}
	return known
}

// awaitShowing waits until the display shows the layout, for the reason that the status gives.
func (p *phone) awaitShowing(layout, because string) {
	p.t.Helper()
	awaitThat(p.t, "the display to show "+layout+", "+because, func() bool {
		var status struct {
			Display struct{ Showing, Because string }
		}
		p.read("/api/status", &status)
		return status.Display.Showing == layout && status.Display.Because == because
	})
}

// addPhotos makes an album of three photos in an order of its own, and one that is not in rotation. It returns the
// addresses that tell all about them.
func (p *phone) addPhotos() (paths []string) {
	p.t.Helper()
	paths = []string{"/api/albums"}
	add := func(album string, photos int) (albumPath string, photoIDs []string) {
		var made struct{ ID string }
		decode(p.t, p.ask(http.MethodPost, "/api/albums", `{"name":"`+album+`"}`), &made)
		albumPath = "/api/albums/" + made.ID
		for number := range photos {
			answer := p.mustSend(http.MethodPost, albumPath+"/photos", "image/png", photograph(p.t, len(paths)+number))
			decode(p.t, answer, &made)
			photoIDs = append(photoIDs, made.ID)
		}
		paths = append(paths, albumPath)
		for _, id := range photoIDs {
			paths = append(paths, "/api/photos/"+id+"/image", "/api/photos/"+id+"/thumb")
		}
		return albumPath, photoIDs
	}

	holiday, ids := add("Holiday", 3)
	order, err := json.Marshal(map[string][]string{"photo_ids": {ids[2], ids[0], ids[1]}})
	if err != nil {
		p.t.Fatal(err)
	}
	p.ask(http.MethodPut, holiday+"/order", string(order))
	resting, _ := add("Resting", 1)
	p.ask(http.MethodPatch, resting, `{"in_rotation":false}`)
	return paths
}

// photograph is a picture unlike that of any other number.
func photograph(t *testing.T, number int) []byte {
	t.Helper()
	picture := image.NewRGBA(image.Rect(0, 0, 96, 64))
	for y := range 64 {
		for x := range 96 {
			picture.Set(x, y, color.RGBA{R: uint8(40 * number), G: uint8(2 * x), B: uint8(3 * y), A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, picture); err != nil {
		t.Fatal(err)
	}
	return encoded.Bytes()
}

// linkSpotify goes through the login as a phone does, with a Spotify that approves of everything.
func (p *phone) linkSpotify() {
	p.t.Helper()
	var login struct{ URL string }
	decode(p.t, p.ask(http.MethodPost, "/api/spotify/login", "{}"), &login)
	page, err := url.Parse(login.URL)
	if err != nil {
		p.t.Fatal(err)
	}
	p.ask(http.MethodGet, "/api/spotify/callback?"+
		url.Values{"code": {"approved"}, "state": {page.Query().Get("state")}}.Encode(), "")
	if !p.isLinkedToSpotify() {
		p.t.Fatal("Spotify could not be linked")
	}
}

func (p *phone) isLinkedToSpotify() bool {
	p.t.Helper()
	var spotify struct{ Linked bool }
	p.read("/api/spotify", &spotify)
	return spotify.Linked
}

// forecastFrom returns when the forecast that the dashboard is shown was fetched, and fails if there is none.
func (p *phone) forecastFrom() time.Time {
	p.t.Helper()
	var weather struct {
		FetchedAt     time.Time `json:"fetched_at"`
		Current       *struct{}
		Hourly, Daily []struct{}
	}
	p.read("/api/weather", &weather)
	if weather.Current == nil || len(weather.Hourly) == 0 || len(weather.Daily) == 0 {
		p.t.Errorf("the dashboard is not given the whole forecast: %+v", weather)
	}
	return weather.FetchedAt
}

func (p *phone) readAll(paths []string) map[string]string {
	p.t.Helper()
	served := map[string]string{}
	for _, path := range paths {
		served[path] = p.ask(http.MethodGet, path, "")
	}
	return served
}

// card returns every file in the app's directory.
func (d *device) card() map[string]string {
	d.t.Helper()
	files := map[string]string{}
	directory := os.DirFS(filepath.Join(d.data, "app"))
	err := fs.WalkDir(directory, ".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		content, err := fs.ReadFile(directory, path)
		files[path] = string(content)
		return err
	})
	if err != nil {
		d.t.Fatal(err)
	}
	return files
}

func (d *device) settingsOnCard() map[string]any {
	d.t.Helper()
	return settingsIn(d.t, d.card()["settings.json"])
}

func checkSettings(t *testing.T, where string, got, want map[string]any) {
	t.Helper()
	for _, path := range differences(got, want) {
		t.Errorf("%s: %s is %v, want %v", where, path, got[path], want[path])
	}
}

// differences returns the keys under which two maps do not hold the same.
func differences[V any](got, want map[string]V) []string {
	differing := map[string]bool{}
	for key := range want {
		value, isThere := got[key]
		differing[key] = !isThere || !reflect.DeepEqual(value, want[key])
	}
	for key := range got {
		if _, isWanted := want[key]; !isWanted {
			differing[key] = true
		}
	}
	maps.DeleteFunc(differing, func(_ string, differs bool) bool { return !differs })
	return slices.Sorted(maps.Keys(differing))
}

// checkBelongings compares everything but the settings with what the owner had: over the network, where the phone's
// session from before the update has to be good, and on the card. complaints is everything that the apps are to have
// said about the card since the device was made, a part of each line.
func (d *device) checkBelongings(where string, owner *phone, had belongings, complaints ...string) {
	d.t.Helper()
	d.checkPIN(where)
	for _, path := range differences(owner.readAll(slices.Collect(maps.Keys(had.served))), had.served) {
		d.t.Errorf("%s: %s does not answer what it did before the update", where, path)
	}
	if from := owner.forecastFrom(); !from.Equal(had.forecastFrom) {
		d.t.Errorf("%s: the forecast is from %v, want the stored one from %v", where, from, had.forecastFrom)
	}
	if !owner.isLinkedToSpotify() {
		d.t.Errorf("%s: Spotify is no longer linked", where)
	}

	card, before := d.card(), maps.Clone(had.card)
	delete(card, "settings.json")
	delete(before, "settings.json")
	for _, path := range differences(card, before) {
		_, isThere := card[path]
		_, wasThere := before[path]
		d.t.Errorf("%s: %s on the card is not as it was (there before: %t, there now: %t)", where, path, wasThere,
			isThere)
	}

	said := d.complaints()
	if !slices.EqualFunc(said, complaints, strings.Contains) {
		d.t.Errorf("%s: the app complained about the card: %q, want %q", where, said, complaints)
	}
}

// complaints returns what the apps have said at their starts about a file, or a part of one, that they cannot use.
func (d *device) complaints() (lines []string) {
	for line := range strings.Lines(d.log.String()) {
		isComplaint := func(complaint string) bool { return strings.Contains(line, complaint) }
		if strings.HasPrefix(line, "[app, ") && slices.ContainsFunc([]string{
			"stored ", "unusable", "aside", "damaged", "recovered", "cannot be saved"}, isComplaint) {
			lines = append(lines, line)
		}
	}
	return lines
}

// checkPIN is a phone that has not entered the PIN yet.
func (d *device) checkPIN(where string) {
	d.t.Helper()
	visitor := d.newPhone()
	try := func(method, path, body string, want int) {
		d.t.Helper()
		if code, _ := visitor.send(method, path, "application/json", []byte(body)); code != want {
			d.t.Errorf("%s: %s %s answers a phone without a session %d, want %d", where, method, path, code, want)
		}
	}
	try(http.MethodGet, "/api/settings", "", http.StatusUnauthorized)
	try(http.MethodPost, "/api/unlock", `{"pin":"1357"}`, http.StatusUnauthorized)
	try(http.MethodPost, "/api/unlock", `{"pin":"`+ownersPIN+`"}`, http.StatusOK)
	try(http.MethodGet, "/api/settings", "", http.StatusOK)
}

// install does what the dashboard's two buttons do.
func (p *phone) install(d *device, id string) {
	p.t.Helper()
	p.ask(http.MethodPost, "/api/update/check", "{}")
	d.awaitUpdater("the published release as available", 30*time.Second, func(status updaterStatus) bool {
		return status.Phase == "idle" && status.Available != nil && status.Available.ID == id
	})
	p.ask(http.MethodPost, "/api/update/install", "{}")
}

func (d *device) awaitKept(id string) {
	d.t.Helper()
	d.awaitUpdater("the release kept", confirmDeadline+60*time.Second, func(status updaterStatus) bool {
		return status.Current == id && status.Pending == "" && status.ended("installed") && status.Phase == "idle"
	})
	d.awaitHealthyApp(built.version)
}

func awaitThat(t *testing.T, what string, condition func() bool) {
	t.Helper()
	for deadline := time.Now().Add(30 * time.Second); !condition(); time.Sleep(100 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("waited in vain for %s", what)
		}
	}
}

// goBack does what the dashboard's button does, and waits for the previous version.
func (p *phone) goBack(d *device) {
	p.t.Helper()
	p.ask(http.MethodPost, "/api/update/revert", "{}")
	d.awaitUpdater("the previous version again", 60*time.Second, func(status updaterStatus) bool {
		return status.runs("factory", "factory") && status.Phase == "idle"
	})
	d.awaitHealthyApp(previousVersion)
}

// Proves the ordinary upgrade of a device in the field: the previous version's own app, updater and selector take in
// this release, asked by the dashboard's buttons behind the PIN, and keep it after its healthy minute, although the
// owner had switched the display off and the internet is gone. Every setting is as it was and the new one has its
// default; the PIN, the albums, the photos, the Spotify login and the stored forecast are there; and no file on the
// card has changed at all.
//
// It then proves what going back by hand costs an owner who keeps books and has chosen the garden, which the previous
// version does not know. That one shows the planets, also at the garden's time in the schedule, which its dashboard is
// not told of, and the four ordinary widgets, also in the corner that one of the books had. But it only reads the
// settings and leaves them as they are, even when the owner picks the planets there, which it takes for no change.
// Coming forward again, the owner finds the garden as they left it.
//
// The choice of the screen and the garden's times in the schedule are lost once the previous version saves a change.
// It does so without the owner as well: a display that was off is switched on at the schedule's next change, and that
// is saved. The widgets of the books stay in the file, and the previous version never touches the books: books.json
// is the same to the byte at every step.
func TestUpgradingThePreviousVersionKeepsEverythingAndSoDoesGoingBackByHandUntilItSaves(t *testing.T) {
	t.Parallel()
	programs := upgradePrograms(t)
	d, owner, had := newOwnedDevice(t, programs)

	release := d.publish(registrytest.OCIIndex, programs.release(t, nil))
	owner.install(d, release.ID)
	d.awaitKept(release.ID)

	settings := maps.Clone(had.settings)
	maps.Copy(settings, newSettings)
	checkSettings(t, "after the upgrade", owner.settings(), settings)
	d.checkBelongings("after the upgrade", owner, had)
	if d.card()["settings.json"] != had.card["settings.json"] {
		t.Error("the upgrade alone has rewritten settings.json")
	}

	told := owner.keepBooks(d, had)
	settings = owner.chooseTheGarden(settings)
	// It was noted for the time off that this change ended, and any change after that clears it
	owner.change(map[string]any{"brightness": 65.0})
	settings["brightness"], settings["switched_off_at"] = 65.0, nil
	checkSettings(t, "after choosing the garden", owner.settings(), settings)
	owner.awaitShowing("garden", "schedule")
	left := d.card()["settings.json"]

	owner.goBack(d)
	checkSettings(t, "after going back", owner.settings(), withoutNewSettings(withoutTheGarden(settings)))
	owner.awaitShowing("planets", "chosen")
	owner.change(map[string]any{"layout": "planets"})
	if d.card()["settings.json"] != left {
		t.Error("going back, and picking the planets that show anyway, has rewritten settings.json")
	}
	d.checkBelongings("after going back", owner, had, gardenComplaints...)

	owner.install(d, release.ID)
	d.awaitKept(release.ID)
	checkSettings(t, "after coming forward again", owner.settings(), settings)
	owner.awaitShowing("garden", "schedule")
	owner.checkBooks("after coming forward again", told)
	d.checkBelongings("after coming forward again", owner, had, gardenComplaints...)

	owner.change(map[string]any{"power": "off"})
	awaitThat(t, "the moment of switching off", func() bool { return owner.settings()["switched_off_at"] != nil })
	// As if that had been two days ago, so that the schedule has changed since when the previous version starts
	settings["switched_off_at"] = time.Now().UTC().AddDate(0, 0, -2).Format(time.RFC3339)
	owner.change(map[string]any{"switched_off_at": settings["switched_off_at"]})

	owner.goBack(d)
	// The settings to compare with were taken while the power was on, which it is again
	awaitThat(t, "the previous version to save by itself", func() bool { return d.settingsOnCard()["power"] == "on" })
	settings = withoutTheGarden(settings)
	checkSettings(t, "on the card after the previous version saved by itself", d.settingsOnCard(), settings)
	owner.awaitShowing("planets", "chosen")
	d.checkBelongings("after going back a second time", owner, had, slices.Repeat(gardenComplaints, 2)...)
}

// Proves that a failed upgrade costs the owner nothing that the previous version knows, not even what they changed
// during it: this release's real app runs, but its panel never answers, so its updater gives it up and the previous
// version comes back and says why. It leaves the settings as they are, and the books that were added meanwhile.
//
// An owner who chose the garden during the trial gets the planets. The first change that the previous version saves,
// here the brightness, writes that into the file: the planets as the screen, and a schedule without the garden's times.
// The next good release therefore comes up with the planets and that schedule. The books, the target and the widgets of
// the books in the corners are all there again.
func TestAFailedUpgradeRollsBackToThePreviousVersionAndLosesOnlyTheChoiceOfTheGarden(t *testing.T) {
	t.Parallel()
	programs := upgradePrograms(t)
	d, owner, had := newOwnedDevice(t, programs)

	unhealthy := d.publish(registrytest.OCIIndex, deadPanel(t, programs))
	owner.install(d, unhealthy.ID)
	d.awaitUpdater("the new release on trial", 60*time.Second, func(status updaterStatus) bool {
		return status.runs(unhealthy.ID, "pending") && status.Phase == "confirming"
	})
	awaitThat(t, "the new release's app", func() bool {
		var health appHealth
		return fetch(d.appURL+"/healthz", &health) && health.Version == built.version
	})

	settings := maps.Clone(had.settings)
	maps.Copy(settings, newSettings)
	told := owner.keepBooks(d, had)
	settings = owner.chooseTheGarden(settings)
	checkSettings(t, "during the trial", owner.settings(), settings)
	left := d.card()["settings.json"]

	d.awaitUpdater("the unhealthy release rolled back", confirmDeadline+60*time.Second,
		func(status updaterStatus) bool {
			return status.ended("rolled_back") && status.runs("factory", "factory") && status.Phase == "idle"
		})
	d.awaitHealthyApp(previousVersion)
	var dashboard struct {
		Updater struct{ Status updaterStatus }
	}
	owner.read("/api/status", &dashboard)
	if result := dashboard.Updater.Status.LastResult; result == nil ||
		!strings.Contains(result.Reason, "the app was not ready") {
		t.Errorf("the dashboard is told %+v about the rollback, want that the app was not ready", result)
	}
	checkSettings(t, "after the rollback", owner.settings(), withoutNewSettings(withoutTheGarden(settings)))
	owner.awaitShowing("planets", "chosen")
	if d.card()["settings.json"] != left {
		t.Error("the rollback alone has rewritten settings.json")
	}
	d.checkBelongings("after the rollback", owner, had, gardenComplaints...)

	owner.change(map[string]any{"brightness": 50.0})
	settings = withoutTheGarden(settings)
	settings["brightness"] = 50.0
	// It was noted for the time off that ended during the trial, and any change after that clears it
	settings["switched_off_at"] = nil
	checkSettings(t, "on the card after a change by the previous version", d.settingsOnCard(), settings)

	good := d.publish(registrytest.OCIIndex, programs.release(t, nil))
	owner.install(d, good.ID)
	d.awaitKept(good.ID)
	checkSettings(t, "after the second upgrade", owner.settings(), settings)
	owner.awaitShowing("planets", "chosen")
	owner.checkBooks("after the second upgrade", told)
	d.checkBelongings("after the second upgrade", owner, had, gardenComplaints...)
}
