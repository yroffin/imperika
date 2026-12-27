# Spec: Deck

- A deck is a grid of cubes 50 cm wide, the cells: void, wall, door, corridor, or one of four rooms (dormitory,
  greenhouse, infirmary, engines).
- A tile is 4 cells, 2 metres. It is a measure: nothing is made of tiles.
- One can walk on everything but walls and void. Outside the grid, there is only void.
- A plan is drawn with one sign per cell (`internal/domain/deck.go`): `#` wall, `+` door, `.` corridor,
  `D` `G` `I` `E` the rooms, a space for the void. A plan with an unknown sign or rows of different lengths is
  refused, with the place of the error. The deck is saved and sent in the same form.
- The first deck is 80 by 48 cells, 40 by 24 metres, its corners cut in steps of one cell: a corridor along the ship, 4
  metres wide, two rooms on each side, one door each. Every cell can be reached, and none that can be walked on is less than 2
  cells from the void.
- Its hull is 2 cells thick, the walls inside 1 cell. A door is 4 cells wide and as thick as its wall.
- A world saved with the older plan, in tiles, gets this one when the server starts. Everyone keeps their cell and their way.
