package domain

import (
	"encoding/json"
	"reflect"
	"slices"
	"testing"
)

func alone(int64) Input { return Input{} }

func TestANewWorldHasItsPeople(t *testing.T) {
	for seed := range uint64(50) {
		world, _ := newWorld(seed)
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
	world, _ := newWorld(3)
	stays, visited := map[int64]int{}, map[Place]bool{}
	arrived := map[Who]bool{} // seen arriving: the first stay began before the world
	for range 20_000 {
		before := world
		var told []Event
		world, told = Step(world, Input{})
		chosen, needed := map[Who]Place{}, map[Who]bool{}
		for _, e := range told {
			if e.Kind == RoomChosen {
				chosen[e.Who], needed[e.Who] = e.Room, e.Why == ByHunger || e.Why == ByFatigue
			}
		}
		stops := map[Cell]bool{}
		for i, p := range world.Crew {
			was := before.Crew[i]
			if !world.Deck.Under(p.At).Walkable() {
				t.Fatalf("%+v is in a wall", p)
			}
			room, chose := chosen[p.Who]
			switch {
			case chose && needed[p.Who] && room == was.Room:
				if p.Walking() || p.Task == "" || p.At != was.At || p.Since != world.Tick {
					t.Fatalf("a need seen to on the spot, from %+v to %+v", was, p)
				}
			case chose:
				if was.Walking() || !p.Walking() || room == was.Room || room != p.Room || p.At != was.At || p.Since != world.Tick {
					t.Fatalf("a choice from %+v to %+v", was, p)
				}
				if arrived[p.Who] && !p.Who.Human() { // a need cuts the stay of a human
					stays[world.Tick-was.Since]++
				}
			case was.Walking():
				if len(p.Walked) != 4 && p.Walking() || p.Walked[len(p.Walked)-1] != p.At {
					t.Fatalf("a walk from %+v to %+v", was, p)
				}
				cell := was.At
				for _, next := range p.Walked {
					if far(cell, next) > 1 || !world.Deck.Under(next).Walkable() {
						t.Fatalf("a step from %+v to %+v", cell, next)
					}
					cell = next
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
	if stays[30] == 0 || stays[120] == 0 || len(visited) != 4 {
		t.Errorf("shortest stays %d, longest %d, rooms %d", stays[30], stays[120], len(visited))
	}
}

func far(a, b Cell) int { return max(a.X-b.X, b.X-a.X) + max(a.Z-b.Z, b.Z-a.Z) }

// Every step of 100 days, looking at each pair on the same cell or swapping their cells.
func TestNobodyWalksThroughAnybody(t *testing.T) {
	t.Parallel()
	type walk struct {
		who   Who
		since int64
	}
	world, _ := newWorld(11)
	walks, through, longest, waits := 0, map[walk]bool{}, 0, 0
	at := make([]Cell, len(world.Crew))
	was := make([]Cell, len(world.Crew))
	for i, p := range world.Crew {
		at[i] = p.At
	}
	for range 100 * TicksPerDay {
		before := world.Crew
		world, _ = Step(world, Input{})
		for i, p := range world.Crew {
			if p.Walking() && !before[i].Walking() {
				walks++
			}
			if p.Walking() {
				longest = max(longest, int(world.Tick-p.Since))
			}
		}
		for step := range CellsPerTick {
			copy(was, at)
			for i, p := range world.Crew {
				if step < len(p.Walked) {
					at[i] = p.Walked[step]
					if at[i] == was[i] {
						waits++
					}
				}
			}
			for i := range at {
				for j := range i {
					if at[i] == at[j] || at[i] == was[j] && at[j] == was[i] {
						for _, k := range []int{i, j} {
							if before[k].Walking() {
								through[walk{world.Crew[k].Who, before[k].Since}] = true
							}
						}
					}
				}
			}
		}
	}
	t.Logf("%d walks, %d through someone, %d steps waited, the longest walk took %d ticks", walks, len(through), waits, longest)
	if walks < 50_000 || len(through)*1000 >= walks {
		t.Errorf("%d walks out of %d went through someone", len(through), walks)
	}
	if longest > 60 {
		t.Errorf("a walk of %d ticks: someone was blocked", longest)
	}
}

// meeting is a passage of 16 by 4 cells.
func meeting(crew ...Person) World {
	deck := tiled("D..G")
	return World{Lore: lore, System: HD110067, Deck: deck, Target: deck, Crew: crew}
}

func walker(robot int, from Cell, to ...Cell) Person {
	return Person{Who: Who{Robot: robot}, At: from, Room: Greenhouse, Path: to}
}

func standing(robot, x, z int) Person {
	return Person{Who: Who{Robot: robot}, At: Cell{x, z}, Room: Dormitory, Left: 1000}
}

func TestTwoPeopleFaceToFaceGoAround(t *testing.T) {
	path := func(from, to int) (cells []Cell) {
		for x := from; x != to; {
			x += (to - from) / max(to-from, from-to)
			cells = append(cells, Cell{x, 1})
		}
		return cells
	}
	world := meeting(walker(1, Cell{2, 1}, path(2, 12)...), walker(2, Cell{12, 1}, path(12, 2)...))
	was := [2]Cell{world.Crew[0].At, world.Crew[1].At}
	for range 5 {
		world, _ = Step(world, Input{})
		a, b := world.Crew[0].Walked, world.Crew[1].Walked
		for step := range min(len(a), len(b)) {
			now := [2]Cell{a[step], b[step]}
			if now[0] == now[1] || now == [2]Cell{was[1], was[0]} {
				t.Fatalf("they went through each other: %v then %v", was, now)
			}
			was = now
		}
	}
	if (world.Crew[0].At != Cell{12, 1}) || (world.Crew[1].At != Cell{2, 1}) {
		t.Errorf("they did not arrive: %+v", world.Crew)
	}
}

func TestOneBlockedWaitsThenGoesThrough(t *testing.T) {
	wall := []Person{standing(2, 6, 0), standing(3, 6, 1), standing(4, 6, 2), standing(5, 6, 3)}
	world := meeting(append([]Person{walker(1, Cell{5, 1}, Cell{6, 1}, Cell{7, 1}, Cell{8, 1})}, wall...)...)
	for tick := range Patience {
		var told []Event
		if world, told = Step(world, Input{}); world.Crew[0].At != (Cell{5, 1}) || len(told) != 0 {
			t.Fatalf("tick %d: it must wait, and say nothing: %+v, %+v", tick, world.Crew[0], told)
		}
	}
	if world, _ = Step(world, Input{}); world.Crew[0].At != (Cell{8, 1}) {
		t.Errorf("it must go through: %+v", world.Crew[0])
	}
	// When someone leaves first, there is no need to.
	world = meeting(append([]Person{walker(1, Cell{5, 1}, Cell{6, 1}, Cell{7, 1}, Cell{8, 1})}, wall...)...)
	world, _ = Step(world, Input{})
	world.Crew[4].At = Cell{0, 0}
	world, _ = Step(world, Input{})
	if walked := world.Crew[0].Walked; !slices.Contains(walked, Cell{6, 3}) && !slices.Contains(walked, Cell{5, 3}) {
		t.Errorf("it must take the free cell: %+v", world.Crew[0])
	}
}

func TestPeopleOnTheSameCellPart(t *testing.T) {
	path := []Cell{{6, 1}, {7, 1}, {8, 1}, {9, 1}, {10, 1}}
	world := meeting(walker(1, Cell{5, 1}, path...), walker(2, Cell{5, 1}, path[:4]...))
	world, _ = Step(world, Input{})
	if a, b := world.Crew[0], world.Crew[1]; a.At == b.At || a.At == (Cell{5, 1}) || b.At == (Cell{5, 1}) {
		t.Errorf("they are still together: %+v, %+v", a, b)
	}
}

func TestAWorldSavedOnTheWayLivesTheSame(t *testing.T) {
	world, _ := newWorld(9)
	want, wantTold := live(world, 10_000, story)
	half, told := live(world, 5_000, story)
	raw, _ := json.Marshal(half)
	read := World{Lore: lore}
	if err := json.Unmarshal(raw, &read); err != nil {
		t.Fatal(err)
	}
	got, rest := live(read, 5_000, story)
	if !reflect.DeepEqual(got, want) || !reflect.DeepEqual(append(told, rest...), wantTold) {
		t.Error("the moves differ after a save")
	}
}

func TestBoardingLeavesPeopleAlreadyThere(t *testing.T) {
	world, _ := newWorld(1)
	if !reflect.DeepEqual(Board(world), world) {
		t.Error("the crew was changed")
	}
}

func TestWithNowhereToGoTheyStay(t *testing.T) {
	apart := tiled("D#G")
	single := tiled("DD")
	for _, deck := range []Deck{apart, single} {
		world := World{Lore: lore, System: HD110067, Deck: deck, Target: deck, Crew: []Person{{Who: Who{Robot: 1}, Room: Dormitory, Left: 1}}}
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
