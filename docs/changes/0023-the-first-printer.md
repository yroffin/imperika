# Change 0023: The first printer, how it works

Goal, scope and the 16 criteria are in `0023-the-first-printer.fr.md`: this file does not repeat them. It settles what they leave open, for whoever writes the
code. Both files are deleted before the last commit of the change. "C10" is criterion 10.

## 1. Where this departs from the brief

To accept or refuse before the code: the rest follows from them.

1. **One more refusal (C10).** "Whatever the order, it is always reached" cannot hold as written. While the last reserve is being replaced by another, none serves aboard. An order received
   then may ask to put the new reserve where a printer full of cubes stands: the printer waits for a reserve to be emptied, the reserve waits for the place of the printer, for ever. So, **while no
   reserve serves aboard**, an order is refused when it takes away a printer that is not empty, or when it has no reserve while a robot carries a cube. It lasts the time to build a reserve. Every order
   accepted is reached.
2. **Printers to be taken away come first (C8).** Robots empty them before anything else, and only then take "the nearest first". Otherwise the works could wait behind printers that are always nearer.
3. **A room is counted without the cells in front of a printer (C9).** Nobody may stay there, so they do not count among the 36 cells that the dormitory, the greenhouse and the engines need.
4. **A printer serves once whole and once its 5 cells in front are floor (C3).** With its output still behind an old wall, it would make cubes that nobody can fetch.
5. **Part 2 needs the recipes (C11) and the state of a printer (C13)**: without them, nothing is to be carried. They move from part 3 to part 2.
6. **The base is v0.22**, not v0.21: change 0022, the marks, is in the working tree, and is to be committed first.

## 2. Things (`domain`)

- `Thing{Kind, At, Way}`: `reserve` or `printer`; `At` is the corner with the smallest x and z; `Way` is one of the four of an arrow for a printer, `NoWay` for a reserve. `ThingWide` = 4, `MostThings` = 32.
- `Deck` gains `Things`, by rows, empty when there is none. `Place` gains `thing`, sign `T`, which cannot be walked on: `Path`, `joined` and `cuts` then know it as they
  know a wall.
- In a target, the 16 cells of each thing are `T`, there is no other `T`, and no cell has two things. `MayBecome` checks it, with the kinds, the ways and the number: otherwise 400, as today.
- On the deck, a thing is listed from its first cell made to its last one taken away. It is **whole** when its 16 cells are `T`.
- Two things are the same when kind, corner and way are. Moved by a cell or turned, it is another one: the first is taken away, the second is made.
- The lists have one order, by rows, then along x. It is the order meant wherever things are equal.

### Sides of a printer
`Way` is where it gives: cubes go through it that way. With `Way` = bow, seen from its corner:

| | Cells of the printer | Cells in front |
|---|---|---|
| Inputs 1 to 4 | (0,0) (0,1) (0,2) (0,3) | (-1,0) to (-1,3) |
| Output | (3,1) | (4,1) |

Each quarter of a turn, in the order bow, starboard, stern, port, takes (x, z) to (3 - z, x). The kind number n of a recipe goes to the input n.

### Refusals
"Floor" here is what one can walk on, doors included. New reasons, after those of today, in this order:

| Reason | When | Cells told |
|---|---|---|
| `no_room` | draft only: the 16 cells are not all zone or corridor (a wall, a door, the hull, the void, another thing) | those at fault |
| `too_many_things` | draft only: a 33rd | none |
| `no_access` | a cell in front of an input or of the output is not floor, or a reserve has no floor beside | the cells in front at fault, or the reserve |
| `no_reserve` | a printer and no reserve | the printers |
| `cubes_waiting` | see 1.1 | the printers that are not empty, none for a robot |

The first two stop the draft, like a door that does not fit. The others are judged on the whole plan: a printer drawn first is refused until its reserve is drawn, and the plan is still given.

