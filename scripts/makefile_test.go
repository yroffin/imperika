package scripts

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// The password of the superuser of `make dev` is known to all: no other way to start the game may have it (ADR 0030).
func TestOnlyDevHasAKnownSuperuser(t *testing.T) {
	if _, err := os.ReadFile("../Makefile"); err != nil { // read here, or its changes would not run this test again
		t.Fatal(err)
	}
	for target, known := range map[string]bool{"dev-server": true, "run": false, "demo": false, "image": false} {
		cmd := exec.Command("make", "--no-print-directory", "-n", target)
		cmd.Dir = ".."
		cmd.Env = []string{"PATH=" + os.Getenv("PATH")} // without the flags of the make that runs the tests
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v\n%s", target, err, out)
		}
		for line := range strings.Lines(string(out)) {
			if made := strings.Contains(line, "superuser"); made && (!known || !strings.HasSuffix(line, " --dir dev_data\n")) {
				t.Errorf("%s: %s", target, line)
			}
		}
		if known && !strings.Contains(string(out), "superuser upsert") {
			t.Errorf("%s makes none:\n%s", target, out)
		}
	}
	// With the pages of an old build, the server could refuse to start for a sky that they do not have (ADR 0038).
	cmd := exec.Command("make", "--no-print-directory", "-n", "dev-server")
	cmd.Dir = ".."
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")}
	if out, err := cmd.CombinedOutput(); err != nil || !strings.HasPrefix(string(out), "rm -f web/dist/index.html\n") {
		t.Errorf("the server of `make dev` keeps the pages of an old build: %v\n%s", err, out)
	}
	air, err := os.ReadFile("../.air.toml")
	if err != nil || !strings.Contains(string(air), `"--dir", "dev_data", "--http", "127.0.0.1:8090"]`) {
		t.Errorf("the server of `make dev` is not where its superuser is, or listens to others: %v", err)
	}
}
