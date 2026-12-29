// Package key stores the secret that proves a program may change the hub.
package key

import (
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Path returns where the key lives on local machine
func Path() (string, error) {
	if file := os.Getenv("THESEUS_KEY_FILE"); file != "" {
		return file, nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	return filepath.Join(home, ".theseus", "key"), nil
}

// Create writes a new random key. It never replaces one that exists.
func Create() error {
	/*
		4 + 2 + 1 = 7  → rwx
		4 + 2     = 6  → rw-
		4     + 1 = 5  → r-x
		4         = 4  → r--
	*/

	file, err := Path()
	if err != nil {
		return err
	}
	// rwx - 0o700
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return err
	}
	// Open this file for writing, create it if it doesn't exist, fail if it already exists,
	// and give its owner read and write permissions.
	// rw-
	f, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(rand.Text()); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// Load reads the key.
func Load() (string, error) {
	const minKeyLength = 26

	file, err := Path()
	if err != nil {
		return "", err
	}

	data, err := os.ReadFile(file)
	if err != nil {
		return "", fmt.Errorf("no key, run \"theseus key\" first: %w", err)
	}

	secret := strings.TrimSpace(string(data))
	if len(secret) < minKeyLength {
		return "", fmt.Errorf("the key in %s is too short. Delete the file and run theseus key", file)
	}

	return secret, nil
}
