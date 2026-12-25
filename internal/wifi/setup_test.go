package wifi

import (
	"bytes"
	"context"
	"errors"
	"log"
	"math"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"
)

const (
	// joinQR stands for the code for joining the hotspot, whose password is another in every test
	joinQR = "the hotspot"
	// letters stands for that password written out
	letters = "the password in letters"
	setupQR = "http://10.42.0.1"
	ownQR   = "http://192.168.1.20"
)

var homeWiFi = Credentials{SSID: "Home: Net", Password: "rightpassword"}

// bench is a device whose clock only moves when a test sleeps.
type bench struct {
	*testing.T
	*Setup
	fake   *Fake
	data   string
	logged *bytes.Buffer
}

// run starts a device over the fake, inside a bubble of fake time, and stops it after the test.
func run(t *testing.T, fake *Fake, test func(device *bench)) {
	runIn(t, t.TempDir(), fake, test)
}

func runIn(t *testing.T, data string, fake *Fake, test func(device *bench)) {
	runLate(t, data, fake, 0, test)
}

// runLate is runIn for an app that is started that long after the device was powered on.
func runLate(t *testing.T, data string, fake *Fake, uptime time.Duration, test func(device *bench)) {
	synctest.Test(t, func(t *testing.T) {
		logged := &bytes.Buffer{}
		device := &bench{T: t, fake: fake, data: data, logged: logged}
		device.Setup = New(fake, 80, data, time.Now().Add(-uptime), log.New(logged, "", 0))

		ctx, stop := context.WithCancel(t.Context())
		finished := make(chan struct{})
		go func() {
			device.Setup.Run(ctx)
			close(finished)
		}()
		test(device)
		stop()
		<-finished
	})
}

// wait lets time pass and everything that is due in it happen.
func (device *bench) wait(duration time.Duration) {
	time.Sleep(duration)
	synctest.Wait()
}

// shown names what the panel shows for somebody who is setting the device up, "" for nothing.
func (device *bench) shown() string {
	device.Helper()
	notice := device.Status().Notice
	device.fake.mutex.Lock()
	defer device.fake.mutex.Unlock()
	switch {
	case notice.Password != "":
		if notice.Password != device.fake.password || notice.HotspotName != DefaultHotspotName ||
			notice.PageAddress != "10.42.0.1" || notice.QRText != "" {
			device.Fatalf("the letters are %+v, want the hotspot's password, name and address alone", notice)
		}
		return letters
	case notice.QRText == "WIFI:T:WPA;S:celestial-melody-setup;P:"+device.fake.password+";;":
		return joinQR
	case notice.Message != "":
		return notice.Message
	}
	return notice.QRText
}

func (device *bench) expect(state State, shown string) {
	device.Helper()
	synctest.Wait()
	if status, got := device.Status(), device.shown(); status.Setup != state || got != shown {
		device.Fatalf("setup %q showing %q, want %q showing %q\ncalls: %v\nlog: %s",
			status.Setup, got, state, shown, device.fake.asked(), device.logged)
	}
}

// expectTurns checks that these take turns from now on, each for as long as it should.
func (device *bench) expectTurns(shown ...string) {
	device.Helper()
	for _, name := range shown {
		length := codeLength
		if name == letters {
			length = lettersLength
		}
		device.expect(SetupNeeded, name)
		device.wait(length - time.Second)
		device.expect(SetupNeeded, name)
		device.wait(time.Second)
	}
}

// noPIN is for the tests that are not about what happens once the network has been joined.
func noPIN() {}

// phoneJoins has a phone join the hotspot, which the display notices at its next look.
func (device *bench) phoneJoins() {
	device.arrange(func(fake *Fake) { fake.phones++ })
	device.wait(pollInterval)
}

func (device *bench) arrange(change func(fake *Fake)) {
	device.fake.mutex.Lock()
	defer device.fake.mutex.Unlock()
	change(device.fake)
}

func (fake *Fake) asked() []string {
	fake.mutex.Lock()
	defer fake.mutex.Unlock()
	return slices.Clone(fake.calls)
}

