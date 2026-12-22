package wifi

import (
	"net/netip"
	"testing"
	"testing/synctest"
	"time"
)

// Whether what is shown for setup lights a display that is off, over every combination of what that depends on.
func TestWhenTheCodesLightADisplayThatIsOff(t *testing.T) {
	const (
		nobody = iota
		hasJoined
		usesPage
	)
	const early, late, lastJoin = offDisplayPatience - time.Second, offDisplayPatience, joinedPhonePatience
	hotspot := state{Status: Status{Setup: SetupNeeded}, password: "ABGJLMNPSTWYZABG"}
	joining := state{Status: Status{Setup: SetupJoining}}
	joined := state{Status: Status{Setup: SetupDone, Online: true, Address: "192.168.1.20"}}

	for _, test := range []struct {
		wasSetUp bool
		phone    int
		uptime   time.Duration
		want     bool
	}{
		{false, nobody, early, true},
		{false, nobody, lastJoin, true},
		{false, hasJoined, lastJoin, true},
		{false, usesPage, lastJoin, true},
		{true, nobody, early, true},
		{true, nobody, late, false},
		{true, hasJoined, early, true},
		{true, hasJoined, lastJoin - time.Second, true},
		{true, hasJoined, lastJoin, false},
		{true, usesPage, early, true},
		{true, usesPage, lastJoin, true},
	} {
		for name, current := range map[string]state{"hotspot": hotspot, "joining": joining, "joined": joined} {
			synctest.Test(t, func(t *testing.T) {
				setup := New(NewFake(""), 80, t.TempDir(), time.Now().Add(-test.uptime), nil)
				current.wasSetUp, current.codesSince = test.wasSetUp, time.Now()
				if test.phone >= hasJoined {
					current.phoneAt = time.Now()
				}
				if test.phone == usesPage {
					current.pageAt = time.Now()
				}
				shown := setup.notice(&current)
				if shown == (Notice{LightsOffDisplay: shown.LightsOffDisplay}) {
					t.Fatalf("%s: nothing is shown", name)
				}
				if shown.LightsOffDisplay != test.want {
					t.Errorf("%s, %+v: lights a display that is off: %t", name, test, shown.LightsOffDisplay)
				}
			})
		}
	}
}

// litOff reports whether a display that is off is lit now.
func (device *bench) litOff() bool { return device.Status().Notice.LightsOffDisplay }

func TestAnOffDisplayWithoutItsRouterIsLitForTheFirstHalfHourOnly(t *testing.T) {
	run(t, absent(), func(device *bench) {
		rounds, seconds, wasLit := 0, 0, false
		onDisplay := 0
		for second := range 12 * 60 * 60 {
			isLit := device.litOff()
			if isLit {
				seconds++
				if !wasLit {
					rounds++
				}
				// A round that begins in time is shown to its end
				if limit := offDisplayPatience + codeLength + lettersLength; time.Duration(second)*time.Second > limit {
					t.Fatalf("lit %d seconds after power on", second)
				}
			}
			if device.shown() != "" {
				onDisplay++
			}
			wasLit = isLit
			device.wait(time.Second)
		}
		if whole := int((codeLength + lettersLength) / time.Second); rounds != 5 || seconds < rounds*(whole-3) {
			t.Errorf("lit %d times for %d seconds together, want five whole rounds", rounds, seconds)
		}
		// A display that is on goes on showing them
		if onDisplay < 100*60 {
			t.Errorf("a display that is on showed them for %d seconds in twelve hours", onDisplay)
		}
	})
}

// The app starts again in the night, after a crash or an update, on a device that has long been powered.
func TestARestartOfTheAppGivesAnOffDisplayNoOtherHalfHour(t *testing.T) {
	runLate(t, t.TempDir(), absent(), 8*time.Hour, func(device *bench) {
		shown := false
		for range 60 * 60 {
			shown = shown || device.shown() != ""
			if device.litOff() {
				t.Fatal("an off display is lit")
			}
			device.wait(time.Second)
		}
		if !shown {
			t.Error("a display that is on shows no codes either")
		}
	})
}

