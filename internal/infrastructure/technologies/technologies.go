// Package technologies reads the file of all that the ark can make and learn (ADR 0036).
package technologies

import (
	"errors"
	"fmt"
	"slices"

	"gopkg.in/yaml.v3"

	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/files"
)

// Version is the shape of the file that this server reads (ADR 0038).
const Version = 1

// Read reads the content of a file, with the systems where all this takes place. A mistake is told with its line, but for one in the systems:
// only the file they come from knows it.
func Read(source []byte, systems domain.WrittenSystems) (*domain.Lore, error) {
	var written domain.Written // whose names are those of the file, in lower case
	file, err := files.Read(source, Version, &written)
	if err != nil {
		return nil, err
	}
	if err := checkNumbers(file, len(written.Technologies)); err != nil {
		return nil, err
	}
	lore, err := domain.NewLore(written, file.Digest, systems)
	if mistake := (domain.Mistake{}); errors.As(err, &mistake) && mistake.InSystems {
		return nil, err
	}
	return lore, file.Locate(err)
}

// checkNumbers looks for a change of a number that no rule reads: those may be any, for the reader.
func checkNumbers(file *files.File, technologies int) error {
	for i := range technologies {
		changes := file.Find("technologies", i, "changes")
		if changes.Kind != yaml.MappingNode || changes == file.Find("technologies", i) {
			continue
		}
		for j := 0; j < len(changes.Content); j += 2 {
			key := changes.Content[j]
			if !slices.ContainsFunc(domain.ChangedNumbers[:], func(n domain.ChangedNumber) bool { return string(n.Name) == key.Value }) {
				return fmt.Errorf("line %d: nothing in the game reads %s", key.Line, key.Value)
			}
		}
	}
	return nil
}
