package domain

import (
	"encoding/json"
	"reflect"
	"testing"
)

func alone(int64) Input { return Input{} }

func TestANewWorldHasItsPeople(t *testing.T) {
	for seed := range uint64(50) {
		world, _ := NewWorld(seed)
		humans, robots, cells := map[string]bool{}, map[int]bool{}, map[Cell]bool{}
		for _, p := range world.Crew {
			if p.Who.Name != "" {
				humans[p.Who.Name] = true
			} else {
				robots[p.Who.Robot] = true
			}
			cells[p.At] = true
			if world.Deck.Under(p.At) != p.Room {
				t.Errorf("%+v is not in their room", p)
			}
		}
		if len(world.Crew) != 36 || len(humans) != 12 || len(robots) != 24 || !robots[1] || !robots[24] || len(cells) != 36 {
			t.Fatalf("seed %d: %d people, %d names, %d numbers, %d cells", seed, len(world.Crew), len(humans), len(robots), len(cells))
		}
	}
}

// Everyone is followed tick by tick: rooms, stays, steps and events.
func TestTheyGoFromRoomToRoom(t *testing.T) {
	world, _ := NewWorld(3)
	stays, crossed, visited := map[int64]int{}, 0, map[Tile]bool{}
	arrived := map[Who]bool{} // seen arriving: the first stay began before the world
	for range 20_000 {
		before := world
		var told []Event
		world, told = Step(world, Input{})
		chosen := map[Who]Tile{}
		for _, e := range told {
			if e.Kind == RoomChosen {
				chosen[e.Who] = e.Room
			}
		}
		at, stops := map[Cell]bool{}, map[Cell]bool{}
		for i, p := range world.Crew {
			was := before.Crew[i]
			if !world.Deck.Under(p.At).Walkable() {
				t.Fatalf("%+v is in a wall", p)
			}
			room, chose := chosen[p.Who]
			switch {
			case chose:
				if was.Walking() || !p.Walking() || room == was.Room || room != p.Room || p.At != was.At || p.Since != world.Tick {
					t.Fatalf("a choice from %+v to %+v", was, p)
				}
				if arrived[p.Who] {
					stays[world.Tick-was.Since]++
				}
			case was.Walking():
				if steps := len(was.Path) - len(p.Path); steps != min(4, len(was.Path)) || p.At != was.Path[steps-1] {
					t.Fatalf("a walk from %+v to %+v", was, p)
				}
				if !p.Walking() {
					arrived[p.Who], visited[p.Room] = true, true
					if world.Deck.Under(p.At) != p.Room || p.Since != world.Tick {
						t.Fatalf("a wrong arrival: %+v", p)
					}
				}
			case p.At != was.At || p.Walking() || p.Since != was.Since:
				t.Fatalf("moved without choosing: %+v to %+v", was, p)
			}
			if at[p.At] {
				crossed++
			}
			at[p.At] = true
			if stops[p.stop()] {
				t.Fatalf("two stops on %+v", p.stop())
			}
			stops[p.stop()] = true
		}
	}
	for ticks := range stays {
		if ticks < 30 || ticks > 120 {
			t.Errorf("a stay of %d minutes", ticks)
		}
	}
	if stays[30] == 0 || stays[120] == 0 || len(visited) != 4 || crossed == 0 {
		t.Errorf("shortest stays %d, longest %d, rooms %d, crossings %d", stays[30], stays[120], len(visited), crossed)
	}
}

func TestAWorldSavedOnTheWayLivesTheSame(t *testing.T) {
	world, _ := NewWorld(9)
	want, wantTold := live(world, 10_000, story)
	half, told := live(world, 5_000, story)
	raw, _ := json.Marshal(half)
	var read World
	if err := json.Unmarshal(raw, &read); err != nil {
		t.Fatal(err)
	}
	got, rest := live(read, 5_000, story)
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(append(told, rest...), wantTold) {
		t.Error("the moves differ after a save")
	}
}

func TestBoardingLeavesPeopleAlreadyThere(t *testing.T) {
	world, _ := NewWorld(1)
	if !reflect.DeepEqual(Board(world), world) {
		t.Error("the crew was changed")
	}
}

func TestWithNowhereToGoTheyStay(t *testing.T) {
	apart, _ := ParseDeck("D#G")
	single, _ := ParseDeck("DD")
	for _, deck := range []Deck{apart, single} {
		world := World{Deck: deck, Crew: []Person{{Who: Who{Robot: 1}, Room: Dormitory, Left: 1}}}
		world, told := live(world, 500, alone)
		for _, e := range told {
			if e.Kind == RoomChosen {
				t.Errorf("chose %s", e.Room)
			}
		}
		if p := world.Crew[0]; p.Walking() || p.At != (Cell{}) {
			t.Errorf("got %+v", p)
		}
	}
}