// A phone that has been on the hotspot before keeps it among its networks, and joins it whenever it is there.
func TestAPhoneThatJoinsByItselfDoesNotLightAnOffDisplayAllNight(t *testing.T) {
	for _, uptime := range []time.Duration{0, 8 * time.Hour} {
		runLate(t, t.TempDir(), absent(), uptime, func(device *bench) {
			starts, up, joins := 0, 0, 0
			for second := range 12 * 60 * 60 {
				if now := device.fake.count("hotspot"); now != starts {
					starts, up = now, 0
				}
				if up++; up == 15 && device.fake.Link().isHotspot() {
					device.arrange(func(fake *Fake) { fake.phones++ })
					joins++
				}
				on := uptime + time.Duration(second)*time.Second
				if device.litOff() && on >= joinedPhonePatience {
					t.Fatalf("lit %v after power on", on)
				}
				device.wait(time.Second)
			}
			if joins < 50 {
				t.Errorf("the phone joined only %d times", joins)
			}
		})
	}
}

// The code that was scanned was the last one, and the next is not to be missing.
func TestAPhoneThatScansTheLastCodeOfAnOffDisplayStillGetsTheNext(t *testing.T) {
	runLate(t, t.TempDir(), absent(), 24*time.Minute+50*time.Second, func(device *bench) {
		device.wait(5*time.Minute + 15*time.Second)
		if !device.litOff() {
			t.Fatal("the last round does not light the display")
		}
		device.phoneJoins()
		device.expect(SetupNeeded, setupQR)
		for range int(codeLength / time.Second) {
			if !device.litOff() {
				t.Fatal("the setup page's code does not light the display")
			}
			device.wait(time.Second)
		}
		// It opens the page, and that is enough from here on
		for range 10 {
			device.PhoneSeen()
			device.wait(time.Minute)
			if !device.litOff() {
				t.Fatal("the codes went while the page was in use")
			}
		}
	})
}

func TestAPhoneInTheMiddleOfSetupKeepsTheCodesOfAnOffDisplay(t *testing.T) {
	// The hotspot comes 27 minutes after power on, for the app was started late
	runLate(t, t.TempDir(), absent(), 22*time.Minute, func(device *bench) {
		device.wait(5*time.Minute + 6*time.Second)
		device.phoneJoins()
		// The page asks for the session as long as it is open
		for range 8 {
			for range 60 {
				if !device.litOff() {
					t.Fatal("the codes went while a phone was at it")
				}
				device.wait(time.Second)
			}
			device.PhoneSeen()
		}
		if err := device.Submit(homeWiFi, noPIN); err != nil {
			t.Fatal(err)
		}
		for range 2 * 60 {
			if !device.litOff() {
				t.Fatal("the codes went before the last of them was scanned")
			}
			device.wait(time.Second)
		}
		device.expect(SetupDone, ownQR)

		// Nobody scans it after all
		device.wait(phonePatience)
		if device.litOff() {
			t.Error("the last code lights an off display for good")
		}
	})
}

func TestADisplayThatWasNeverSetUpShowsItsCodesUntilTheDashboardIsOpened(t *testing.T) {
	runLate(t, t.TempDir(), NewFake(""), 8*time.Hour, func(device *bench) {
		device.wait(time.Second)
		for range 3 * 60 {
			if !device.litOff() {
				t.Fatal("a stale setting hides the codes")
			}
			device.wait(time.Minute)
		}
		if err := device.Submit(homeWiFi, noPIN); err != nil {
			t.Fatal(err)
		}
		device.wait(time.Hour)
		device.expect(SetupDone, ownQR)
		if !device.litOff() {
			t.Error("a stale setting hides the last code")
		}
	})
}

func TestAResetOfADisplayThatIsOffShowsItsCodesForAsLongAsItTakes(t *testing.T) {
	runLate(t, t.TempDir(), NewFake("Home"), 8*time.Hour, func(device *bench) {
		device.wait(time.Second)
		if device.expect(SetupDone, ownQR); device.litOff() {
			t.Error("the code of a display that has long been at home lights it")
		}
		device.Reset()
		device.wait(time.Hour)
		if !device.litOff() {
			t.Error("the codes stay dark after a reset")
		}
	})
}

func TestARouterThatGoesWhileTheDisplayRunsBringsNoCodesAtAll(t *testing.T) {
	run(t, NewFake("Home"), func(device *bench) {
		device.wait(time.Second)
		device.DashboardOpened()
		// Every night, for a week
		for range 7 {
			device.arrange(func(fake *Fake) { fake.address, fake.outOfReach = netip.Addr{}, true })
			for range 8 * 60 {
				device.wait(time.Minute)
				device.expect(SetupDone, "")
			}
			device.arrange(func(fake *Fake) { fake.outOfReach = false })
			device.fake.Connect("Home")
			device.wait(16 * time.Hour)
		}
	})
}
