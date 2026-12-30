# Spec: Deck

- A deck is a grid of cubes 50 cm wide, the cells: void, hull, wall, door, corridor, or a zone: dormitory,
  greenhouse, infirmary, engines, common room, brig. Or it is under a thing.
- A room is all the cells of a zone, wherever they are, with walls around or without. In the open, one walks through it.
- A tile is 4 cells, 2 metres. It is a measure: nothing is made of tiles.
- One can walk on everything but walls, hull, void and things. Outside the grid, there is only void.
- A plan is drawn with one sign per cell (`internal/domain/deck.go`): `H` hull, `#` wall, `+` door,
  `.` corridor, `D` `G` `I` `E` `C` `P` the zones, `T` a cell under a thing, a space for the void. A plan with an unknown sign or rows of different lengths is
  refused, with the place of the error. The deck is saved and sent in the same form.
- The first deck is 80 by 48 cells, 40 by 24 metres, its corners cut in steps of one cell: a corridor along the ship, 4
  metres wide, two rooms on each side, one door each. Every cell can be reached, and none that can be walked on is less than 2
  cells from the void.
- Its hull is all that is within 2 cells of the void, corners included. The walls inside are 1 cell thick. Its doors are 4 cells wide and as thick as their wall.
  It has neither common room nor brig.
- A world saved before the hull was a place of its own gets this plan when the server starts, and the same one as its target. Everyone keeps their cell and their way.

## Target

- The world keeps two plans: the deck as it is, and the target, what those aboard are to make of it. They are the same when there are no works. A player orders a target, whole (`simulation.md`).
- A target may change everything but hull and void, which are on the same cells as on the deck: zones, corridor, walls, doors and things.
- It is refused when its floor is in several pieces: one must be able to walk from any cell to any other. So a zone needs no wall nor door, but what is closed on all sides needs a door, or a gap in its wall, which is as good. It is refused for the same reason when no one could begin it: all its floor is inside walls of today, and they would stay. It is also refused when the
  dormitory, the greenhouse or the engines have fewer cells than people aboard: 36, and one more for each cell before a printer or on the pad of a capsule, where nobody stays. The infirmary, the common room and the brig have no least size, and may not be there. The cells under a thing are not those of a room.
- It is refused when a thing could not be used, when it has a printer or a capsule and no reserve, or when a capsule is not in the middle of a pad: without one, with one rubbed out, or with one that a wall or another thing took away.
- While no reserve can be used aboard, it is also refused when it takes away a printer that is not empty, a capsule that is away or not empty, or when it has no reserve and a robot carries a cube: nobody could empty them. The works under way end that.
- For the rest, only the target is judged. During the works, a room may be too small for a while.

## Things

- A thing stands on 4 by 4 cells, 2 metres each way. There are three kinds, 32 of them at most:
  - a reserve, the way into the stock of the ark, used from any side;
  - a printer, which has a way: the bow, the stern, port or starboard. It gives on that side, by one cell, and takes on the opposite one, by four;
  - a capsule, used from any side. What stands on the deck is its cradle: its 16 cells stay closed while the capsule is away.
- A capsule stands in the middle of a landing pad, which must be on the target: 4 cells of floor on each side. A pad without a capsule is only a mark.
- `production.md` tells what they do.
- In front of the four inputs and of the output of a printer, there must be floor, a door included. A reserve and a capsule need one cell of floor beside them.
- A thing is known by its place: moved by a cell, or turned, it is another one.

## Marks

- A mark is a sign painted on the floor, over a rectangle of cells. It changes neither the place under it nor the life aboard: nobody follows an arrow, keeps to a walkway or avoids a landing pad without a capsule.
- There are four kinds:
  - an arrow, 2 by 4 cells, long the way it points to: the bow, the stern, port or starboard;
  - a line, 1 cell wide and 2 to 80 long, along x or z;
  - a walkway, a rectangle of 2 to 80 cells each way;
  - a landing pad, 12 by 12 cells, 6 metres.
- The world keeps one list of them, 500 at most, in the order they were painted: they may cover each other, and the last one is on top.
- They go with the target: all their cells can be walked on there, doors included, but for those of a capsule in the middle of a pad. A mark shows on the deck as soon as all its cells can be walked on there too: where a wall is still to be taken away, it waits for the works.

## Draft

- A target, its things and its marks are drawn by strokes, up to 100, one after the other. Most go from a cell to another, in any order, and none changes hull nor void:
  - a zone paints the floor of a rectangle. Walls and doors stay as they are;
  - the corridor clears a rectangle: zones, walls and doors become bare floor, and so does each thing it touches, whole, also outside of the rectangle;
  - a wall is a straight line, 1 cell thick. It replaces floor and doors;
  - a door is put on a cell of wall, or in an opening of a wall;
  - a thing is placed on 4 by 4 cells of zone or corridor;
  - a mark is painted, over those already there;
  - rubbing out takes away each mark that a rectangle touches, whole, and nothing else.
- Zones, walls and doors leave the things: they go around.
- Zones, the corridor and doors keep the marks. A wall and a thing take away those they cover, whole, and for good: they do not come back with the floor. Only a capsule leaves the pad it stands in the middle of.
- A mark on a cell that cannot be walked on, in the plan left by the strokes before, or one past 500, is a refusal like a door that does not fit. So is a thing on something else than floor, a door included, or one past 32.
- A door takes 4 cells of wall side by side, over the whole thickness of the wall, which must be the same for the 4, with floor on both sides, which another door is not. The cell given is one of them, as near to the middle as
  it can be. A wall that could be crossed both ways is crossed where it is thinner.
- In an opening of 4 cells at most, between two ends of wall, or an end of wall and the hull or a door, a door takes all of it, and what it lacks from the wall, on both sides alike when it can. It is as thick as the wall when it is the same at both ends, or
  one cell thick. A wider opening does not take a door: a wall makes it narrower first.
- A door that does not fit is a refusal: it is not drawn, and neither are the strokes after it. The same door, cut later by a wall or cleared in part, stays, narrower. It also stays without its wall: one walks on it as before.
- Strokes are always applied to the present target and its marks, not to the deck: a draft made during the works adds to them.
- The server answers with the target drawn, its marks, whether anything changes, the cells by which it differs from the present one, the square metres of each zone and of the corridor, 0.25 for a cell, and why it would be refused, if so, with the cells
  concerned: the pieces that cannot be reached, what is left of the room too small, the cell of a door that does not fit, those under a mark that cannot be walked on, those in the way of a thing or closed in front of it, the printers and capsules without a reserve, the capsules without a pad, or those things that are not empty. The target is given all the same: the next stroke may mend it, such as a door in a room closed on all sides.
- An empty draft gives the present target. More than 100 strokes, another place, a cell outside the grid, a wall that is not straight, a door of several cells, a thing with a wrong way or a mark of another size than its kind are an error: no page sends them.
- A draft changes nothing: neither the world, nor its journal, nor what chance will give. The target drawn, with its marks, is what one orders.
