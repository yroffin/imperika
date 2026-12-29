// Package files reads what the files of config/ have in common: their shape, their digest, and the lines of their mistakes (ADR 0038).
package files

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/yroffin/imperika/internal/domain"
)

// File is one that was read.
type File struct {
	// Digest tells its content from another one, a comment included: the start of what sha256sum gives.
	Digest string
	root   yaml.Node
}

// Read puts the content of a file in what has its names, in lower case. Another version than the one given is refused, and so is a field
// that nothing reads. A mistake is told with its line.
func Read(source []byte, version int, into any) (*File, error) {
	digest := sha256.Sum256(source)
	f := &File{Digest: hex.EncodeToString(digest[:])[:12]}
	if err := yaml.Unmarshal(source, &f.root); err != nil {
		return nil, plain(err)
	}
	if f.root.Kind == 0 {
		return nil, plain(io.EOF)
	}
	// Before the rest: a file of another shape would have mistakes everywhere.
	if top := f.Find(); top.Kind == yaml.MappingNode {
		switch written := f.Find("version"); {
		case written == top:
			return nil, fmt.Errorf("line %d: the version is missing: this server reads version %d", top.Line, version)
		case written.Value != fmt.Sprint(version):
			return nil, fmt.Errorf("line %d: it is of version %s, and this server reads version %d", written.Line, written.Value, version)
		}
	}
	decoder := yaml.NewDecoder(bytes.NewReader(source))
	decoder.KnownFields(true)
	if err := decoder.Decode(into); err != nil {
		return nil, plain(err)
	}
	return f, nil
}

// Locate adds its line to a mistake of the domain, and leaves any other error as it is.
func (f *File) Locate(err error) error {
	if mistake := (domain.Mistake{}); errors.As(err, &mistake) {
		return fmt.Errorf("line %d: %w", f.Find(mistake.Where...).Line, err)
	}
	return err
}

// Find goes down to what a mistake is about, or as near as it can.
func (f *File) Find(where ...any) *yaml.Node { return find(&f.root, where...) }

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
