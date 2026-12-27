# ADR 0011: Two sizes of cubes

Status: superseded by ADR 0016 (2026-12-27)

## Context
One size of cube is too coarse for people, furniture and machines, and a finer one for everything would make walls
and air heavy to compute and to draw.

## Decision
- The big cube, a tile, is 2 metres wide: walls, rooms, doors, air, breaches.
- The small cube, a cell, is 50 cm wide: people, robots, furniture, machines. A tile has 4 by 4 of them on its floor,
  and 4 levels in height when something needs it: 64 in volume.
- Walls and floors are drawn as big cubes. Only things are drawn as small ones.

## Consequences
- The first deck has 240 tiles and 3 840 cells: small enough to look for a path in.
- A person takes one cell, a door is four wide: two can cross.
- Walking covers several cells per tick, or crossing the ship would take minutes.
- Rejected: 16 cells per side (61 440 for one deck, for details of 12 cm nobody sees).
