# Spec: Crew

- 12 humans, each with a different name, and 24 robots, numbered from 1, live aboard. All follow the same rules.
- A new world has them from the start, each in a room, on a different cell, in the middle of a stay. A world saved
  before they existed gets them the same way when the server starts, then lives what it missed.
- They stay 30 to 120 minutes in a room, then choose another one by chance, never the same: dormitory, greenhouse,
  infirmary, engines or common room, among those of the deck that have a free cell. Nobody chooses the brig, and the corridor is not a room. This is a free stay: but for the works and the cubes to carry (`production.md`), robots know nothing else.
- They walk to a cell of that room drawn by chance, where nobody stops, is going to stop, nor works, never before a printer nor on the pad of a capsule. The way is the shortest
  one, from cell to cell, never diagonal, never through a wall. It is computed when they choose, and again when it is
  blocked.
- Every page receives everyone aboard, and where each one was after each step of the last tick.
- They walk 4 cells per tick, one step each in turn.
- A cell holds one person, walking or not, and two people face to face never swap their cells. When the next cell is
  taken, they go the shortest way around those who are there. Without one, they wait on their cell, and try again at the
  next step. Nobody has priority.
- After 5 ticks without a step, they go through who is in the way, until they part. It is rare: a few walks in 100 000.
  Two people already on the same cell part in the same way.
- Choosing a room is an event, with who, which room and why: it was due, hunger, fatigue, a low morale, the works, or a printer or a capsule that needs the place. Walking, waiting and arriving are not.
- When no other room can be reached, they stay a while more, without event.

## Works

Humans and robots bring the deck to its target, cell by cell (`simulation.md` tells how it is ordered).

- At the end of a free stay or of a work, they see to their needs, then look for the company a low morale lacks, then, for a robot, for a cube to carry, then take a work, and choose a room only when there is none for them. An order interrupts nobody
  by itself.
- A work is one cell that differs from the target. What is there is taken away first, down to the corridor: in 2 minutes for a zone, 15 for a wall, a door or a cell of a thing. Then what is wanted is made: in 4 minutes for a zone, 30 for a wall, a door or a cell of a thing. Technologies make the 15 and the 30 shorter (`production.md`), for the works begun once they are known. They are two works, and nothing is ever made over something else: a wall that becomes a door is bare floor in between.
- They take the nearest one, by the steps to walk, where nobody else stands, is going to stop nor works. They stand on the cell beside it, not across a corner, where nobody else is either. The time counts once they are there.
- The floor never changes under anybody: at the end of the time, the work waits as long as someone is on the cell, or passes on it.
- The floor is always in one piece: a wall or a cell of a thing that would close the last way to somewhere is not begun, those being made by others counted as there already. It waits for the door or the gap, and the other works go on.
- Nor is a wall or a cell of a thing begun before a printer, on the last cell of floor beside a reserve or a capsule, or on the last one from where to take away what is next to it.
- A thing is only begun once any other one in its way is gone, whole.
- A printer is only taken away once it is empty, and a capsule once it is back and empty. The last reserve that can be used stays until those to be taken away are, and until no robot carries a cube when the target has no reserve.
- Those whose way goes through a new wall or thing get another one, to the same cell.
- Who stays freely on a cell to be changed leaves it at once: most often to work on it from the cell beside, otherwise for another room, because of the works. A meal or a sleep goes to its end.
- To stop somewhere, a cell that is not to be changed comes first, and another one only when there is none. In the right room already, but on a cell to be changed, they go to another cell of it if one is not.
- When the target changes, who is at a work that is no longer needed, or that would make something else, stops at once, on the way too, and looks again.
- For the morale, who works is as who walks: they neither gain nor lose, and are no company. A low morale does not make them wait for company in the corridor, nor on a cell to be changed.
- Going to work is an event, when they were doing something else: not each cell.

## Needs

Humans have hunger, fatigue and morale, from 0 to 100. Robots have none.

- Hunger goes from 0 to 100 in 10 hours aboard, in 20 asleep. From 60, they go to the greenhouse and eat for 30 minutes. It
  is back to 0 at the end.
- Fatigue goes from 0 to 100 in 20 hours, and stays as it is asleep. From 80, they go to the dormitory and sleep for 8
  hours. It is back to 0 at the end. Fatigue is seen to before hunger.
- A need cuts a free stay short, never a walk, a meal, a sleep nor a work. In the right room already, they stay on their cell: it
  is an event too.
- In a free stay, morale gains 2 points per day with another human in the room, who stays, eats or sleeps, and loses 10
  without. Robots, and those who walk by or work, are no company. Morale does not move otherwise.
- Once their morale is under 40, and until it is over 50, they choose the room with the most humans instead of one by
  chance. When they are already in it, they stay a while more, without event. Going under 40, then back over 50, is an event.
- At 100, a need waits: nobody dies nor is hurt from it. Without a way to the room they need, they live on, and try again
  at the end of their stay.
- A new world, or one saved before they had needs, draws hunger and fatigue by chance, none of them due yet, and
  starts with a morale of 70.