func (fake *Fake) count(call string) int {
	count := 0
	for _, asked := range fake.asked() {
		if asked == call {
			count++
		}
	}
	return count
}

// absent is a device with a saved network that is out of reach.
func absent() *Fake {
	fake := NewFake("Home")
	fake.address, fake.name, fake.outOfReach = netip.Addr{}, "", true
	return fake
}

func TestAFreshDeviceIsSetUpFromItsHotspot(t *testing.T) {
	run(t, NewFake(""), func(device *bench) {
		device.wait(time.Second)
		device.expect(SetupNeeded, joinQR)
		if device.Status().Starting {
			t.Error("still starting while the hotspot is on")
		}

		if err := device.Submit(homeWiFi, noPIN); err != nil {
			t.Fatal(err)
		}
		// The setup page's code would lead nowhere once the hotspot is off
		device.expect(SetupJoining, joiningMessage)
		if device.fake.count("stop hotspot") != 0 {
			t.Error("the hotspot went before the answer could reach the phone")
		}

		device.wait(10 * time.Second)
		device.expect(SetupDone, ownQR)
		status := device.Status()
		if !status.Online || status.Name != homeWiFi.SSID || status.SignalDBm != -55 || status.DetailsWrong {
			t.Errorf("status = %+v, want to be online on the home Wi-Fi", status)
		}

		device.DashboardOpened()
		device.expect(SetupDone, "")
	})
}

func TestASavedNetworkIsJoinedWithoutAnyHotspot(t *testing.T) {
	fake := absent()
	run(t, fake, func(device *bench) {
		device.wait(time.Minute)
		device.expect(SetupDone, "")
		if status := device.Status(); status.Online || status.Starting {
			t.Errorf("status = %+v, want the display to run without a network", status)
		}

		fake.Connect("Home")
		device.wait(5 * time.Second)
		device.expect(SetupDone, ownQR)
		if fake.count("hotspot") != 0 {
			t.Error("the hotspot was started")
		}
	})
}

func TestADeviceThatIsAlreadyOnlineRunsNothingButTheNameLookup(t *testing.T) {
	fake := NewFake("Home")
	run(t, fake, func(device *bench) {
		device.wait(24 * time.Hour)
		if calls := fake.asked(); !slices.Equal(calls, []string{"name"}) {
			t.Errorf("a day online asked NetworkManager for %v, want the name once", calls)
		}
	})
}

func TestAnAbsentSavedNetworkBringsTheHotspotAfterFiveMinutesAndIsNeverForgotten(t *testing.T) {
	fake := absent()
	run(t, fake, func(device *bench) {
		device.wait(5*time.Minute - time.Second)
		device.expect(SetupDone, "")
		device.wait(3 * time.Second)
		device.expect(SetupNeeded, joinQR)

		device.wait(time.Hour)
		if state := device.Status().Setup; state != SetupNeeded {
			t.Errorf("setup is %q after an hour", state)
		}
		if retries := fake.count("join saved"); retries < 9 || retries > 12 {
			t.Errorf("%d retries in an hour, want one about every five minutes", retries)
		}
		saved, _ := fake.SavedNetworks(t.Context())
		if !slices.Equal(saved, []string{"Home"}) || fake.count("forget") != 0 {
			t.Errorf("saved networks = %v after an hour out of reach", saved)
		}

		// The router is back, and the next retry finds it
		device.arrange(func(fake *Fake) { fake.outOfReach = false })
		device.wait(6 * time.Minute)
		device.expect(SetupDone, ownQR)
	})
}

func TestARetryTakesTheHotspotDownForAbout45Seconds(t *testing.T) {
	fake := absent()
	run(t, fake, func(device *bench) {
		for fake.count("stop hotspot") == 0 {
			device.wait(time.Second)
		}
		began := time.Now()
		if err := device.Submit(homeWiFi, noPIN); !errors.Is(err, ErrNotWaiting) {
			t.Errorf("Submit during a retry = %v, want ErrNotWaiting", err)
		}
		for fake.count("hotspot") == 1 {
			device.wait(time.Second)
		}
		if lasted := time.Since(began); lasted < 40*time.Second || lasted > 50*time.Second {
			t.Errorf("the hotspot was away for %v", lasted)
		}
	})
}