### Draft
- `Gesture` gains `place`, a thing: exactly one of the four. A corner outside the grid, or a wrong way, is an error 400.
- Zones, walls and doors leave the cells of a thing. The corridor, "Effacer", takes away each thing it touches, whole, its 16 cells becoming corridor even outside of the rectangle.
- A thing takes away the marks it covers, whole, as a wall does. Rubbing out marks leaves things.
- `Unchanged`, `Differs` and the number of cells compare things too: a `T` that belongs to another thing differs.

## 3. Works

- A cell of a thing is taken away in 15 minutes and made in 30, as a wall. All that is said of a wall being made (the floor in one piece, the ways that go through, those made by others) holds for it.
- The cells of a thing are only made once no other thing of the deck has any of them: the one before is gone, whole.
- **Not to be closed**, by a wall or a thing: the 5 cells in front of a printer that is whole, and the last cell of floor beside a reserve that is whole, the closings under way being counted as done. A work on
  such a cell waits, and the others go on.
- **A printer to be taken away** is not begun until it is empty: nothing at its inputs, at its output nor being made.
- A reserve **serves** when it is whole, has floor beside, and nobody is taking it away. **The last one that serves**, when it is to be taken away, is not begun until every printer to be taken away is empty
  and, if the target has no reserve, until no robot carries a cube.
- These conditions are asked when a work is taken and again at each tick: the target may have changed. When they no longer hold, who works stops, as for a work no longer needed.

### Why a target is always reached
To be held by tests, and written in the ADR.
1. An accepted order leaves either a reserve that serves, or no printer to be emptied. In the first case it stays until they are empty, and its access and theirs stay open: they are emptied. A printer to be taken away
   receives nothing more and makes one cube at most, so this ends.
2. Then everything that must go can go. The floor then holds all the floor of the target.
3. What is left is to close cells, one of which never cuts the floor (ADR 0029). The cells in front of the printers of the target, and one beside each of its reserves, are floor there: nothing that must be closed is held.

## 4. Life aboard

- The cells in front of a printer that is whole are, for all, like cells to be changed: a free stay on one ends at once, a meal or a sleep goes to its end. Nobody is ever sent there to stay, even when there is no other cell.
- The cells beside a reserve have no such rule: the brief does not ask for it. A sleeper on the only one holds the carrying for 8 hours aboard at most, 8 minutes of real time.
- No draw of chance is added when there is no thing: the digest of a year stays `0xb689ef28738f0e85` (C5).

## 5. Cubes and carrying

- `Material`: `iron_ore`, `coal`, `steel`. `World.Stock` has one number for each, in that order, in a list: never a map. `Person.Load` is the material carried, empty for none.
- `World.Printers` has the state of those that are whole and have served: corner, recipe chosen, 4 inputs (a material and a number), output (a list of 4 materials at most, first in first out), the cube being
  made and the tick when it ends, and since when it makes nothing. It appears when the printer first serves, and goes with its first cell taken away.

### A trip
A new activity, `carries`. Who is free looks for a trip **before the works**, only robots, and only while a reserve serves. An order or a cube interrupts nobody: robots come one after the other, as their stay ends, then go
from trip to trip.

| Trip | From | To |
|---|---|---|
| Empty | the output, or an input whose cube is not wanted, of a printer to be taken away | the nearest reserve |
| Take back | the output, or an input whose cube is not wanted, of another one | the nearest reserve |
| Supply | a reserve, when the stock has the material | an input that lacks it |

- The first line comes first. Between the two others, the first place to take reached by a search on the floor from the robot is the one. At a reserve, the input is the nearest from there. Equal: the order of the list of things,
  then that of the inputs.
