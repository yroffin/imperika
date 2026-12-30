# Spec: Simulation

- There is one world per server. It lives whether someone watches or not, and everyone sees the same.
- The world advances by ticks. One tick is one minute aboard and lasts one real second: a day aboard lasts
  24 real minutes. There is no pause nor speed.
- A new world starts on day 1 at 00:00, at the first start of the server.
- The world and its journal are saved together every 10 seconds, and when the server stops.
- Back after a stop, the server lives the ticks it missed, as if nobody had been watching. Beyond 7 days, the
  rest is lost.
- When the clock of the machine is set back, the world waits for it.
- A saved world that cannot be read stops the start: it is never replaced by a new one. So does another server
  already running on the same world.
- The same seed, presences, orders and files, the one of the technologies (`production.md`) and the one of the systems, give the same world. The journal holds them all, but for the files, which it tells apart.

## Works

- The deck comes to its target by the works of those aboard (`crew.md`): under the Vigil, on the way and during a jump, whether someone watches or not. What is left to do is always what differs between the two plans: no list
  is kept. A server that comes back lives the works it missed.
- A player orders a target, most often the one of a draft (`deck.md`), at any time. It is obeyed at the next tick and changes nothing of the deck by itself. It holds the things too, which are built and taken away like walls. The last one wins, as a whole: the works of the one before that are no longer needed are not done, and those already done
  are undone if the new one wants it.
- The order holds the marks on the floor too, all of them, and the last one wins for them as well. Nobody paints them: they are there at once, or as soon as their floor is. An order that only changes marks starts no works, and does not tell their end.
- An order whose target or marks cannot be for this deck is refused at once. One that is refused by the rules of `deck.md`, or that changes neither the target nor the marks, changes nothing and leaves no event.
- Nothing limits the works: neither the stock (`production.md`), nor a number of cells. Technologies make those of walls, doors and things shorter. A zone of 100 cells takes a little more than a minute of real time, and the same one with walls and a door around, two.
- The order is an event, with the player, the target, the number of cells by which it differs from the one before, the marks, and how many were painted and rubbed out. So is the end of the works, at the tick when the deck becomes the target.
- What is taken away can be made again, and nobody can be hurt: the works do not ask the Vigil.

## What is to be decided

- The server lists what waits for a choice of the players, one line for each kind, in this order:
  - the next course: beside a planet, with no planet chosen and no jump asked for;
  - a search: a capsule could search the forgotten world beside the ark (`production.md`), nobody has asked for it, no jump nor departure is asked for, and the capsule would be back before the ark is due to leave, once it has ended the trip it is on. With the planet, and the first capsule that could;
  - the recipe: printers do nothing, for they have none. With how many, the first of them, and its zone when it is alone: the one of most of the cells beside it;
  - the goal: printers study, and no goal is chosen. With how many;
  - the study: something could be studied now for the goal, and no printer is set to study. With the goal.
- A printer or a capsule to be taken away is not counted.
- It is the same list for all the players. A line goes as soon as the choice is made, by anyone, or when there is nothing to choose any more. It is found again from the world, for the pages that are open: it is neither saved nor told in the journal, and nothing aboard waits for it.

## The systems

- Where the ark can go is in one file, `config/systems.yaml`: each star, with its size, its distance to the Sun and its colour; its place in the sky; and its planets, from the closest to the farthest, with their orbits, their sizes, what is gathered there and how they look. Their names are in it too. This spec
  tells the rules, and what the file of the game gives today.
- Another value or one more planet is only a change of the file. One more system also needs its sky (`display.md`). The file is read, replaced and noted in the journal as the one of the technologies (`production.md`), with `SYSTEMS_FILE`.
- A file with a mistake stops the start, and tells which, with its line. Refused:
  - an unknown field, a colour that is not one, no name, an id twice in its list or not made of a to z, 0 to 9 and _;
  - no system; one with fewer than 2 planets or more than 8, with planets that are not from the closest to the farthest, or without a place in the sky;
  - a size, a distance, a period or a date that is not above 0; a period under 9 days, which the ark could not follow; a planet closer to its star than 15 of its radii;
  - a planet whose distance and period do not fit those of the first one of its star, by the law of Kepler within 2 %: it finds a wrong digit;
  - no material held by a planet, more than two, twice the same, or one that is not a raw one of the file of the technologies.
- So does a file without a system or a planet that the saved world still uses: it tells which, and where. It may be where the ark is, comes from or goes to, the voyage before, the course chosen, the jump prepared, or the trip of a capsule.
- So does, when the server has pages, a system whose sky they do not have.
- A saved world goes on with a changed file. Its voyage keeps its ticks. A capsule away brings what it left for, and the next one follows the new file. An orbit that changed only moves what is seen.
- A new world starts in the first system of the file, beside its first planet, as if it came from the second one.

## Voyage

- The ark is in a real system. The file of the game has two: the star HD 110067, 105 light-years from the Sun, and its six planets, named b to g from
  the closest to the farthest; the star HD 136352, 48 light-years from the Sun, and its three planets, b to d. The rules are the same in all. A world starts at HD 110067.
  The ark never lands nor enters an atmosphere.
- It stays 5 days beside a planet, then takes 2 days to reach another at cruise: 2 hours and 48 minutes of real time in all. Watched
  or not, it goes on alone: nothing aboard depends on where the ark is.
- **Course**: a player may choose the next planet, among the others of the system than the one the ark is beside, or goes to. They may
  change it or take it back until the departure. During a voyage, the choice is for the stop after: nothing changes the voyage
  under way. At the departure the choice is used up. Without one, the planet is drawn by chance.