func TestNetworkManagerJoiningByItselfDuringARetryCounts(t *testing.T) {
	fake := absent()
	run(t, fake, func(device *bench) {
		for fake.count("stop hotspot") == 0 {
			device.wait(time.Second)
		}
		device.wait(20 * time.Second)
		fake.Connect("Home")
		device.wait(3 * time.Second)
		device.expect(SetupDone, ownQR)
	})
}

func TestAPhoneInTheMiddleOfSetupKeepsTheHotspotButNotForEver(t *testing.T) {
	fake := absent()
	run(t, fake, func(device *bench) {
		device.wait(5*time.Minute + 5*time.Second)
		for range 14 {
			device.PhoneSeen()
			device.wait(time.Minute)
		}
		if fake.count("stop hotspot") != 0 {
			t.Fatal("a retry interrupted the phone")
		}

		// The router is back, and the page stays open and goes on asking
		device.arrange(func(fake *Fake) { fake.outOfReach = false })
		for range 2 {
			device.PhoneSeen()
			device.wait(time.Minute)
		}
		device.expect(SetupDone, ownQR)
	})
}

func TestAPhoneThatHasLeftHoldsUpNoRetry(t *testing.T) {
	fake := absent()
	run(t, fake, func(device *bench) {
		device.wait(5*time.Minute + 5*time.Second)
		device.PhoneSeen()
		device.wait(4 * time.Minute)
		if fake.count("stop hotspot") != 0 {
			t.Error("a retry interrupted the phone")
		}
		device.wait(2 * time.Minute)
		if fake.count("stop hotspot") != 1 {
			t.Error("no retry after the phone had gone")
		}
	})
}

func TestTheWaysInTakeTurnsAndTheSetupPageJoinsThemOnceAPhoneHas(t *testing.T) {
	run(t, NewFake(""), func(device *bench) {
		synctest.Wait()
		for range 50 {
			device.expectTurns(joinQR, letters)
		}
		if starts := device.fake.count("hotspot"); starts != 1 {
			t.Errorf("the hotspot was started %d times, which throws off the phones on it", starts)
		}
		device.phoneJoins()
		// At once, and then in turns for as long as it takes, since another phone may have yet to join
		for range 50 {
			device.expectTurns(setupQR, joinQR, letters)
		}
		device.wait(codeLength)
		device.expect(SetupNeeded, joinQR)
		device.phoneJoins()
		device.expect(SetupNeeded, setupQR)
	})
}

func TestADisplayThatWasSetUpShowsTheWaysInOnlyNowAndThen(t *testing.T) {
	fake := absent()
	run(t, fake, func(device *bench) {
		device.wait(5*time.Minute + time.Second)
		seen, turns := map[string]int{}, 0
		wasShown := ""
		for range 60 * 60 {
			shown := device.shown()
			seen[shown]++
			if shown == joinQR && wasShown == "" {
				turns++
			}
			if shown == letters && wasShown == "" {
				t.Error("the letters came without the code before them")
			}
			wasShown = shown
			device.wait(time.Second)
		}
		// Once in each run of the hotspot, which lasts five minutes and is then away for 45 seconds
		if turns < 10 || turns > 11 {
			t.Errorf("in an hour the ways in came up %d times", turns)
		}
		codes, spelled := seen[joinQR]/turns, seen[letters]/turns
		if codes < 18 || codes > 21 || spelled < 42 || spelled > 46 {
			t.Errorf("each time the code was up for %d seconds and the letters for %d", codes, spelled)
		}
	})
}

func TestADisplayThatWasSetUpKeepsTheCodesUpWhileAPhoneIsAtIt(t *testing.T) {
	fake := absent()
	run(t, fake, func(device *bench) {
		device.wait(5*time.Minute + 6*time.Second)
		device.expect(SetupNeeded, joinQR)
		device.phoneJoins()
		for range 3 {
			device.expectTurns(setupQR, joinQR, letters)
		}
	})
}

