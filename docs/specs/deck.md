# Spec: Deck

- A deck is a grid of cubes 50 cm wide, the cells: void, hull, wall, door, corridor, or a zone: dormitory,
  greenhouse, infirmary, engines, common room, brig.
- A room is all the cells of a zone, wherever they are, with walls around or without. In the open, one walks through it.
- A tile is 4 cells, 2 metres. It is a measure: nothing is made of tiles.
- One can walk on everything but walls, hull and void. Outside the grid, there is only void.
- A plan is drawn with one sign per cell (`internal/domain/deck.go`): `H` hull, `#` wall, `+` door,
  `.` corridor, `D` `G` `I` `E` `C` `P` the zones, a space for the void. A plan with an unknown sign or rows of different lengths is
  refused, with the place of the error. The deck is saved and sent in the same form.
- The first deck is 80 by 48 cells, 40 by 24 metres, its corners cut in steps of one cell: a corridor along the ship, 4
  metres wide, two rooms on each side, one door each. Every cell can be reached, and none that can be walked on is less than 2
  cells from the void.
- Its hull is all that is within 2 cells of the void, corners included. The walls inside are 1 cell thick. A door is 4 cells wide and as thick as its wall.
  It has neither common room nor brig.
- A world saved before the hull was a place of its own gets this plan when the server starts, and the same one as its target. Everyone keeps their cell and their way.

## Target

- The world keeps two plans: the deck as it is, and the target, what those aboard are to make of it. They are the same when there are no works. A player orders a target, whole (`simulation.md`).
- A target only changes zones and corridor: hull, void, walls and doors are on the same cells as on the deck.
- It is refused when its floor is in several pieces: one must be able to walk from any cell to any other. So a zone needs no wall nor door, but what is closed on all sides does. It is also refused when the
  dormitory, the greenhouse or the engines have fewer cells than people aboard: 36. The infirmary, the common room and the brig have no least size, and may not be there.
- Only the target is judged. During the works, a room may be too small for a while.
