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
- Its hull is all that is within 2 cells of the void, corners included. The walls inside are 1 cell thick. Its doors are 4 cells wide and as thick as their wall.
  It has neither common room nor brig.
- A world saved before the hull was a place of its own gets this plan when the server starts, and the same one as its target. Everyone keeps their cell and their way.

## Target

- The world keeps two plans: the deck as it is, and the target, what those aboard are to make of it. They are the same when there are no works. A player orders a target, whole (`simulation.md`).
- A target may change everything but hull and void, which are on the same cells as on the deck: zones, corridor, walls and doors.
- It is refused when its floor is in several pieces: one must be able to walk from any cell to any other. So a zone needs no wall nor door, but what is closed on all sides needs a door, or a gap in its wall, which is as good. It is refused for the same reason when no one could begin it: all its floor is inside walls of today, and they would stay. It is also refused when the
  dormitory, the greenhouse or the engines have fewer cells than people aboard: 36. The infirmary, the common room and the brig have no least size, and may not be there.
- Only the target is judged. During the works, a room may be too small for a while.

## Draft

- A target is drawn by strokes, up to 100, one after the other. Each goes from a cell to another, in any order, and none changes hull nor void:
  - a zone paints the floor of a rectangle. Walls and doors stay as they are;
  - the corridor clears a rectangle: zones, walls and doors become bare floor;
  - a wall is a straight line, 1 cell thick. It replaces floor and doors;
  - a door is put on a cell of wall, or in an opening of a wall.
- A door takes 4 cells of wall side by side, over the whole thickness of the wall, which must be the same for the 4, with floor on both sides, which another door is not. The cell given is one of them, as near to the middle as
  it can be. A wall that could be crossed both ways is crossed where it is thinner.
- In an opening of 4 cells at most, between two ends of wall, or an end of wall and the hull or a door, a door takes all of it, and what it lacks from the wall, on both sides alike when it can. It is as thick as the wall when it is the same at both ends, or
  one cell thick. A wider opening does not take a door: a wall makes it narrower first.
- A door that does not fit is a refusal: it is not drawn, and neither are the strokes after it. The same door, cut later by a wall or cleared in part, stays, narrower. It also stays without its wall: one walks on it as before.
- They are always applied to the present target, not to the deck: a draft made during the works adds to them.
- The server answers with the target drawn, the cells by which it differs from the present one, the square metres of each zone and of the corridor, 0.25 for a cell, and why it would be refused, if so, with the cells
  concerned: the pieces that cannot be reached, what is left of the room too small, or the cell of a door that does not fit. The target is given all the same: the next stroke may mend it, such as a door in a room closed on all sides.
- An empty draft gives the present target. More than 100 strokes, another place, a cell outside the grid, a wall that is not straight or a door of several cells are an error: no page sends them.
- A draft changes nothing: neither the world, nor its journal, nor what chance will give. The target drawn is what one orders.