// A phone that remembers the hotspot joins it every time it comes back, and nobody is at it.
func TestAPhoneThatJoinsByItselfLeavesTheUsualPicturesToALitDisplay(t *testing.T) {
	for _, test := range []struct {
		name     string
		fake     *Fake
		usesPage bool
		// most is how many of every hundred seconds the codes may be up, and least how many they must
		least, most int
	}{
		{"set up before", absent(), false, 20, 40},
		{"set up before, with the page in use", absent(), true, 85, 100},
		{"never set up", NewFake(""), false, 100, 100},
	} {
		t.Run(test.name, func(t *testing.T) {
			runLate(t, t.TempDir(), test.fake, joinedPhonePatience, func(device *bench) {
				device.wait(savedNetworkPatience + pollInterval)
				const seconds = 3 * 60 * 60
				starts, up, shown := 0, 0, 0
				for range seconds {
					if now := device.fake.count("hotspot"); now != starts {
						starts, up = now, 0
					}
					if up++; up == 15 {
						device.arrange(func(fake *Fake) { fake.phones++ })
					}
					if test.usesPage {
						device.PhoneSeen()
					}
					if device.shown() != "" {
						shown++
					}
					device.wait(time.Second)
				}
				if share := 100 * shown / seconds; share < test.least || share > test.most {
					t.Errorf("the codes are up for %d%% of the time, want %d to %d", share, test.least, test.most)
				}
			})
		})
	}
}

func TestAPhoneThatScansTheCodeLateStillGetsTheSetupPagesCodeNext(t *testing.T) {
	runLate(t, t.TempDir(), absent(), 8*time.Hour, func(device *bench) {
		device.wait(savedNetworkPatience + 6*time.Second)
		device.expect(SetupNeeded, joinQR)
		device.phoneJoins()
		device.expectTurns(setupQR, joinQR, letters)
		device.expect(SetupNeeded, "")
	})
}

func TestNoCodeIsShownWhileTheHotspotIsAway(t *testing.T) {
	fake := absent()
	run(t, fake, func(device *bench) {
		device.wait(5*time.Minute + 5*time.Second)
		// The codes would stay up for the phone that is there, if the retry were not overdue
		for fake.count("stop hotspot") == 0 {
			device.PhoneSeen()
			device.wait(time.Second)
		}
		device.expect(SetupNeeded, "")
	})
}

func TestTheHotspotsPasswordIsRandomAndKept(t *testing.T) {
	directory := t.TempDir()
	logged := &bytes.Buffer{}
	logger := log.New(logged, "", 0)
	path := filepath.Join(directory, hotspotPasswordFile)

	first := loadHotspotPassword(directory, logger)
	if bits := PasswordLength * math.Log2(float64(len(PasswordLetters))); bits < 59 {
		t.Errorf("the password has %.1f bits, want 59", bits)
	}
	if !madePassword.MatchString(first) || loadHotspotPassword(directory, logger) != first {
		t.Errorf("the password %q is not one of ours, or another at the second start", first)
	}
	if information, err := os.Stat(path); err != nil || information.Mode().Perm() != 0o600 {
		t.Errorf("the file has the mode %v (%v), want 0600", information.Mode(), err)
	}
	if other := loadHotspotPassword(t.TempDir(), logger); other == first {
		t.Error("two devices have the same password")
	}
	if logged.Len() > 0 {
		t.Errorf("logged %q", logged)
	}

	for _, damaged := range []string{"", "password", first[:15], first + "\n", strings.ToLower(first)} {
		if err := os.WriteFile(path, []byte(damaged), 0o600); err != nil {
			t.Fatal(err)
		}
		if made := loadHotspotPassword(directory, logger); made == damaged || !madePassword.MatchString(made) {
			t.Errorf("a file with %q gave the password %q", damaged, made)
		}
	}
	missing := filepath.Join(directory, "missing")
	if made := loadHotspotPassword(missing, logger); !madePassword.MatchString(made) || logged.Len() == 0 {
		t.Errorf("without a card the password is %q, logged %q", made, logged)
	}
	if strings.Contains(logged.String(), first) {
		t.Error("the password is in the log")
	}
}

