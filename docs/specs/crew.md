# Spec: Crew

- 12 humans, each with a different name, and 24 robots, numbered from 1, live aboard. All follow the same rules.
- A new world has them from the start, each in a room, on a different cell, in the middle of a stay. A world saved
  before they existed gets them the same way when the server starts, then lives what it missed.
- They stay 30 to 120 minutes in a room, then choose another one by chance, never the same: dormitory, greenhouse,
  infirmary or engines. The corridor is not a room.
- They walk to a cell of that room drawn by chance, where nobody stops nor is going to stop. The way is the shortest
  one, from cell to cell, never diagonal, never through a wall. It is computed when they choose, and again when it is
  blocked.
- Every page receives everyone aboard, and where each one was after each step of the last tick.
- They walk 4 cells per tick, one step each in turn.
- A cell holds one person, walking or not, and two people face to face never swap their cells. When the next cell is
  taken, they go the shortest way around those who are there. Without one, they wait on their cell, and try again at the
  next step. Nobody has priority.
- After 5 ticks without a step, they go through who is in the way, until they part. It is rare: a few walks in 100 000.
  Two people already on the same cell part in the same way.
- Choosing a room is an event, with who and which room. Walking, waiting and arriving are not.
- When no other room can be reached, they stay a while more, without event.
