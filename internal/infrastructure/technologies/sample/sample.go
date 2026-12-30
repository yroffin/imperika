// Package sample gives a file of the technologies and one of the systems to the tests: a copy of the first ones, so that those of the game
// may change without them.
package sample

import (
	_ "embed"

	"gopkg.in/yaml.v3"

	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/technologies"
)

// File is the content of the one of the technologies.
//
//go:embed technologies.yaml
var File []byte

// Systems is the content of the one of the systems.
//
//go:embed systems.yaml
var Systems []byte

// Lore is what they say.
var Lore = Read(File)

// Read reads another file of the technologies, which must have no mistake.
func Read(file []byte) *domain.Lore { return ReadBoth(file, Systems) }

// ReadBoth reads other files, which must have no mistake.
func ReadBoth(file, systems []byte) *domain.Lore {
	written := domain.WrittenSystems{File: "the systems"} // what the rules read of it: the tests of the application may not read more here
	if err := yaml.Unmarshal(systems, &written); err != nil {
		panic(err)
	}
	lore, err := technologies.Read(file, written)
	if err != nil {
		panic(err)
	}
	return lore
}