- **Leaving at once**: a player may, once a planet is chosen and 30 minutes aboard have passed beside the present one: 30 seconds of real time. Nothing else shortens a
  stay. When capsules are away (`production.md`), they turn back, and the ark leaves at the tick when the last one is back: 1 hour aboard at most, 1 minute of real time. Until then, taking the choice back
  calls it off, and so does another choice. A search asked for and not begun is dropped when the ark leaves, whatever the cause. Asking for it is an event, with the planet chosen and the player, only when the ark has to wait.
- **Speed**: a whole voyage takes 4 days when slow, 2 at cruise, 1 when fast and 6 hours when ultra: 96, 48, 24 and 6 minutes of real time. A player may
  set it, beside a planet as well as on the way. It stays for the next voyages, until someone changes it. A new world is at cruise. Only the ark
  changes its speed: time aboard, stays, needs and steps do not.
- On the way, a change only acts on what is left of the voyage: 1 day left at cruise becomes 12 hours when fast, 2 days when slow, in whole
  minutes aboard.
- On the way, it is not possible in the first hour of the voyage, when the bow turns; nor less than 1 hour after the last change of this
  voyage, for the engines; nor when less than 2 hours are left, or would be left. Then one waits for the arrival. Beside a planet, nothing limits it.
- There is one choice of course and one speed for all, kept when the players leave and when the server stops. The last order wins.
- A player acts by an order, obeyed at the next tick. One about the course tells for which stop it is, and leaving at once also
  tells to which planet: when the ark has left meanwhile, or the choice has changed, it does nothing. A change of speed on the way moves the
  arrival, not the stop. An order that changes nothing leaves no event.
- Leaving and arriving are events, with the planet left or reached and its system. Their cause: it was due, or a player for a departure at
  once. Choosing and taking back are events too, with the planet and the player, and so is a change of speed, with the speed and the player.
- A new world starts beside planet b, and leaves 5 days later. So does a world saved before there were voyages, 5 days
  after the tick it was saved at: it loses nothing.
- The world only knows its system, the jump asked for and when the engines will be ready for another, and its last two voyages: from which planet, to which one, and the ticks of departure and arrival, the changes of speed of the last one, the speed, and the planet chosen for the next one. Where the
  ark, the star and the planets are is computed from the tick to be shown, never saved, and no rule uses it.

### Jump

- Players may take the ark to another system of the file, and back. It never goes there alone. A jump is asked for beside a planet, at any time of the stay. The first one is possible
  at once; then the engines need 12 hours aboard after each arrival, 12 minutes of real time, or less with a technology (`production.md`). A rest that began ends as it was to.
- It is prepared for 30 minutes aboard, 30 seconds of real time, or as long as the capsules away need to come back, 1 hour at most. Any player may call it off meanwhile, and prepare another at once. Then it lasts 30 minutes more, and nothing stops it.
- From the order to the arrival, the course, the speed and the departure cannot be changed. A departure that was due waits: called off, the ark leaves at once, or as soon as its capsules are back. If the jump begins, that departure is dropped, and so are
  the planet chosen and a search asked for and not begun.
- The ark arrives beside the farthest planet of the system it goes to, at the speed it had, without a planet chosen. It stays there 5 days, as anywhere.
- Life aboard, needs and the Vigil go on as if nothing happened.
- Preparing, calling off, beginning and arriving are events. The first two have the system to reach and the player; the others were due, with the planet and the system left or reached.
- An order about a jump tells for which stop it is, like those about the course.

### Where things are

- The planets go around the star on round orbits, all in one plane, each at its real distance and pace. Day 1 at 00:00 is the
  Julian date (BJD) 2 459 640. The Sun is in that plane: each planet passes between its star and the Sun at its real dates.
- The deck lies in that plane: the star and the far planets are always at the height of its horizon.
- Beside a planet, the ark goes around it in that same plane, at 12 radii from its centre, in 8 hours aboard, 8 minutes of real time: three quarters of a degree per second. It is the same for
  all planets, and goes the way they go around their star. A stay of 5 days is a little less than 15 turns.
- In orbit, the bow follows the way of the ark, and its left side is towards the centre of the planet, which is always right on the left, level with the deck. The stars, the star and the other planets
  turn around the ship. One sees the lit side of the planet, then its dark one, and the star passes behind it at each turn.
- The ark comes with its bow along its voyage, and the planet to reach on its left, 25 degrees under the horizon. In 1 hour aboard, it goes down
  to the plane of the planets, always at 12 radii and without leaning, and its pace around grows from nothing. It is the same in a new world and after a jump. It goes on as long as the ark is there, also while capsules come back or a jump is prepared, and after one is called off.
- At the departure, the ark leaves from where it is around the planet, also when it is still going down. Its way around dies out in 30 minutes aboard, while the bow turns, the short way, to
  the line the ark will follow at the arrival. It goes up from the plane of the planets in the first 20 of them. The planet to reach is aside at first, and comes ahead on the way.
- When the planet to reach is on the other side of the one it leaves, the ark passes over that one, which grows for a while: never closer than 5 of its radii.
- The ark is on the straight line between the two planets, which moves with them: so it leaves one and joins the other gently,
  although they never stop. When that line passes within 3 radii of the centre of the star, about once in 20, it is bent
  around it. The bow does not follow the bend.
- After a change of speed, the ark goes on from where it is, and joins its new pace, way and bow in 30 minutes aboard: the planets move,
  so another arrival is another place to reach. Near the star, it goes on around it by the same side, never within 3 radii.
- On the way, the ark is above the plane of the planets, by more than 3 radii of any of them: none is ever in the way.
