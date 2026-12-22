package wifi

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/lahlan-h/celestial-melody/internal/atomicfile"
)

const (
	// hotspotPasswordFile keeps the setup hotspot's password in the data directory.
	hotspotPasswordFile = "hotspot-password"

	// PasswordLetters are those that the password is made of. The panel writes it out for whoever has to type it, in
	// its small capitals, so they are the ones that are hardest to confuse there: any two of them differ by at least
	// four LEDs, and each differs by at least two from every letter that is not among them. V is left out although
	// it does too, because many small faces draw a U like this one's V. There are no figures, which look too much like
	// letters (G is one LED from both 6 and 0) and are on another page of a phone's keyboard: the panel says that all
	// of it is capitals.
	PasswordLetters = "ABGJLMNPSTWYZ"
	// PasswordLength makes it 59.2 bits, which are for the neighbour who records a phone joining and then guesses at
	// leisure.
	PasswordLength = 16
)

var madePassword = regexp.MustCompile(fmt.Sprintf("^[%s]{%d}$", PasswordLetters, PasswordLength))

// loadHotspotPassword returns this device's own hotspot password, and makes it at the first need. Only the
// panel ever shows it, so whoever joins the hotspot is, or was since the last reset, standing in front
// of the display.
func loadHotspotPassword(directory string, logger *log.Logger) string {
	path := filepath.Join(directory, hotspotPasswordFile)
	saved, err := os.ReadFile(path)
	if err == nil && madePassword.Match(saved) {
		return string(saved)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		logger.Printf("the setup hotspot gets a new password, as the last one cannot be read: %v", err)
	}

	password := makePassword()
	if err := atomicfile.Write(path, []byte(password), 0o600); err != nil {
		logger.Printf("the setup hotspot will have another password after a restart: %v", err)
	}
	return password
}

// forgetHotspotPassword is for a reset: the phones that have joined the hotspot before know the password.
func forgetHotspotPassword(directory string, logger *log.Logger) {
	if err := os.Remove(filepath.Join(directory, hotspotPasswordFile)); err != nil && !errors.Is(err, fs.ErrNotExist) {
		logger.Printf("the setup hotspot keeps its password: %v", err)
	}
}

func makePassword() string {
	password := make([]byte, 0, PasswordLength)
	random := make([]byte, 1)
	for len(password) < PasswordLength {
		// Never fails: Go ends the program when the system has no randomness
		rand.Read(random)
		// Beyond the last whole round of the letters the first of them would come up more often than the others
		if value := int(random[0]); value < 256-256%len(PasswordLetters) {
			password = append(password, PasswordLetters[value%len(PasswordLetters)])
		}
	}
	return string(password)
}

// joinCode is the text of the QR code with which a phone's camera offers to join a network.
func joinCode(name, password string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, `:`, `\:`, `"`, `\"`).Replace(name)
	return "WIFI:T:WPA;S:" + escaped + ";P:" + password + ";;"
}
