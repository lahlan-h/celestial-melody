package wifi

import (
	"crypto/rand"
	"errors"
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

	// The password travels in a QR code, so none of its characters needs escaping there, and none is easily
	// taken for another by somebody who has to type it after all. Its 60 bits are for the neighbour who records
	// a phone joining and then guesses at leisure.
	passwordCharacters = "abcdefghijkmnpqrstuvwxyz23456789"
	passwordLength     = 12
)

var madePassword = regexp.MustCompile(`^[a-km-np-z2-9]{12}$`)

// loadHotspotPassword returns this device's own hotspot password, and makes it at the first need. Only the QR
// code on the panel ever shows it, so whoever joins the hotspot is, or was since the last reset, standing in front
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
	password := make([]byte, passwordLength)
	// Never fails: Go ends the program when the system has no randomness
	rand.Read(password)
	for index, value := range password {
		// There are 32 characters, so every one of them is equally likely
		password[index] = passwordCharacters[int(value)%len(passwordCharacters)]
	}
	return string(password)
}

// joinCode is the text of the QR code with which a phone's camera offers to join a network.
func joinCode(name, password string) string {
	escaped := strings.NewReplacer(`\`, `\\`, `;`, `\;`, `,`, `\,`, `:`, `\:`, `"`, `\"`).Replace(name)
	return "WIFI:T:WPA;S:" + escaped + ";P:" + password + ";;"
}
