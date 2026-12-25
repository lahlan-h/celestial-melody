package pin

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"net/netip"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

var phone = netip.MustParseAddr("192.168.1.50")

// load returns a guard over the directory and what it logged while loading.
func load(directory string) (*Guard, string) {
	var logged bytes.Buffer
	return Load(directory, log.New(&logged, "", 0)), logged.String()
}

func loadWithPIN(t *testing.T, directory, saved string) (*Guard, string) {
	t.Helper()
	guard, _ := load(directory)
	session, err := guard.Change(phone, "", saved)
	if err != nil {
		t.Fatal(err)
	}
	return guard, session
}

func stored(t *testing.T, directory string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(directory, FileName))
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestWithNoPINEverythingIsOpen(t *testing.T) {
	guard, logged := load(t.TempDir())

	if guard.IsSet() || !guard.IsUnlocked("") || !guard.IsUnlocked("anything") {
		t.Error("a device without a PIN is locked")
	}
	if _, err := guard.Unlock(phone, "1234"); !errors.Is(err, ErrNotSet) {
		t.Errorf("Unlock = %v, want ErrNotSet", err)
	}
	if logged != "" {
		t.Errorf("logged %q about a file that was never there", logged)
	}
}

func TestOnlyTheRightPINUnlocks(t *testing.T) {
	guard, _ := loadWithPIN(t, t.TempDir(), "0420")

	for _, wrong := range []string{"0421", "", "420", "04200"} {
		if session, err := guard.Unlock(phone, wrong); !errors.Is(err, ErrWrongPIN) || session != "" {
			t.Errorf("Unlock(%q) = %q, %v, want ErrWrongPIN", wrong, session, err)
		}
	}
	session, err := guard.Unlock(phone, "0420")
	if err != nil || !guard.IsUnlocked(session) {
		t.Errorf("the right PIN gave the session %q and the error %v", session, err)
	}
}

func TestAPINIsFourDigits(t *testing.T) {
	directory := t.TempDir()
	guard, _ := load(directory)

	for _, refused := range []string{"", "123", "12345", "12a4", "１２３４", "1234\n", " 123"} {
		if err := guard.Set(refused); !errors.Is(err, ErrNotFourDigits) {
			t.Errorf("Set(%q) = %v, want ErrNotFourDigits", refused, err)
		}
		if _, err := guard.Change(phone, "", refused); !errors.Is(err, ErrNotFourDigits) {
			t.Errorf("Change to %q = %v, want ErrNotFourDigits", refused, err)
		}
	}
	if guard.IsSet() {
		t.Error("a refused PIN was saved")
	}
}

func TestTheFileIsPrivateAndHoldsNoPIN(t *testing.T) {
	directory := t.TempDir()
	loadWithPIN(t, directory, "7391")

	information, err := os.Stat(filepath.Join(directory, FileName))
	if err != nil || information.Mode().Perm() != 0o600 {
		t.Errorf("mode = %v (%v), want 0600", information.Mode(), err)
	}
	if strings.Contains(stored(t, directory), `"7391"`) {
		t.Error("the PIN itself is on the card")
	}
}

func TestTheFifthWrongPINLocksItsAddressOutForAMinute(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		guard, session := loadWithPIN(t, t.TempDir(), "1234")

		var locked *LockedOutError
		for try := range 5 {
			_, err := guard.Unlock(phone, "0000")
			if !errors.Is(err, ErrWrongPIN) {
				t.Fatalf("a try before the lockout = %v, want ErrWrongPIN", err)
			}
			if isLast := try == 4; errors.As(err, &locked) != isLast || isLast && locked.RetryAfterSeconds() != 60 {
				t.Fatalf("wrong PIN %d = %v, want the fifth to name the wait", try+1, err)
			}
		}

		if _, err := guard.Unlock(phone, "1234"); !errors.As(err, &locked) || locked.RetryAfterSeconds() != 60 {
			t.Fatalf("the right PIN after five wrong ones = %v, want to be locked out for 60 s", err)
		}
		if _, err := guard.Change(phone, "1234", "5678"); !errors.As(err, &locked) {
			t.Errorf("Change while locked out = %v", err)
		}
		if !guard.IsUnlocked(session) {
			t.Error("the lockout threw out a phone that was already in")
		}

		time.Sleep(59*time.Second + 500*time.Millisecond)
		if _, err := guard.Unlock(phone, "1234"); !errors.As(err, &locked) || locked.RetryAfterSeconds() != 1 {
			t.Fatalf("half a second early = %v, want to be told to wait 1 s", err)
		}
		time.Sleep(time.Second)
		if _, err := guard.Unlock(phone, "1234"); err != nil {
			t.Fatalf("after the minute = %v", err)
		}
	})
}

func TestTheRightPINStartsTheCountAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		guard, _ := loadWithPIN(t, t.TempDir(), "1234")

		// The right one as the fifth try is let in, and lifts the lockout it would have started
		for range 3 {
			for range 4 {
				if _, err := guard.Unlock(phone, "0000"); !errors.Is(err, ErrWrongPIN) {
					t.Fatal(err)
				}
			}
			if _, err := guard.Unlock(phone, "1234"); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func TestGuessesSentTogetherAreAllCounted(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		guard, _ := loadWithPIN(t, t.TempDir(), "1234")

		var guesses sync.WaitGroup
		outcomes := make(chan error, 40)
		for range cap(outcomes) {
			guesses.Go(func() {
				_, err := guard.Unlock(phone, "0000")
				outcomes <- err
			})
		}
		guesses.Wait()
		close(outcomes)

		wrong := 0
		for err := range outcomes {
			if errors.Is(err, ErrWrongPIN) {
				wrong++
			}
		}
		if wrong != 5 {
			t.Fatalf("%d of the guesses were checked, want 5", wrong)
		}
	})
}

func TestASessionSurvivesARestart(t *testing.T) {
	directory := t.TempDir()
	before, chosen := loadWithPIN(t, directory, "1234")
	entered, err := before.Unlock(phone, "1234")
	if err != nil {
		t.Fatal(err)
	}

	after, _ := load(directory)
	if !after.IsUnlocked(chosen) || !after.IsUnlocked(entered) {
		t.Error("a restart logged a phone out")
	}
	if _, err := after.Unlock(phone, "1234"); err != nil {
		t.Errorf("the PIN no longer works after a restart: %v", err)
	}
}

func TestChangingThePINEndsTheOldSessions(t *testing.T) {
	directory := t.TempDir()
	guard, old := loadWithPIN(t, directory, "1234")

	if _, err := guard.Change(phone, "9999", "5678"); !errors.Is(err, ErrWrongPIN) {
		t.Fatalf("Change with a wrong PIN = %v", err)
	}
	if !guard.IsUnlocked(old) {
		t.Fatal("a refused change ended a session")
	}

	current, err := guard.Change(phone, "1234", "5678")
	if err != nil {
		t.Fatal(err)
	}
	restarted, _ := load(directory)
	for _, each := range []*Guard{guard, restarted} {
		if each.IsUnlocked(old) || !each.IsUnlocked(current) {
			t.Error("want the old session ended and the phone that changed the PIN still in")
		}
	}
	if _, err := guard.Unlock(phone, "1234"); !errors.Is(err, ErrWrongPIN) {
		t.Errorf("the old PIN = %v", err)
	}
	if _, err := guard.Unlock(phone, "5678"); err != nil {
		t.Errorf("the new PIN = %v", err)
	}
}

func TestAFirstPINNeedsNoCurrentOne(t *testing.T) {
	guard, _ := load(t.TempDir())

	session, err := guard.Change(phone, "", "1234")
	if err != nil || !guard.IsSet() || !guard.IsUnlocked(session) || guard.IsUnlocked("") {
		t.Errorf("Change on a device without a PIN: %v", err)
	}
}

func TestOnlyOneOfTwoFirstPINsWins(t *testing.T) {
	guard, _ := load(t.TempDir())

	var phones sync.WaitGroup
	outcomes := make(chan error, 2)
	for _, chosen := range []string{"1111", "2222"} {
		phones.Go(func() {
			_, err := guard.Change(phone, "", chosen)
			outcomes <- err
		})
	}
	phones.Wait()

	first, second := <-outcomes, <-outcomes
	if (first == nil) == (second == nil) {
		t.Errorf("outcomes %v and %v, want one saved and one refused", first, second)
	}
}

func TestAForgedOrTruncatedSessionIsRefused(t *testing.T) {
	guard, session := loadWithPIN(t, t.TempDir(), "1234")
	_, foreign := loadWithPIN(t, t.TempDir(), "1234")
	name, signature, _ := strings.Cut(session, ".")

	forgeries := map[string]string{
		"nothing":                       "",
		"a separator alone":             ".",
		"no signature":                  name,
		"an empty signature":            name + ".",
		"a signature without a name":    "." + signature,
		"a truncated signature":         session[:len(session)-1],
		"a lengthened signature":        session + "0",
		"another name":                  strings.Repeat("0", len(name)) + "." + signature,
		"a session of another device":   foreign,
		"the signature in capitals too": name + "." + strings.ToUpper(signature),
	}
	for name, forgery := range forgeries {
		if guard.IsUnlocked(forgery) {
			t.Errorf("%s was accepted: %q", name, forgery)
		}
	}
}

