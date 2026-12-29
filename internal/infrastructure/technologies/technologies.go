// Package technologies reads the file of all that the ark can make and learn (ADR 0036).
package technologies

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/yroffin/imperika/internal/domain"
)

// Read reads the content of a file. A mistake is told with its line.
func Read(source []byte) (*domain.Lore, error) {
	var written domain.Written // whose names are those of the file, in lower case
	decoder := yaml.NewDecoder(bytes.NewReader(source))
	decoder.KnownFields(true)
	if err := decoder.Decode(&written); err != nil {
		return nil, plain(err)
	}
	var root yaml.Node
	if err := yaml.Unmarshal(source, &root); err != nil {
		return nil, err
	}
	if err := checkNumbers(&root, len(written.Technologies)); err != nil {
		return nil, err
	}
	digest := sha256.Sum256(source)
	lore, err := domain.NewLore(written, hex.EncodeToString(digest[:])[:12]) // as the start of what sha256sum gives
	if mistake := (domain.Mistake{}); errors.As(err, &mistake) {
		return nil, fmt.Errorf("line %d: %w", find(&root, mistake.Where...).Line, err)
	}
	return lore, err
}

// plain tells the mistakes of the reader without the names of our types.
func plain(err error) error {
	if errors.Is(err, io.EOF) {
		return errors.New("the file is empty")
	}
	var mistakes *yaml.TypeError
	if !errors.As(err, &mistakes) {
		return err
	}
	told := make([]string, len(mistakes.Errors))
	for i, one := range mistakes.Errors {
		told[i], _, _ = strings.Cut(one, " in type ")
		told[i], _, _ = strings.Cut(told[i], " into ")
	}
	return errors.New(strings.Join(told, ", "))
}

// checkNumbers looks for a change of a number that no rule reads: those may be any, for the reader.
func checkNumbers(root *yaml.Node, technologies int) error {
	for i := range technologies {
		changes := find(root, "technologies", i, "changes")
		if changes.Kind != yaml.MappingNode || changes == find(root, "technologies", i) {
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

// find goes down to what a mistake is about, or as near as it can.
func find(node *yaml.Node, where ...any) *yaml.Node {
	switch node.Kind {
	case yaml.DocumentNode:
		return find(node.Content[0], where...)
	case yaml.AliasNode:
		return find(node.Alias, where...)
	}
	if len(where) == 0 {
		return node
	}
	switch step := where[0].(type) {
	case int:
		if node.Kind == yaml.SequenceNode && step >= 0 && step < len(node.Content) {
			return find(node.Content[step], where[1:]...)
		}
	case string:
		for i := 0; node.Kind == yaml.MappingNode && i < len(node.Content); i += 2 {
			if node.Content[i].Value == step {
				return find(node.Content[i+1], where[1:]...)
			}
		}
	}
	return node
}
