package logger_test

import (
	"os"
	"path/filepath"
	"testing"

	"nepali-panchanga-be/internal/platform/logger"
)

func TestFileKeepsOnePreviousGeneration(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "api.log")
	log, err := logger.OpenFile(path, 10)
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	for _, line := range []string{"first...\n", "second..\n", "third...\n"} {
		if _, err := log.Write([]byte(line)); err != nil {
			t.Fatal(err)
		}
	}
	current, _ := os.ReadFile(path)
	previous, _ := os.ReadFile(path + ".1")
	if string(current) != "third...\n" || string(previous) != "second..\n" {
		t.Fatalf("current %q previous %q", current, previous)
	}
}