- An input **lacks** a cube when the recipe wants its material, it holds no other one, and what it holds and what is on its way make less than 4.
- A cube is **taken** as soon as a robot sets out for it: the others count it as gone, in the stock as in a printer.
- Several robots may go to the same cell in front, each for its own place there: they wait for each other as in a corridor. Beside a reserve, each has its own cell, one that is not to be changed first.
- No trip begins for a reserve that is to be taken away, with one exception: emptying printers into the last one that serves. Otherwise robots would always stand where who takes it away must.
- Taking then putting: one tick each, on the cell beside. A cube changes hands at the end of that tick.
- **What changes on the way**: without a cube yet, the robot drops the trip and is free. With one, it goes to the nearest reserve, even when another input lacks it.
- **Without a reserve**, it waits with its cube, does no works, and looks again at each tick. It leaves a cell to be changed, or in front of a printer, for the nearest that is neither: standing where the next reserve must be made, it would wait for itself.

## 6. Printing

- `Recipe`: `steel` is iron ore at input 1, coal at input 2, gives steel, 30 ticks. The recipes are one table.
- Printers live in each tick after the orders and before the crew. A cube that ends at T goes to the output at T, and the next one begins at T if it can: 48 a day aboard at most.
- A cube begins when the printer serves, is in the target, has a recipe, each input has its cube, and the output has less than 4. Its materials leave the inputs then. Until its end, they count as such "in the printers" (C16).
- Order `set_recipe`: the corner of the printer and the recipe, empty for none. It does nothing for a printer that is not whole, that is to be taken away, or that has this recipe already.
- When the recipe changes, the cube being made ends. A cube left at an input is taken back, unless the new recipe wants that material at that input: then it stays.
- **Why it makes nothing**: `none` (no recipe), `leaving`, `full` before `lacks`, and for `lacks` the first material missing in the order of the recipe.
- With 32 and 32 cubes, one printer makes 32 cubes of steel in 16 hours aboard, 16 minutes of real time, then lacks iron ore: nothing brings more. With more than 8 printers, some may keep iron ore and others coal, and none
  can go on: a player takes a recipe away, and the cubes come back.

## 7. Journal

| Kind | Cause | With |
|---|---|---|
| `recipe_set`, `recipe_dropped` | `player` | the player, the corner, the recipe (the one dropped) |
| `printer_began` | `time` | the corner, the recipe |
| `printer_stopped` | `lack`, `full`, both new | the corner, the material for `lack` |
| `carrying_taken` | `printing`, new | who |

- `printer_stopped` is told once, 60 ticks after it last made something, or got its recipe. `printer_began` is told for the first cube after a recipe or after a `printer_stopped`: not after a shorter wait.
- `carrying_taken` is a `Choice` (ADR 0014), told when the robot was doing something else: neither for each cube, nor between two trips.
- The things ordered are in the target of `works_ordered`, so a world can still be lived again from its journal.

## 8. What the pages receive

| Type | Change |
|---|---|
| `Deck` | `things`, in `Welcome.deck` and in each target |
| `Welcome` | `printers`, `stock`, `recipes` (what each takes, gives and lasts) |
| `News` | `things` of the deck, `printers` (those that changed) and `stock`: null when nothing did |
| `SeenPrinter` | `at`, `recipe`, `inputs`, `output`, `state` (`works`, `none`, `leaving`, `full`, `lacks`), `lacks`, `left` in ticks |
| `SeenStock` | for each material: `stock`, `printers`, `robots`, `total` |
| `SeenPerson` | `load`; `site` is also the cell a robot takes from or puts in |
| `SeenRefusal` | the five reasons |
| `Told` | `at`, `recipe`, `material` |

- A printer at work changes at each tick, by its time left. That is about 150 bytes for each and per second.
- Orders stay under the 64 KB of today: 500 marks take about 36, the plan 4, 32 things 2.

## 9. Saving

- Format 11: `things`, `stock`, `printers`, `load`. An older world has no thing, 32 cubes of iron ore and 32 of coal. All the format comes with part 1, stock included, so part 2 needs no other one. A world of format 10 with marks and works under
  way is added to `testdata/` **before** `World` changes.