func TestADamagedFileOpensTheDeviceLoudlyAndIsKeptAside(t *testing.T) {
	directory := t.TempDir()
	loadWithPIN(t, directory, "1234")
	whole := stored(t, directory)
	changed := func(field string, value any) string {
		var fields map[string]map[string]any
		if err := json.Unmarshal([]byte(whole), &fields); err != nil {
			t.Fatal(err)
		}
		fields["pin"][field] = value
		content, _ := json.Marshal(fields)
		return string(content)
	}

	for name, content := range map[string]string{
		"empty":                  "",
		"cut off":                whole[:len(whole)/2],
		"zeros":                  strings.Repeat("\x00", len(whole)),
		"null":                   "null",
		"no PIN":                 "{}",
		"no hash":                changed("hash", ""),
		"a short secret":         changed("session_secret", "00"),
		"a hash that is not hex": changed("hash", "zz"),
		"no iterations":          changed("iterations", 0),
		"endless iterations":     changed("iterations", 1<<40),
		"enormous":               whole + strings.Repeat(" ", maximumFileBytes),
	} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			path := filepath.Join(directory, FileName)
			if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}

			guard, logged := load(directory)
			if guard.IsSet() || !guard.IsUnlocked("") {
				t.Error("the device is locked by a PIN nobody can enter")
			}
			if !strings.Contains(logged, "WARNING") || !strings.Contains(logged, "OPEN") {
				t.Errorf("logged %q, want a loud warning", logged)
			}
			if aside, err := os.ReadFile(path + ".corrupt-1"); err != nil || string(aside) != content {
				t.Errorf("the damaged file was not kept: %v", err)
			}
			if _, err := guard.Change(phone, "", "5678"); err != nil {
				t.Errorf("a new PIN cannot be set: %v", err)
			}
		})
	}
}

func TestRemovingThePINNeedsTheCurrentOne(t *testing.T) {
	directory := t.TempDir()
	guard, session := loadWithPIN(t, directory, "1234")

	if err := guard.Remove(phone, "9999"); !errors.Is(err, ErrWrongPIN) {
		t.Fatalf("Remove with a wrong PIN = %v", err)
	}
	if !guard.IsSet() || !guard.IsUnlocked(session) || guard.IsUnlocked("") {
		t.Fatal("a refused removal opened the dashboard or ended a session")
	}

	if err := guard.Remove(phone, "1234"); err != nil {
		t.Fatal(err)
	}
	restarted, _ := load(directory)
	if guard.IsSet() || restarted.IsSet() || !guard.IsUnlocked("") {
		t.Error("the PIN is still asked for after it was removed")
	}
	if err := guard.Remove(phone, "1234"); !errors.Is(err, ErrNotSet) {
		t.Errorf("Remove without a PIN = %v, want ErrNotSet", err)
	}
}

func TestWrongPINsForARemovalLockItOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		guard, _ := loadWithPIN(t, t.TempDir(), "1234")
		for range 5 {
			guard.Remove(phone, "0000")
		}
		var locked *LockedOutError
		if err := guard.Remove(phone, "1234"); !errors.As(err, &locked) || !guard.IsSet() {
			t.Errorf("the right PIN after five wrong ones = %v, want to be locked out", err)
		}
	})
}

func TestForgettingRemovesThePINForGood(t *testing.T) {
	directory := t.TempDir()
	guard, _ := loadWithPIN(t, directory, "1234")

	// Twice, because a reset that was cut short is asked for again
	for range 2 {
		if err := guard.Forget(); err != nil {
			t.Fatal(err)
		}
	}
	restarted, logged := load(directory)
	if guard.IsSet() || restarted.IsSet() || logged != "" {
		t.Errorf("a PIN is left after a reset, or the log complains: %q", logged)
	}
}

func TestSetupReplacesAForgottenPINAndLiftsItsLockout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		guard, _ := loadWithPIN(t, t.TempDir(), "1234")
		for range 5 {
			guard.Unlock(phone, "0000")
		}

		if err := guard.Set("5678"); err != nil {
			t.Fatal(err)
		}
		if _, err := guard.Unlock(phone, "5678"); err != nil {
			t.Errorf("the new PIN = %v", err)
		}
	})
}

func TestAPINThatCannotBeSavedChangesNothing(t *testing.T) {
	directory := t.TempDir()
	guard, session := loadWithPIN(t, directory, "1234")
	if err := os.RemoveAll(directory); err != nil {
		t.Fatal(err)
	}

	if _, err := guard.Change(phone, "1234", "5678"); err == nil {
		t.Fatal("a PIN that was not saved was reported as saved")
	}
	if _, err := guard.Unlock(phone, "1234"); err != nil || !guard.IsUnlocked(session) {
		t.Errorf("the old PIN no longer works: %v", err)
	}
}

