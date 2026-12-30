# ADR 0016: Walls on the small cubes

Status: accepted (2026-12-27). Replaces ADR 0011.

## Context
Walls, doors and the edge of the ship were made of cubes of 2 metres: walls as thick as a corridor is half wide, and
an edge in large steps. Paths were already searched on cubes of 50 cm.

## Decision
- The small cube, a cell, is 50 cm wide. All that the deck holds is on it: walls, doors, rooms, people, robots, things.
- The big cube, a tile, is 4 cells wide, 2 metres. It is only a measure: the unit of the 3D view, the strong lines of
  the floor, the pace of a walk. Nothing is made of tiles any more.
- A deck is saved and sent as rows of signs, one per cell, as its plan is written: 4 KB instead of 45 KB with words.
  The page gets the meaning of the signs from the generated contract.

## Consequences
- The first deck has 3 840 cells, all drawn in one draw call. Looking for a path costs what it did.
- A cube of 2 metres may hold wall and floor: air will be counted by room, not by tile, and a breach will be in cells of
  wall.
- Building cell by cell would be tedious: it may follow the tiles for the player, without the deck knowing it.
- A world saved before gets the new plan: no one could change the old one, and all its floor is still floor.
- A world born before cannot be replayed from its birth: rooms have more cells to draw from.
- Rejected: walls on the lines between tiles, which leaves the edge in steps of 2 metres; thin walls only on the
  screen, where people would stop before nothing; cells of 12 cm, 61 440 for one deck.