func TestTheNewPINCountsOnlyOnceTheNetworkIsJoined(t *testing.T) {
	run(t, NewFake(""), func(device *bench) {
		saved := 0
		save := func() {
			saved++
			if device.Status().Setup != SetupJoining {
				t.Error("setup was over before the PIN was saved")
			}
		}
		device.wait(time.Second)
		if err := device.Submit(Credentials{SSID: "Home", Password: "wrong"}, save); err != nil {
			t.Fatal(err)
		}
		device.wait(10 * time.Second)
		if saved != 0 {
			t.Error("the PIN was saved with details that did not work")
		}
		if err := device.Submit(homeWiFi, save); err != nil {
			t.Fatal(err)
		}
		device.wait(10 * time.Second)
		if saved != 1 {
			t.Errorf("the PIN was saved %d times", saved)
		}
	})
}

func TestSetupIsUnderWayFromTheMomentAResetIsAskedFor(t *testing.T) {
	run(t, NewFake("Home"), func(device *bench) {
		device.wait(time.Second)
		if device.IsUnderWay() {
			t.Error("setup is under way at home")
		}
		device.PhoneSeen()
		device.Reset()
		for range 10 {
			if !device.IsUnderWay() {
				t.Fatal("setup is not under way after a reset")
			}
			device.wait(500 * time.Millisecond)
		}
		// The phone that asked for it was on the home Wi-Fi, so it is not on the hotspot
		device.expect(SetupNeeded, joinQR)
	})
}

func TestWrongDetailsBringTheHotspotBackAndSaySo(t *testing.T) {
	fake := NewFake("")
	run(t, fake, func(device *bench) {
		device.wait(time.Second)
		if err := device.Submit(Credentials{SSID: "Home", Password: "wrong"}, noPIN); err != nil {
			t.Fatal(err)
		}
		// The hotspot is not back at once
		device.arrange(func(fake *Fake) { fake.failing["hotspot"] = errors.New("busy") })
		for !device.Status().DetailsWrong {
			device.expect(SetupJoining, joiningMessage)
			device.wait(time.Second)
		}
		device.wait(10 * time.Second)
		device.expect(SetupJoining, notJoinedMessage)
		device.arrange(func(fake *Fake) { delete(fake.failing, "hotspot") })
		device.wait(20 * time.Second)
		device.expect(SetupNeeded, joinQR)
		if !device.Status().DetailsWrong || fake.count("hotspot") != 3 {
			t.Fatalf("status = %+v, want the hotspot back and the details called wrong", device.Status())
		}
		if strings.Contains(device.logged.String(), `"wrong"`) {
			t.Error("the password is in the log")
		}

		if err := device.Submit(homeWiFi, noPIN); err != nil {
			t.Fatal(err)
		}
		if device.Status().DetailsWrong {
			t.Error("new details are called wrong before they were tried")
		}
		device.wait(10 * time.Second)
		device.expect(SetupDone, ownQR)
	})
}

func TestWrongDetailsLeaveTheSavedNetworkToTheNextRetry(t *testing.T) {
	fake := absent()
	run(t, fake, func(device *bench) {
		device.wait(5*time.Minute + 5*time.Second)
		if err := device.Submit(Credentials{SSID: "Other", Password: "wrong"}, noPIN); err != nil {
			t.Fatal(err)
		}
		device.wait(10 * time.Second)
		device.arrange(func(fake *Fake) { fake.outOfReach = false })
		device.wait(6 * time.Minute)
		device.expect(SetupDone, ownQR)
		if status := device.Status(); status.Name != "Home" || status.DetailsWrong {
			t.Errorf("status = %+v, want the saved network and nothing called wrong", status)
		}
	})
}