- Migration, part 2: `at` (JSON), `recipe` and `material` (text) in the journal, and `carrying_taken` in the two indexes of the choices, with the two constants of `store.go`.

## 10. On the screen

### Shapes
- **Printer**, along its way: a lane for each input, 2 cells long, open on top; then the body, 2 cells long, with a head and a light, and the lane of the output through it. The 4 cubes of a lane are two by two, one pair on the other: 1 m high,
  each at its true size of 50 cm.
- **Reserve**: a dark frame 4 cells wide around a faint light. No cube in it.
- A thing that is not whole shows a low block on each of its cells made. The shape comes when it is whole.
- **At work**: the light is on and the head moves; still: off, and the head at rest. With reduced motion, the light alone tells it.
- **Robot**: the cube is on top of it, also in its portrait. It turns towards the thing when it takes and puts.
- Five draw calls: bodies of the printers, heads, frames, lights, cubes. At most 640 cubes in printers and 24 on robots, in one `InstancedMesh`. The thing under the pointer in the builder is one more instance.
- Colours in the theme: one for each material, the printer, its light, the frame and the light of the reserve.

### Builder
- "Équipements", between the zones and "Peinture au sol": "Réserve" and "Imprimante", with the number of things out of 32. They work as the arrow does: the thing follows the pointer, whole, a click places it, T or the button turns a printer. A sign on the floor shows its inputs
  and its output while it follows the pointer.
- The squares, yellow and pink, compare the things too: a printer only turned is to be done again, all of it.

### Panels
- One panel at a time, as today: the course, the builder, someone, a printer, the stock. S opens and closes the stock, and closes the builder if it is open. Escape closes.
- A click takes the person right under it, then the thing, then someone beside. In the builder, from below, or on a thing that is not whole, it opens nothing.
- The panel of a printer closes when the printer is taken away. While the order of a recipe is on its way, it shows the one the server has, as the course does.
- The admin page has the same table of the stock, under "Now". Its box in the journal also hides who goes to carry.

### Texts

| Where | Text |
|---|---|
| Top panel, title | `Stock` |
| Columns | `Dans le stock`, `Dans les imprimantes`, `Sur les robots`, `Total à bord` |
| Materials | `Minerai de fer`, `Charbon`, `Acier` |
| Things | `Réserve`, `Imprimante` |
| Printer | `Recette`, `Aucune`, `Acier : 1 minerai de fer et 1 charbon, 30 s`, `Entrées`, `Sortie` |
| State | `Imprime, encore 12 s`, `Sans recette`, `Attend : il manque du charbon`, `Attend : la sortie est pleine`, `Se vide avant d’être démontée` |
| Activity | `Transporte`, and `Transporte : charbon` with a cube |
| `no_room` | `Un équipement se pose sur 2 × 2 m de sol libre.` |
| `too_many_things` | `Il y a déjà 32 équipements : effacez-en d’abord.` |
| `no_access` | `Il faut du sol devant les entrées et la sortie d’une imprimante, et à côté d’une réserve.` |
| `no_reserve` | `Une imprimante a besoin d’une réserve à bord.` |
| `cubes_waiting` | `Des cubes attendent une réserve : laissez les travaux en finir une d’abord.` |
| Journal | `Recette choisie : acier`, `Recette retirée : acier`, `Une imprimante se met en route : acier`, `Une imprimante s’est arrêtée`, `Robot 7 va transporter` |
| Causes | `il manque du charbon`, `la sortie est pleine`, `l’impression` |
| Zone `engines` | `Moteurs`, `les moteurs` |

## 11. Three parts

Parts 1 and 2 are done: see ADR 0031 and ADR 0032. What section 3 says of cells not to be closed and of printers to be emptied, section 4, and point 3 of section 1 went with part 2: without cubes, nothing needed them.

