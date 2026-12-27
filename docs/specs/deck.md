# Spec: Deck

- A deck is a grid of big cubes, the tiles, 2 metres wide: void, wall, door, corridor, or one of four rooms
  (dormitory, greenhouse, infirmary, engines).
- The floor of a tile holds 4 by 4 small cubes, the cells, 50 cm wide. A cell is of the kind of its tile.
- One can walk on everything but walls and void. Outside the grid, there is only void.
- A plan is drawn with one character per tile (`internal/domain/deck.go`): `#` wall, `+` door, `.` corridor,
  `D` `G` `I` `E` the rooms, a space for the void. A plan with an unknown character or rows of different lengths is
  refused, with the place of the error.
- The first deck is 20 by 12 tiles, 80 by 48 cells: a corridor along the ship, two rooms on each side, one door
  each. Every tile can be reached, and none that can be walked on touches the void.
