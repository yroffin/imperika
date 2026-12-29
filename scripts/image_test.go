package scripts

import (
	"os"
	"slices"
	"strings"
	"testing"
)

// The image is built from what .dockerignore lets in: all that main.go needs must be there.
func TestTheImageGetsTheFilesItNeeds(t *testing.T) {
	ignored, err := os.ReadFile("../.dockerignore")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(string(ignored), "\n")
	for _, needed := range []string{"!config/", "!internal/", "!migrations/", "!web/", "!main.go"} {
		if !slices.Contains(lines, needed) {
			t.Errorf(".dockerignore leaves %s out", needed)
		}
	}
}
