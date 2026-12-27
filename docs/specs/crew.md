# Spec: Crew

- 12 humans, each with a different name, and 24 robots, numbered from 1, live aboard. All follow the same rules.
- A new world has them from the start, each in a room, on a different cell, in the middle of a stay. A world saved
  before they existed gets them the same way when the server starts, then lives what it missed.
- They stay 30 to 120 minutes in a room, then choose another one by chance, never the same: dormitory, greenhouse,
  infirmary or engines. The corridor is not a room.
- They walk to a cell of that room drawn by chance, where nobody stops nor is going to stop. The way is the shortest
  one, from cell to cell, never diagonal, never through a wall. It is computed once, when they choose.
- Every page receives everyone aboard, and the cells each one walked during the last tick.
- They walk 4 cells per tick. Several may cross on the same cell.
- Choosing a room is an event, with who and which room. Walking and arriving are not.
- When no other room can be reached, they stay a while more, without event.
