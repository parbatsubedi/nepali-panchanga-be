package main

import (
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"

	"nepali-panchanga-be/internal/platform/sealed"
)

// secretNames are the variables of .env that are worth stealing.
var secretNames = []string{"POSTGRES_PASSWORD", "PGADMIN_PASSWORD", "LIVEKIT_API_KEY", "LIVEKIT_API_SECRET",
	"SMTP_PASSWORD", "SMS_TOKEN", "NGROK_AUTHTOKEN"}

// keyFile is outside the repository and the containers, so that .env and its key
// do not travel together.
func keyFile() (string, error) {
	if path := os.Getenv("SECRETS_KEY_FILE"); path != "" {
		return path, nil
	}
	home, err := os.UserConfigDir()
	return filepath.Join(home, "nepali-panchanga", "master.key"), err
}

func readKey() ([]byte, error) {
	path, err := keyFile()
	if err != nil {
		return nil, err
	}
	encoded, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return base64.StdEncoding.DecodeString(strings.TrimSpace(string(encoded)))
}

func newKey() ([]byte, error) {
	path, err := keyFile()
	if err != nil {
		return nil, err
	}
	seed, err := sealed.NewKey()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, err
	}
	// O_EXCL: a key that exists is never overwritten.
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return nil, err
	}
	_, err = file.WriteString(base64.StdEncoding.EncodeToString(seed) + "\n")
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	fmt.Println("New key written to", path, "- back it up: without it the sealed values are lost.")
	return seed, err
}

// secrets seals .env (`secrets encrypt`) or runs a command with the sealed
// values opened in its environment only (`secrets run -- docker compose up`).
func secrets(arguments []string) error {
	if len(arguments) == 0 {
		return errors.New("usage: api secrets encrypt [NAME...] | api secrets show [NAME] | api secrets run -- <command>")
	}
	content, err := os.ReadFile(".env")
	if err != nil {
		return err
	}
	switch arguments[0] {
	case "encrypt":
		seed, err := readKey()
		if errors.Is(err, fs.ErrNotExist) {
			seed, err = newKey()
		}
		if err != nil {
			return err
		}
		updated, done, err := sealed.SealFile(seed, string(content), append(slices.Clone(secretNames), arguments[1:]...))
		if err != nil {
			return err
		}
		if err := os.WriteFile(".env.next", []byte(updated), 0o600); err != nil {
			return err
		}
		if err := os.Rename(".env.next", ".env"); err != nil {
			return err
		}
		fmt.Println("Encrypted:", strings.Join(done, ", "))
		return nil
	case "show":
		// Printed for the person at the terminal; never served or logged.
		seed, err := readKey()
		if err != nil {
			return err
		}
		values, err := sealed.OpenFile(seed, string(content))
		if err != nil {
			return err
		}
		found := false
		for _, pair := range values {
			if len(arguments) < 2 || strings.HasPrefix(pair, arguments[1]+"=") {
				fmt.Println(pair)
				found = true
			}
		}
		if !found {
			return errors.New("no sealed value by that name")
		}
		return nil
	case "run":
		command := arguments[1:]
		if len(command) > 0 && command[0] == "--" {
			command = command[1:]
		}
		if len(command) == 0 {
			return errors.New("nothing to run")
		}
		var environment []string
		if strings.Contains(string(content), sealed.Prefix) {
			seed, err := readKey()
			if err != nil {
				return err
			}
			if environment, err = sealed.OpenFile(seed, string(content)); err != nil {
				return err
			}
		}
		process := exec.Command(command[0], command[1:]...)
		// The shell's environment wins over .env when compose reads them.
		process.Env = append(os.Environ(), environment...)
		process.Stdin, process.Stdout, process.Stderr = os.Stdin, os.Stdout, os.Stderr
		return process.Run()
	}
	return fmt.Errorf("unknown command %q", arguments[0])
}
