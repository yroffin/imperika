package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yroffin/imperika/config"
)

// The binary has its file of the technologies, another one may be named, and a mistake is told with the file and the line.
func TestTheTechnologiesReadAtTheStart(t *testing.T) {
	inside, err := learn("")
	if err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "technologies.yaml")
	write := func(content []byte) {
		if err := os.WriteFile(other, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(append(bytes.Clone(config.Technologies), "# another file\n"...))
	if lore, err := learn(other); err != nil || lore.File == inside.File || len(lore.Technologies) != len(inside.Technologies) {
		t.Errorf("got %+v, %v", lore, err)
	}
	write([]byte("version: 1\nmaterials: []\nrecipe: []\n"))
	if _, err := learn(other); err == nil || !strings.Contains(err.Error(), other) || !strings.Contains(err.Error(), "line 3") {
		t.Errorf("got %v", err)
	}
	if _, err := learn(other + ".not"); err == nil || !strings.Contains(err.Error(), "TECHNOLOGIES_FILE") {
		t.Errorf("got %v", err)
	}
}
