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
	previousVersion = "0.4.0"
	previousSource  = "../../build/previous"

	ownersPIN = "2468"
)

// The settings that the previous version does not know, as they are on a device that has just been updated.
var newSettings = map[string]any{
	"planets.christmas_countdown":        "none",
	"special_days.christmas_decorations": true,
	"special_days.birthday_decorations":  true,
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

	zone, err := time.LoadLocation("Australia/Melbourne")
	if err != nil {
		p.t.Fatal(err)
	}
	// Hours away, because every change of the schedule ends what was chosen by hand
	in := func(hours time.Duration) string { return time.Now().In(zone).Add(hours * time.Hour).Format("15:04") }
	p.change(map[string]any{
		"brightness":              35,
		"layout":                  "photos",
		"power":                   "off",
		"planets.orbits":          false,
		"planets.trails":          true,
		"planets.corners":         []string{"high-low", "sunrise", "sunset", "none"},
		"photos.overlay":          "clock-weather",
		"photos.interval_seconds": 45,
		"photos.order":            "shuffled",
		"photos.transition":       "fade",
		"photos.info_every":       3,
		"clock.twenty_four_hour":  true,
		"weather.place": map[string]any{
			"name": "Melbourne", "region": "Victoria", "country": "Australia",
			"latitude": -37.814, "longitude": 144.96332, "timezone": zone.String(),
		},
		"weather.units":    "fahrenheit",
		"music.takes_over": false,
		"schedule.enabled": true,
		"schedule.entries": []map[string]string{
			{"from": in(8), "to": in(9), "show": "off"}, {"from": in(10), "to": in(11), "show": "weather"},
		},
		"special_days.birthday":    "1990-02-28",
		"special_days.anniversary": "2015-06-20",
		"special_days.valentines":  false,
		"special_days.new_year":    false,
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
// session from before the update has to be good, and on the card.
func (d *device) checkBelongings(where string, owner *phone, had belongings) {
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

	// What the app says at its start about a file, or a part of one, that it cannot use
	for line := range strings.Lines(d.log.String()) {
		for _, complaint := range []string{"stored ", "unusable", "aside", "damaged", "recovered", "cannot be saved"} {
			if strings.HasPrefix(line, "[app, ") && strings.Contains(line, complaint) {
				d.t.Errorf("%s: the app complained about the card: %s", where, line)
			}
		}
	}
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

// Proves the ordinary upgrade of a device in the field: the previous version's own app, updater and selector take in
// this release, asked by the dashboard's buttons behind the PIN, and keep it after its healthy minute, although the
// owner had switched the display off and the internet is gone. Every setting is as it was and the new ones have
// their defaults; the PIN, the albums, the photos, the Spotify login and the stored forecast are there; and no file
// on the card has changed at all.
//
// It then proves the way back by hand: the previous version finds the settings as this one left them, everything else
// untouched, and leaves the settings it does not know in the file.
func TestUpgradingThePreviousVersionKeepsEverythingAndSoDoesGoingBackByHand(t *testing.T) {
	t.Parallel()
	programs := upgradePrograms(t)
	d, owner, had := newOwnedDevice(t, programs)

	release := d.publish(registrytest.OCIIndex, programs.release(t, nil))
	owner.install(d, release.ID)
	d.awaitKept(release.ID)

	settings := withEntriesAt(had.settings, 35.0)
	maps.Copy(settings, newSettings)
	checkSettings(t, "after the upgrade", owner.settings(), settings)
	d.checkBelongings("after the upgrade", owner, had)
	if d.card()["settings.json"] != had.card["settings.json"] {
		t.Error("the upgrade alone has rewritten settings.json")
	}

	chosen := map[string]any{
		"planets.christmas_countdown": "bottom-left", "special_days.christmas_decorations": false,
		"special_days.birthday_decorations": false, "brightness": 70.0, "power": "on",
	}
	owner.change(chosen)
	maps.Copy(settings, chosen)
	checkSettings(t, "after a change", owner.settings(), settings)

	owner.ask(http.MethodPost, "/api/update/revert", "{}")
	d.awaitUpdater("the previous version again", 60*time.Second, func(status updaterStatus) bool {
		return status.runs("factory", "factory") && status.Phase == "idle"
	})
	d.awaitHealthyApp(previousVersion)
	checkSettings(t, "on the card after going back", d.settingsOnCard(), settings)
	checkSettings(t, "after going back", owner.settings(), withoutNewSettings(settings))
	d.checkBelongings("after going back", owner, had)
}

func withoutNewSettings(settings map[string]any) map[string]any {
	known := withEntriesAt(settings, nil)
	for path := range newSettings {
		delete(known, path)
	}
	return known
}

// withEntriesAt returns the settings with that brightness in every entry of the schedule, or with nil as the previous
// version has them: without one.
func withEntriesAt(settings map[string]any, brightness any) map[string]any {
	changed := maps.Clone(settings)
	entries := []any{}
	for _, entry := range settings["schedule.entries"].([]any) {
		entry := maps.Clone(entry.(map[string]any))
		delete(entry, "brightness")
		if brightness != nil {
			entry["brightness"] = brightness
		}
		entries = append(entries, entry)
	}
	changed["schedule.entries"] = entries
	return changed
}

// Proves that a failed upgrade costs the owner nothing, not even what they changed during it: this release's real app
// runs, but its panel never answers, so its updater gives it up and the previous version comes back and says why. The
// settings changed meanwhile hold; the new ones among them stay in the file, also when the previous version saves a
// change of its own; and the next good release finds them there. Only the entries of the schedule, which that change
// saves whole, have their brightness afresh.
func TestAFailedUpgradeRollsBackToThePreviousVersionAndLosesNoChangeMadeMeanwhile(t *testing.T) {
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

	chosen := map[string]any{
		"planets.christmas_countdown": "top-right", "special_days.christmas_decorations": false,
		"special_days.birthday_decorations": false, "planets.orbits": true, "power": "on",
	}
	owner.change(chosen)
	settings := withEntriesAt(had.settings, 35.0)
	maps.Copy(settings, chosen)
	checkSettings(t, "during the trial", owner.settings(), settings)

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
	checkSettings(t, "on the card after the rollback", d.settingsOnCard(), settings)
	checkSettings(t, "after the rollback", owner.settings(), withoutNewSettings(settings))
	d.checkBelongings("after the rollback", owner, had)

	owner.change(map[string]any{"brightness": 50.0})
	settings["brightness"] = 50.0
	// It was noted for the time off that ended during the trial, and any change after that clears it
	settings["switched_off_at"] = nil
	// The entries are saved whole, so a change by the previous version loses what it does not know in them
	checkSettings(t, "on the card after a change by the previous version", d.settingsOnCard(),
		withEntriesAt(settings, nil))

	good := d.publish(registrytest.OCIIndex, programs.release(t, nil))
	owner.install(d, good.ID)
	d.awaitKept(good.ID)
	checkSettings(t, "after the second upgrade", owner.settings(), withEntriesAt(settings, 50.0))
	d.checkBelongings("after the second upgrade", owner, had)
}