func TestDetailsAreRefusedUnlessTheHotspotWaitsForThem(t *testing.T) {
	run(t, NewFake("Home"), func(device *bench) {
		device.wait(time.Second)
		if err := device.Submit(homeWiFi, noPIN); !errors.Is(err, ErrNotWaiting) {
			t.Errorf("Submit on a device that is set up = %v", err)
		}
	})
	run(t, NewFake(""), func(device *bench) {
		device.wait(time.Second)
		if err := device.Submit(Credentials{SSID: "Home"}, noPIN); err == nil || errors.Is(err, ErrNotWaiting) {
			t.Errorf("Submit without a password = %v", err)
		}
		device.expect(SetupNeeded, joinQR)
		if err := device.Submit(homeWiFi, noPIN); err != nil {
			t.Fatal(err)
		}
		if err := device.Submit(homeWiFi, noPIN); !errors.Is(err, ErrNotWaiting) {
			t.Errorf("a second Submit = %v, want ErrNotWaiting", err)
		}
	})
}

func TestAResetForgetsTheNetworkAndStartsSetupAgain(t *testing.T) {
	fake := NewFake("Home")
	run(t, fake, func(device *bench) {
		device.wait(time.Second)
		device.DashboardOpened()
		device.Reset()
		device.Reset()
		synctest.Wait()
		if fake.count("forget") != 0 {
			t.Error("the network went before the answer could reach the phone")
		}

		device.wait(5 * time.Second)
		device.expect(SetupNeeded, joinQR)
		if status := device.Status(); status.Online || status.Name != "" || status.Address != "" {
			t.Errorf("status = %+v, want nothing left of the old network", status)
		}
		device.wait(time.Hour)
		if fake.count("join saved") != 0 {
			t.Error("a forgotten network was tried")
		}

		if err := device.Submit(homeWiFi, noPIN); err != nil {
			t.Fatal(err)
		}
		device.wait(10 * time.Second)
		device.expect(SetupDone, ownQR)
	})
}

func TestAResetGivesTheHotspotAnotherPassword(t *testing.T) {
	fake := NewFake("")
	run(t, fake, func(device *bench) {
		passwordAfter := func(what string) string {
			t.Helper()
			device.wait(10 * time.Second)
			device.expect(SetupNeeded, joinQR)
			kept, err := os.ReadFile(filepath.Join(device.data, hotspotPasswordFile))
			if err != nil || string(kept) != fake.password {
				t.Errorf("%s the card has another password than the hotspot (%v)", what, err)
			}
			return string(kept)
		}
		first := passwordAfter("at first")
		if err := device.Submit(homeWiFi, noPIN); err != nil {
			t.Fatal(err)
		}
		device.wait(10 * time.Second)
		device.Reset()
		second := passwordAfter("after a reset")
		// Asked for twice, the second reset finds the hotspot on
		device.Reset()
		third := passwordAfter("after a reset on the hotspot")
		if first == second || second == third {
			t.Error("a phone that has joined the hotspot before a reset can join it afterwards")
		}
	})
}

func TestAResetThatCannotForgetKeepsTryingAndNeverRejoins(t *testing.T) {
	fake := NewFake("Home")
	fake.failing["forget"] = errors.New("nmcli did not finish")
	run(t, fake, func(device *bench) {
		device.wait(time.Second)
		device.Reset()
		device.wait(30 * time.Second)
		device.expect(SetupNeeded, joinQR)

		device.wait(20 * time.Minute)
		if fake.count("join saved") != 0 {
			t.Error("the device went back to the network it was told to forget")
		}
		device.arrange(func(fake *Fake) { delete(fake.failing, "forget") })
		device.wait(6 * time.Minute)
		if saved, _ := fake.SavedNetworks(t.Context()); len(saved) != 0 {
			t.Errorf("%v is still saved", saved)
		}
	})
}

