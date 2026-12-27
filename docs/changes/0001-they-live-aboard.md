# Change 0001: They live aboard

Goal: people and robots go from room to room, seen in the admin before being drawn.
Specs: crew.md (new), admin.md.

Acceptance criteria:
1. A new world has 12 humans, each with a different name, and 24 numbered robots, on different walkable cells.
2. Each chooses a room, walks there, stays 30 to 120 minutes, then chooses another one.
3. A path is the shortest one, cell by cell, never diagonal, never through a wall. It is computed once.
4. Walking covers 4 cells, one tile, per tick. Several may cross on the same cell.
5. Choosing a room is an event: who, which room. Walking is not.
6. The admin has the list of everyone: name, what they do, where, since when. It follows the news.
7. The same seed gives the same moves after 10 000 ticks, also from the journal and from a world saved.
8. A world saved before this change gets its people at the next start, and loses nothing.
9. The sandbox lives 100 days in less than 5 seconds.

Out of scope: the 3D view, needs, batteries, trades, orders given to someone.
