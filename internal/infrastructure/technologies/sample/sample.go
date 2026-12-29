// Package sample gives a file of the technologies to the tests: a copy of the first one, so that the one of the game may change without them.
package sample

import (
	_ "embed"

	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/technologies"
)

// File is its content.
//
//go:embed technologies.yaml
var File []byte

// Lore is what it says.
var Lore = Read(File)

// Read reads another one, which must have no mistake.
func Read(file []byte) *domain.Lore {
	lore, err := technologies.Read(file)
	if err != nil {
		panic(err)
	}
	return lore
}
