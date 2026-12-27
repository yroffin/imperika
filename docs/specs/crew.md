# Spec: Crew

- 12 humans, each with a different name, and 24 robots, numbered from 1, live aboard. All follow the same rules.
- A new world has them from the start, each in a room, on a different cell, in the middle of a stay. A world saved
  before they existed gets them the same way when the server starts, then lives what it missed.
- They stay 30 to 120 minutes in a room, then choose another one by chance, never the same: dormitory, greenhouse,
  infirmary or engines. The corridor is not a room. This is a free stay: robots know nothing else.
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
- Choosing a room is an event, with who, which room and why: it was due, hunger, fatigue or a low morale. Walking, waiting and arriving are not.
- When no other room can be reached, they stay a while more, without event.

## Needs

Humans have hunger, fatigue and morale, from 0 to 100. Robots have none.

- Hunger goes from 0 to 100 in 10 hours aboard, in 20 asleep. From 60, they go to the greenhouse and eat for 30 minutes. It
  is back to 0 at the end.
- Fatigue goes from 0 to 100 in 20 hours, and stays as it is asleep. From 80, they go to the dormitory and sleep for 8
  hours. It is back to 0 at the end. Fatigue is seen to before hunger.
- A need cuts a free stay short, never a walk, a meal nor a sleep. In the right room already, they stay on their cell: it
  is an event too.
- In a free stay, morale gains 2 points per day with another human in the room, who stays, eats or sleeps, and loses 10
  without. Robots and those who walk by are no company. Morale does not move otherwise.
- Once their morale is under 40, and until it is over 50, they choose the room with the most humans instead of one by
  chance. When they are already in it, they stay a while more, without event. Going under 40, then back over 50, is an event.
- At 100, a need waits: nobody dies nor is hurt from it. Without a way to the room they need, they live on, and try again
  at the end of their stay.
- A new world, or one saved before they had needs, draws hunger and fatigue by chance, none of them due yet, and
  starts with a morale of 70.