func TestADroppedConnectionIsLeftToNetworkManagerAtFirst(t *testing.T) {
	fake := NewFake("Home")
	run(t, fake, func(device *bench) {
		device.wait(time.Second)
		device.DashboardOpened()
		device.arrange(func(fake *Fake) { fake.address = netip.Addr{} })
		device.wait(9 * time.Minute)
		device.expect(SetupDone, "")
		if device.Status().Online || fake.count("join saved") != 0 {
			t.Error("want to be offline, and NetworkManager left alone")
		}

		fake.Connect("Home")
		device.wait(3 * time.Second)
		if status := device.Status(); !status.Online || status.Name != "Home" {
			t.Errorf("status = %+v, want to be back", status)
		}
	})
}

// After a router has refused the password NetworkManager does nothing more by itself, as the fake never does.
func TestANetworkThatHasBeenAwayForHoursIsJoinedAgain(t *testing.T) {
	fake := NewFake("Home")
	run(t, fake, func(device *bench) {
		device.wait(time.Second)
		device.DashboardOpened()
		device.arrange(func(fake *Fake) { fake.address, fake.outOfReach = netip.Addr{}, true })
		device.wait(3 * time.Hour)
		device.expect(SetupDone, "")
		if tries := fake.count("join saved"); tries < 30 || tries > 36 || fake.count("hotspot") != 0 {
			t.Errorf("%d tries in three hours, want one about every five minutes and no hotspot", tries)
		}

		device.arrange(func(fake *Fake) { fake.outOfReach = false })
		device.wait(6 * time.Minute)
		if status := device.Status(); !status.Online || status.Name != "Home" {
			t.Errorf("status = %+v, want to be back", status)
		}
	})
}

func TestTheOwnPageQRStaysAwayOnceTheDashboardWasOpened(t *testing.T) {
	data := t.TempDir()
	runIn(t, data, NewFake("Home"), func(device *bench) {
		device.wait(time.Second)
		device.expect(SetupDone, ownQR)
	})
	runIn(t, data, NewFake("Home"), func(device *bench) {
		device.DashboardOpened() // before the device is online, so not by a phone on the home Wi-Fi
		device.wait(time.Second)
		device.expect(SetupDone, ownQR)
		device.DashboardOpened()
	})
	runIn(t, data, NewFake("Home"), func(device *bench) {
		device.wait(time.Second)
		device.expect(SetupDone, "")
	})
}

