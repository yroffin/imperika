# Spec: Admin

The page `/admin`, for the emails of `ADMIN_EMAILS` only. Someone else gets the game there, and the routes refuse them.

- **Now**: clock aboard, tick, whether a player watches, the Vigil, the system, the jump prepared or under way, and the planet the ark is
  beside, or the one it goes to and the time left, the planet chosen for the next departure, the speed, and the works: how many cells are left, and how many people are at it. It follows each tick, also when the tab is hidden.
- **Stock**: the same table as in the game (`display.md`): where the cubes of each material are. It follows each tick.
- **Technologies**: the same list as in the game (`display.md`), without the choice of the goal nor the tree. It follows each tick.
- **Aboard**: everyone, with their name or number, what they do, the cube they carry, where they are, since when they do it, and
  the hunger, fatigue and morale of the humans. It follows each tick.
- **Journal**: when, what, why, the last event first. New ones come by themselves. A button reads older ones, 200
  at a time. After a cut, the events missed come back. Who chooses a room, who goes to work and who goes to carry are hidden, unless a box is ticked.
- The last 100 000 of those choices are kept, about three days, and the last 100 000 of all the other events.
- An event about a planet names its system too. A material, a recipe or a technology that the file no longer has is told by its id, and so is a system or a planet.
- An event has a cause: it was due, a player is there, no player watches, hunger, fatigue, a low morale, loneliness or company, the works, the printers, the capsules, a capsule called back, what a printer lacks, its output that is full or a software to be found, the study, another file of the technologies or of the systems, a
  player who set the course or the speed, prepared or called off a jump, ordered works, chose a recipe, the study or its goal, stopped a capsule or let it go, had a world searched, or an intervention. The last two come with an address. Those of an intervention stand out.
- Events today: the world wakes, a day begins, a player comes or leaves, the Vigil goes, comes, is lifted or restored,
  someone chooses a room, loses their morale or has it back, the ark leaves a planet or arrives at one, a
  player chooses the next planet, takes it back, asks to leave while capsules are away, or changes the speed, a jump is prepared, called off, begins or ends,
  works are ordered, with the number of cells they change and of marks painted and rubbed out, or done, someone goes to work or to carry, a recipe or the study is chosen or taken away, a printer begins or stops, a goal is chosen or taken back, a technology is studied, the file of the technologies or the one of the systems has changed, a capsule is stopped, let go, or back with its cubes, a search is asked for, a software is found.
- **Intervene**: lift or restore the Vigil. An order is obeyed at the next tick. One that changes nothing leaves
  no event.
- **Sandbox**: lives a copy of the world for 1 to 365 days, with nobody watching, and tells the time it took, the
  clock reached, and how many events of each kind happened. The real world does not change. One at a time.
- The admin UI of PocketBase (`/_/`) also shows the journal and the accounts, to its superusers.
