// Package architecture checks the layers of ADR 0002 and the purity of the rules (ADR 0004) on the source files.
package architecture

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

const module = "github.com/yroffin/imperika/"

// outside may not be used by the domain nor the use cases: they decide, they do not read, write, nor draw lots.
var outside = []string{"net", "net/http", "os", "os/exec", "io", "io/fs", "database/sql", "embed", "syscall", "log", "log/slog",
	"math/rand", "math/rand/v2", "crypto/rand"}

// clock gives real time, which must come from the caller.
var clock = []string{"Now", "Since", "Until", "Sleep", "Tick", "After", "AfterFunc", "NewTimer", "NewTicker"}

// violations lists what the non-test files under internal/ may not do.
func violations(src fs.FS) ([]string, error) {
	var out []string
	err := fs.WalkDir(src, "internal", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return err
		}
		raw, err := fs.ReadFile(src, file)
		if err != nil {
			return err
		}
		parsed, err := parser.ParseFile(token.NewFileSet(), file, raw, 0)
		if err != nil {
			return err
		}
		layer := strings.Split(file, "/")[1]
		for _, spec := range parsed.Imports {
			name, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if !allowed(layer, name) {
				out = append(out, file+" imports "+name)
			}
		}
		if layer != "infrastructure" {
			ast.Inspect(parsed, func(n ast.Node) bool {
				if s, ok := n.(*ast.SelectorExpr); ok {
					if pkg, ok := s.X.(*ast.Ident); ok && pkg.Name == "time" && slices.Contains(clock, s.Sel.Name) {
						out = append(out, file+" calls time."+s.Sel.Name)
					}
				}
				return true
			})
		}
		return nil
	})
	return out, err
}

func allowed(layer, name string) bool {
	ours := strings.HasPrefix(name, module)
	pure := !strings.Contains(strings.Split(name, "/")[0], ".") && !slices.Contains(outside, name)
	switch layer {
	case "domain":
		return pure && name != "maps" // its functions follow the order of the map, which changes each time
	case "application":
		return pure || name == module+"internal/domain"
	case "infrastructure":
		return !ours || strings.HasPrefix(name, module+"internal/")
	}
	return false // no other package under internal/
}

func TestLayers(t *testing.T) {
	found, err := violations(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range found {
		t.Error(v)
	}
}

func TestTheCheckCatchesViolations(t *testing.T) {
	for file, body := range map[string]string{
		"internal/domain/a.go":              `import _ "ganigeorgiev.com/pocketbase/pocketbase/core"`,
		"internal/domain/b.go":              `import _ "net/http"`,
		"internal/domain/c.go":              `import _ "math/rand/v2"`,
		"internal/domain/d.go":              `import _ "maps"`,
		"internal/domain/e.go":              "import \"time\"\nvar x = time.Now()",
		"internal/application/f.go":         `import _ "` + module + `internal/infrastructure/settings"`,
		"internal/application/g.go":         "import \"time\"\nvar x = time.Tick(1)",
		"internal/helpers/h.go":             `import _ "strings"`,
		"internal/infrastructure/lock/i.go": `import _ "` + module + `migrations"`,
	} {
		found, err := violations(fstest.MapFS{file: {Data: []byte("package x\n" + body)}})
		if err != nil {
			t.Fatal(err)
		}
		if len(found) != 1 {
			t.Errorf("%s: %s was not caught (%v)", file, body, found)
		}
	}
}

// mapRanges lists the loops on a map: Go changes their order each time, and the same world would live two lives.
func mapRanges(files map[string]string) ([]string, error) {
	set := token.NewFileSet()
	var parsed []*ast.File
	for name, source := range files {
		file, err := parser.ParseFile(set, name, source, 0)
		if err != nil {
			return nil, err
		}
		parsed = append(parsed, file)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if _, err := (&types.Config{Importer: importer.ForCompiler(set, "source", nil)}).Check("domain", set, parsed, info); err != nil {
		return nil, err
	}
	var out []string
	for _, file := range parsed {
		ast.Inspect(file, func(n ast.Node) bool {
			if loop, ok := n.(*ast.RangeStmt); ok {
				if _, isMap := info.TypeOf(loop.X).Underlying().(*types.Map); isMap {
					out = append(out, set.Position(loop.Pos()).String())
				}
			}
			return true
		})
	}
	return out, nil
}

func TestNoRuleLoopsOnAMap(t *testing.T) {
	paths, err := filepath.Glob("../domain/*.go")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files[path] = string(raw)
	}
	if len(files) == 0 {
		t.Fatal("no file read")
	}
	found, err := mapRanges(files)
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range found {
		t.Errorf("%s: loop on a map in the domain", at)
	}
	caught, err := mapRanges(map[string]string{"a.go": "package domain\nfunc f(m map[int]int) { for range m {}; for range []int{} {} }"})
	if err != nil || len(caught) != 1 {
		t.Errorf("the check caught %v, %v", caught, err)
	}
}
