// Package contract writes the TypeScript types of what the server sends, so that the pages cannot drift from it (ADR 0001).
package contract

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/yroffin/imperika/internal/application"
	"github.com/yroffin/imperika/internal/domain"
	"github.com/yroffin/imperika/internal/infrastructure/httpapi"
)

// sent lists what crosses the network. The types they hold follow by themselves.
var sent = []any{application.Me{}, application.Welcome{}, application.News{}, application.Forecast{}, httpapi.OrderRequest{}, httpapi.DecisionRequest{}, httpapi.DraftRequest{}, application.Draft{}, httpapi.ForecastRequest{}}

// values gives the possible values of the types made of a few words.
var values = map[reflect.Type][]string{
	reflect.TypeFor[domain.Place]():      words(domain.Places),
	reflect.TypeFor[domain.Paint]():      words(domain.Paints),
	reflect.TypeFor[domain.ThingKind]():  words(domain.ThingKinds),
	reflect.TypeFor[domain.Way]():        words(domain.Ways),
	reflect.TypeFor[domain.EventKind]():  words(domain.EventKinds),
	reflect.TypeFor[domain.Cause]():      words(domain.Causes),
	reflect.TypeFor[domain.Activity]():   words(domain.Activities),
	reflect.TypeFor[domain.Speed]():      words(domain.Speeds),
	reflect.TypeFor[domain.Throttle]():   words(domain.Throttles),
	reflect.TypeFor[domain.Leaving]():    words(domain.Leavings),
	reflect.TypeFor[domain.Jumping]():    words(domain.Jumpings),
	reflect.TypeFor[domain.Refused]():    words(domain.Reasons),
	reflect.TypeFor[domain.NumberName](): words(numbers()),
	reflect.TypeFor[domain.Standing]():   words(domain.Standings),
	reflect.TypeFor[domain.Printing]():   words(domain.Printings),
	reflect.TypeFor[domain.Gathering]():  words(domain.Gatherings),
	reflect.TypeFor[domain.Searching]():  words(domain.Searchings),
	reflect.TypeFor[domain.Undecided]():  words(domain.Undecideds),
	reflect.TypeFor[domain.OrderKind]():  words(slices.Concat(domain.AdminOrders, domain.PlayerOrders)),
}

func numbers() (names []domain.NumberName) {
	for _, n := range domain.ChangedNumbers {
		names = append(names, n.Name)
	}
	return names
}

func words[T ~string](all []T) []string {
	out := make([]string, len(all))
	for i, w := range all {
		out[i] = "'" + string(w) + "'"
	}
	return out
}

// TypeScript gives the whole file.
func TypeScript() (string, error) {
	w := writer{done: map[reflect.Type]bool{}}
	for _, s := range sent {
		if _, err := w.name(reflect.TypeOf(s)); err != nil {
			return "", err
		}
	}
	signs := ""
	for i, place := range domain.Places {
		signs += fmt.Sprintf("  '%c': '%s',\n", domain.Signs[i], place)
	}
	return "// Generated from the Go types by `make contract`. Do not edit.\n\n" +
		fmt.Sprintf("export const CELLS_PER_TILE = %d\n", domain.CellsPerTile) +
		fmt.Sprintf("\n/** The most strokes in a draft, and what they may paint: the last one clears. */\nexport const LONGEST_DRAFT = %d\nexport const ZONES = [%s] as const\n", domain.LongestDraft, strings.Join(words(domain.Zones), ", ")) +
		fmt.Sprintf("\n/** The most marks on a deck, and their sizes in cells. */\nexport const MOST_MARKS = %d\nexport const ARROW_LONG = %d\nexport const ARROW_WIDE = %d\nexport const LANDING_WIDE = %d\nexport const SHORTEST_MARK = %d\n", domain.MostMarks, domain.ArrowLong, domain.ArrowWide, domain.LandingWide, domain.ShortestMark) +
		fmt.Sprintf("\n/** The most things on a deck, and the cells each takes both ways. */\nexport const MOST_THINGS = %d\nexport const THING_WIDE = %d\n", domain.MostThings, domain.ThingWide) +
		fmt.Sprintf("\n/** The most cubes at each input of a printer, and at its output. */\nexport const MOST_CUBES = %d\n", domain.MostCubes) +
		fmt.Sprintf("\n/** The most planets of a system. */\nexport const MOST_PLANETS = %d\n", domain.MostPlanets) +
		fmt.Sprintf("\n/** The cells of the landing pad of a capsule on each side of it. */\nexport const PAD_AROUND = %d\n", domain.PadAround) +
		"\n/** What each sign of the rows of a deck means. */\nexport const SIGNS: Readonly<Record<string, Place>> = {\n" + signs + "}\n" +
		strings.Join(w.out, ""), nil
}

type writer struct {
	done map[reflect.Type]bool
	out  []string
}

// name gives the TypeScript name of a type, after writing it if it is one of ours.
func (w *writer) name(t reflect.Type) (string, error) {
	switch {
	case values[t] != nil:
		if !w.done[t] {
			w.done[t] = true
			w.out = append(w.out, fmt.Sprintf("\nexport type %s = %s\n", t.Name(), strings.Join(values[t], " | ")))
		}
		return t.Name(), nil
	case t.Kind() == reflect.Pointer:
		inner, err := w.name(t.Elem())
		return inner + " | null", err
	case t.Kind() == reflect.Slice:
		inner, err := w.name(t.Elem())
		if strings.Contains(inner, " ") {
			inner = "(" + inner + ")"
		}
		return "readonly " + inner + "[]", err
	case t.Kind() == reflect.Struct:
		return t.Name(), w.write(t)
	case t.PkgPath() != "":
		return "", fmt.Errorf("contract: list the values of %s", t)
	case t.Kind() == reflect.String:
		return "string", nil
	case t.Kind() == reflect.Bool:
		return "boolean", nil
	case t.Kind() == reflect.Int, t.Kind() == reflect.Int64, t.Kind() == reflect.Float64:
		return "number", nil
	}
	return "", fmt.Errorf("contract: %s has no TypeScript type yet", t) // uint64 does not fit in a number
}

func (w *writer) write(t reflect.Type) error {
	if w.done[t] {
		return nil
	}
	w.done[t] = true
	body := fmt.Sprintf("\nexport interface %s {\n", t.Name())
	for i := range t.NumField() {
		field := t.Field(i)
		tag := field.Tag.Get("json")
		if tag == "" || strings.Contains(tag, ",") {
			return fmt.Errorf("contract: %s.%s needs a plain json name", t.Name(), field.Name)
		}
		name, err := w.name(field.Type)
		if err != nil {
			return fmt.Errorf("%s.%s: %w", t.Name(), field.Name, err)
		}
		body += fmt.Sprintf("  readonly %s: %s\n", tag, name)
	}
	w.out = append(w.out, body+"}\n")
	return nil
}