func TestFieldsOfANewerVersionAreWrittenBack(t *testing.T) {
	directory := t.TempDir()
	loadWithPIN(t, directory, "1234")
	newer := strings.Replace(stored(t, directory), "{", `{"guests": ["Ada"],`, 1)
	if err := os.WriteFile(filepath.Join(directory, FileName), []byte(newer), 0o600); err != nil {
		t.Fatal(err)
	}

	guard, _ := load(directory)
	if _, err := guard.Change(phone, "1234", "5678"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stored(t, directory), "Ada") {
		t.Error("a field this version does not know was lost")
	}
}

func TestAnAddressThatGoesOnGuessingWaitsLongerAndLocksNobodyElseOut(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		guard, _ := loadWithPIN(t, t.TempDir(), "1234")
		gadget := netip.MustParseAddr("192.168.1.66")

		var waits []time.Duration
		checked := 0
		for began := time.Now(); time.Since(began) < 24*time.Hour; {
			_, err := guard.Unlock(gadget, "0000")
			var locked *LockedOutError
			if !errors.As(err, &locked) {
				checked++
				continue
			}
			waits = append(waits, locked.RetryAfter)
			if _, err := guard.Unlock(phone, "1234"); err != nil {
				t.Fatalf("the owner's phone = %v", err)
			}
			time.Sleep(locked.RetryAfter)
		}
		if !slices.Equal(waits[:4], []time.Duration{time.Minute, 10 * time.Minute, time.Hour, time.Hour}) {
			t.Errorf("the waits are %v", waits[:4])
		}
		// 10,000 PINs take more than two months
		if checked > 10_000/60 {
			t.Errorf("%d guesses in a day", checked)
		}
	})
}

func TestADeviceWithManyAddressesIsSlowedToo(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		guard, _ := loadWithPIN(t, t.TempDir(), "1234")
		address, checked := netip.MustParseAddr("fd00::1"), 0
		for range 24 * 60 {
			for range 10 {
				if _, err := guard.Unlock(address, "0000"); errors.Is(err, ErrWrongPIN) {
					checked++
				}
				address = address.Next()
			}
			time.Sleep(time.Minute)
		}
		// The last minute of the day falls between two tries
		aDay := triesTogether - 1 + int(24*time.Hour/anotherTry)
		if checked != aDay {
			t.Errorf("%d guesses in a day, want %d", checked, aDay)
		}
		if remembered := len(guard.tries.byAddr); remembered > aDay {
			t.Errorf("%d addresses are remembered", remembered)
		}
	})
}

func TestADeviceWithManyAddressesLocksTheOthersOutOnlyForAMoment(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		guard, _ := loadWithPIN(t, t.TempDir(), "1234")
		address := netip.MustParseAddr("192.168.1.101")
		for range 6 {
			for range 5 {
				guard.Unlock(address, "0000")
			}
			address = address.Next()
		}

		var locked *LockedOutError
		if _, err := guard.Unlock(phone, "1234"); !errors.As(err, &locked) || locked.RetryAfter > 2*time.Minute {
			t.Fatalf("the owner's phone = %v, want a wait of two minutes at the most", err)
		}
		time.Sleep(locked.RetryAfter)
		if _, err := guard.Unlock(phone, "1234"); err != nil {
			t.Errorf("after the wait = %v", err)
		}
	})
}

func TestTheRightPINCountsAgainstNobody(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		guard, _ := loadWithPIN(t, t.TempDir(), "1234")
		for range 4 * triesTogether {
			if _, err := guard.Unlock(phone, "1234"); err != nil {
				t.Fatal(err)
			}
		}
	})
}

func TestWrongPINsAreLoggedWithTheirAddressAndWithoutThePIN(t *testing.T) {
	var logged bytes.Buffer
	guard := Load(t.TempDir(), log.New(&logged, "", 0))
	if err := guard.Set("1234"); err != nil {
		t.Fatal(err)
	}
	guard.Unlock(phone, "9876")
	if got := logged.String(); !strings.Contains(got, "192.168.1.50") || strings.Contains(got, "9876") {
		t.Errorf("logged %q", got)
	}
}

func TestWhoeverWaitsForTheEndOfTheSessionsIsTold(t *testing.T) {
	guard, _ := loadWithPIN(t, t.TempDir(), "1234")
	for name, end := range map[string]func() error{
		"a change":  func() error { _, err := guard.Change(phone, "1234", "1234"); return err },
		"setup":     func() error { return guard.Set("1234") },
		"a removal": func() error { defer guard.Set("1234"); return guard.Remove(phone, "1234") },
	} {
		replaced := guard.Replaced()
		guard.Unlock(phone, "1234")
		select {
		case <-replaced:
			t.Fatalf("before %s the sessions had ended", name)
		default:
		}
		if err := end(); err != nil {
			t.Fatal(err)
		}
		select {
		case <-replaced:
		default:
			t.Errorf("%s was not told", name)
		}
	}
}
