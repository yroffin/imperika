package pocketbase

import (
	"encoding/json"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"

	"github.com/yroffin/imperika/internal/domain"
)

// The world is saved with the ids of its materials, recipes and technologies: their ranks follow the file, which may change (ADR 0036).

// oldStock is the materials in the order that the stock had, until format 13.
var oldStock = []string{"iron_ore", "coal", "steel", "copper_ore", "ice", "lithium", "plastic", "battery", "motor", "drill"}

func encode(w domain.World) ([]byte, error) {
	lore := w.Lore
	return jsonv2.Marshal(w, json.DefaultOptionsV1(), jsonv2.WithMarshalers(jsonv2.JoinMarshalers(
		jsonv2.MarshalToFunc(func(to *jsontext.Encoder, m domain.Material) error {
			return to.WriteToken(jsontext.String(lore.Materials[m].ID))
		}),
		jsonv2.MarshalToFunc(func(to *jsontext.Encoder, r domain.RecipeKind) error {
			return to.WriteToken(jsontext.String(lore.Recipes[r].ID))
		}),
		jsonv2.MarshalToFunc(func(to *jsontext.Encoder, t domain.Technology) error {
			return to.WriteToken(jsontext.String(lore.Technologies[t].ID))
		}),
		jsonv2.MarshalToFunc(func(to *jsontext.Encoder, stock domain.Stock) error {
			kept := map[string]int{}
			for m, cubes := range stock {
				if cubes != 0 {
					kept[lore.Materials[m].ID] = cubes
				}
			}
			return jsonv2.MarshalEncode(to, kept)
		}),
	)))
}

// decode reads what encode, or json.Marshal until format 13, wrote. An id that is not in the file is an error that says where it is.
func decode(raw []byte, lore *domain.Lore, into any) error {
	return jsonv2.Unmarshal(raw, into, json.DefaultOptionsV1(), jsonv2.WithUnmarshalers(jsonv2.JoinUnmarshalers(
		jsonv2.UnmarshalFromFunc(func(from *jsontext.Decoder, m *domain.Material) error {
			return ranked(from, "material", m, lore.Material)
		}),
		jsonv2.UnmarshalFromFunc(func(from *jsontext.Decoder, r *domain.RecipeKind) error {
			return ranked(from, "recipe", r, lore.Recipe)
		}),
		jsonv2.UnmarshalFromFunc(func(from *jsontext.Decoder, t *domain.Technology) error {
			return ranked(from, "technology", t, lore.Technology)
		}),
		jsonv2.UnmarshalFromFunc(func(from *jsontext.Decoder, stock *domain.Stock) error {
			kept := map[string]int{}
			if from.PeekKind() == '[' {
				var cubes []int
				if err := jsonv2.UnmarshalDecode(from, &cubes); err != nil {
					return err
				}
				for i, n := range cubes[:min(len(cubes), len(oldStock))] {
					kept[oldStock[i]] = n
				}
			} else if err := jsonv2.UnmarshalDecode(from, &kept); err != nil {
				return err
			}
			*stock = make(domain.Stock, len(lore.Materials))
			for id, n := range kept {
				m := lore.Material(id)
				if m < 1 && n != 0 {
					return missing("material", id, from)
				}
				(*stock)[max(m, 0)] = n
			}
			return nil
		}),
	)))
}

func ranked[Rank ~int](from *jsontext.Decoder, what string, into *Rank, find func(string) Rank) error {
	var id string
	if err := jsonv2.UnmarshalDecode(from, &id); err != nil {
		return err
	}
	if *into = find(id); *into < 0 {
		return missing(what, id, from)
	}
	return nil
}

func missing(what, id string, from *jsontext.Decoder) error {
	return fmt.Errorf("the file of the technologies has no %s %q any more, and the world still has it, at %s", what, id, from.StackPointer())
}