Two rules of part 2 were not foreseen, and the works never ended without them: a robot that waits
also leaves the cells from where others work, and an old wall inside a thing goes before the cells around it are made. A room too small tells the least with the cells before its printers: 41 cells and not 36, with one printer.

Left for part 3: `set_recipe` is known by the world, but is not in `PlayerOrders`. Of section 8, the pages only have `recipe` and `material` of `Told`, and the new words. A robot that carries has neither `room` nor `site` on its way, so the panel would
say that it goes to a work.

| | Part 1: things to place (C1 to C5, C7) | Part 2: cubes and carrying (C6, C8 to C11, C13) | Part 3: printing on the screen (C12, C14 to C16) |
|---|---|---|---|
| Brings | things, draft, works, refusals, format 11, shapes, "Moteurs" | stock, trips, recipes, state of the printers, emptying before taking away, `cubes_waiting`, `carrying_taken`, migration | route of `set_recipe`, its events and those of the printers, cubes, panels, admin |
| On screen | two things to place, which do nothing yet | nothing new: only tests choose a recipe | all of it |
| `VERSION` | 0.23 | unchanged | 0.24 |

## 12. Tests

| | At least |
|---|---|
| C1, C2 | the four ways and their cells in front; each refusal and its cells; zones, walls and doors drawn over a thing; "Effacer" on a corner of it; marks under it; a 33rd |
| C3 | a thing moved by one cell, turned, dropped halfway, wanted again halfway; ways that go through it; a hole never closed in on itself |
| C4 | access by a door; a printer whose access is another printer; a reserve with one cell |
| C5, C7 | the digest unchanged; conversion of format 10 |
| C6 | cubes counted at each tick for a year, with orders and recipes drawn by chance: only the recipes change their number |
| C8, C9 | two robots and one cube; nearest first; printers to be taken away first; nobody stays in front; a cube no longer wanted; robots that wait without a reserve, one of them where it must be made |
| C10 | targets drawn by chance, one every few hundred ticks, printers full: each accepted one is reached. The case of 1.1 is refused, then accepted once the reserve is there. A sleeper in front of an output |
| C11, C12 | 32 cubes of steel, then a stop; an order for a printer gone, or to be taken away; recipe taken away then given back |
| C13 | output left full for a day: 4 cubes, inputs untouched, then it goes on; 24 robots for 4 places; the output behind an old wall |
| C14 | one event for a stop, however long; none for a wait of 59 ticks; the journal alone lives the world again |
| C15, C16 | cubes at their place; reduced motion; one panel at a time; keyboard; the four columns add up, also while a cube is made and carried |
| Cost | a tick with 10 printers, and during works; an image with 32 things and all the cubes, before and after |

## 13. Documents, with the code

- **ADR 0031**, things on the deck (part 1). **ADR 0032**, cubes, machines and who carries (part 2): one stock behind all the reserves, no list of trips, emptying before taking away, why a target is always reached, measures. It completes ADR 0014 and 0029, whose
  refusals get a second question asked about the state aboard, and not about the target alone.
- **production.md**, new (part 2): stock, reserves, printers, recipes, trips.
- **deck.md**: things, refusals, draft, rooms counted without the cells in front. **crew.md**: no longer true: "but for the works, robots know nothing else". **simulation.md**: works and orders. **display.md**: shapes, builder, panels, S, "Moteurs".
  **admin.md**: stock, events, causes. **access.md**: choosing a recipe is playing.
- **changes/README.md**: "furniture and machines" keeps the furniture only.

## 14. What to look at

With `make demo`. Part 1: B, a reserve and a printer in the engines, T to turn it, order, watch the works; then "Effacer" on a corner of the printer. Part 3: click on the printer, choose the steel, S, follow a robot from the
reserve to the input, then the steel back to the stock; take the recipe away, and see the cubes left at the inputs go back. Give it again, erase the printer while it holds cubes, and watch it being emptied first. The same with reduced motion, on a small screen, and by stopping the
server in the middle.