func TestSettingUpAgainBringsTheOwnPageQRBack(t *testing.T) {
	data := t.TempDir()
	if err := os.WriteFile(filepath.Join(data, openedFile), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	runIn(t, data, absent(), func(device *bench) {
		device.wait(6 * time.Minute)
		if err := device.Submit(homeWiFi, noPIN); err != nil {
			t.Fatal(err)
		}
		device.wait(10 * time.Second)
		device.expect(SetupDone, ownQR)
	})
}

func TestAReadOnlyCardStillLetsTheDashboardTakeOver(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	runIn(t, missing, NewFake("Home"), func(device *bench) {
		device.wait(time.Second)
		device.DashboardOpened()
		device.expect(SetupDone, "")
		if device.logged.Len() == 0 {
			t.Error("nothing was logged about it")
		}
	})
}

func TestADeviceWaitsForNetworkManagerAndMeanwhileRuns(t *testing.T) {
	fake := NewFake("")
	fake.notRunning = true
	run(t, fake, func(device *bench) {
		device.wait(30 * time.Second)
		if !device.Status().Starting {
			t.Error("the display gave up on NetworkManager after half a minute")
		}
		device.wait(time.Minute)
		device.expect(SetupDone, "")
		if device.Status().Starting || len(fake.asked()) != 0 {
			t.Error("want the display to go on, and to ask nothing of a NetworkManager that is not there")
		}

		device.arrange(func(fake *Fake) { fake.notRunning = false })
		device.wait(5 * time.Second)
		device.expect(SetupNeeded, joinQR)
	})
}

func TestARestartInTheMiddleOfSetupGoesStraightBackToIt(t *testing.T) {
	fake := absent()
	fake.address = HotspotAddress
	run(t, fake, func(device *bench) {
		device.wait(time.Second)
		device.expect(SetupNeeded, joinQR)
	})
}

func TestAHotspotThatDisappearsIsStartedAgain(t *testing.T) {
	fake := NewFake("")
	run(t, fake, func(device *bench) {
		device.wait(time.Second)
		device.arrange(func(fake *Fake) { fake.address = netip.Addr{} })
		device.wait(30 * time.Second)
		if !fake.Link().isHotspot() {
			t.Error("the hotspot is still gone")
		}
	})
}

func TestAFailingNetworkManagerNeverEndsSetup(t *testing.T) {
	broken := errors.New("nmcli did not finish: context deadline exceeded")

	t.Run("the list of saved networks", func(t *testing.T) {
		fake := absent()
		fake.failing["saved"] = broken
		run(t, fake, func(device *bench) {
			device.wait(4 * time.Minute)
			device.expect(SetupDone, "") // a saved network is assumed, and given its five minutes
			device.wait(2 * time.Minute)
			if state := device.Status().Setup; state != SetupNeeded {
				t.Errorf("setup is %q", state)
			}
			device.wait(20 * time.Minute)
			if fake.count("stop hotspot") != 0 {
				t.Error("the hotspot went although there was nothing to try")
			}
		})
	})
	t.Run("the hotspot", func(t *testing.T) {
		fake := NewFake("")
		fake.failing["hotspot"] = broken
		run(t, fake, func(device *bench) {
			device.wait(time.Hour)
			device.expect(SetupDone, "") // there is no hotspot to send anybody to
			if starts := fake.count("hotspot"); device.Status().Starting || starts < 100 || starts > 200 {
				t.Errorf("%d attempts in an hour, starting %v", starts, device.Status().Starting)
			}
			device.arrange(func(fake *Fake) { delete(fake.failing, "hotspot") })
			device.wait(30 * time.Second)
			device.expect(SetupNeeded, joinQR)
		})
	})
	t.Run("stopping the hotspot", func(t *testing.T) {
		fake := NewFake("")
		fake.failing["stop hotspot"] = broken
		run(t, fake, func(device *bench) {
			device.wait(time.Second)
			if err := device.Submit(homeWiFi, noPIN); err != nil {
				t.Fatal(err)
			}
			device.wait(10 * time.Second)
			device.expect(SetupDone, ownQR) // joining takes the radio from the hotspot anyway
		})
	})
	t.Run("joining", func(t *testing.T) {
		fake := NewFake("")
		fake.failing["join"] = broken
		run(t, fake, func(device *bench) {
			device.wait(time.Second)
			if err := device.Submit(homeWiFi, noPIN); err != nil {
				t.Fatal(err)
			}
			device.wait(10 * time.Second)
			device.expect(SetupNeeded, joinQR)
			if !device.Status().DetailsWrong {
				t.Error("the phone's owner is not told that it did not work")
			}
		})
	})
	t.Run("the network's name", func(t *testing.T) {
		fake := NewFake("Home")
		fake.failing["name"] = broken
		run(t, fake, func(device *bench) {
			device.wait(10 * time.Minute)
			if asked := fake.count("name"); asked < 9 || asked > 11 {
				t.Errorf("asked for the name %d times in ten minutes, want once a minute", asked)
			}
			if !device.Status().Online {
				t.Error("a missing name took the device offline")
			}
		})
	})
}

func TestTheQRCodeCarriesAPortOnlyWhenItIsNot80(t *testing.T) {
	setup := New(NewFake("Home"), 8080, t.TempDir(), time.Now(), log.New(&bytes.Buffer{}, "", 0))
	for current, want := range map[state]string{
		{Status: Status{Setup: SetupNeeded}, password: "ABGJLMNPSTWYZABG", phones: 1, codesSince: time.Now()}: "http://10.42.0.1:8080",
		{Status: Status{Setup: SetupDone, Online: true, Address: "192.168.1.20"}}:                             "http://192.168.1.20:8080",
		{Status: Status{Setup: SetupDone}}: "",
	} {
		if got := setup.notice(&current).QRText; got != want {
			t.Errorf("%+v: %q, want %q", current, got, want)
		}
	}
}
