// Package systems reads the file of the systems that the ark can go to (ADR 0038).
package systems

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/yroffin/imperika/internal/application"
	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/files"
)

// Version is the shape of the file that this server reads.
const Version = 1

// File is one that was read.
type File struct {
	*files.File // which knows the line of a mistake that the rules find
	// Rules is what the rules read of it, still to be checked with the technologies, and Atlas all the rest.
	Rules domain.WrittenSystems
	Atlas *application.Atlas
}

// Read reads the content of a file. A mistake is told with its line.
func Read(source []byte) (*File, error) {
	var written application.WrittenSystems
	file, err := files.Read(source, Version, &written)
	if err != nil {
		return nil, err
	}
	atlas, err := application.NewAtlas(written)
	if err != nil {
		return nil, file.Locate(err)
	}
	return &File{File: file, Rules: written.Rules(file.Digest), Atlas: atlas}, nil
}

// HaveSkies checks that the pages have the far stars of every system, each in the file that its id names: a page could not show it
// otherwise. Without pages, as in `make dev`, there is nothing to look for.
func HaveSkies(pages fs.FS, lore *domain.Lore) error {
	if _, err := fs.Stat(pages, "index.html"); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	for _, s := range lore.Systems[1:] {
		found, err := fs.Glob(pages, "assets/skies/"+s.ID+"-*.bin") // an id has no "-": see domain.NewLore
		if err != nil {
			return err
		}
		if len(found) == 0 {
			return fmt.Errorf("the pages have no sky for the system %q: run `node assets/sky/make.mjs`, then build them again", s.ID)
		}
	}
	return nil
}
