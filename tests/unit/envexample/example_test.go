// Package envexample_test keeps .env.example in step with what compose reads.
package envexample_test

import (
	"os"
	"regexp"
	"testing"
)

func read(t *testing.T, name string) string {
	t.Helper()
	content, err := os.ReadFile("../../../" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestEveryComposeVariableIsInTheExample(t *testing.T) {
	example := read(t, ".env.example")
	for _, match := range regexp.MustCompile(`\$\{([A-Z0-9_]+)`).FindAllStringSubmatch(read(t, "docker-compose.yml"), -1) {
		if !regexp.MustCompile(`(?m)^#? *` + match[1] + `=`).MatchString(example) {
			t.Errorf("add %s to .env.example", match[1])
		}
	}
}
