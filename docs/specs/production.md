# Spec: Production

## The files

- All that the ark can make and learn is in the file of the technologies, `config/technologies.yaml`: the materials, the recipes, the technologies and what each builds on, with their French names and descriptions, the colours of the cubes, the durations and the numbers of trials. This spec tells the rules, and what the file of the game gives today.
- Another name, duration or link, one more material, recipe or technology, is only a change of the file.
- What each planet holds is in the file of the systems, `config/systems.yaml` (`simulation.md`), by the ids of the materials. On which world each software was left is in the one of the technologies.
- Both are in the binary. `TECHNOLOGIES_FILE` and `SYSTEMS_FILE` name others to read instead. They are read once, when the server starts. The sandbox lives by the same ones.
- `version`, at the top of each, is the shape of the file, not its content: it only grows when a field changes its meaning or goes away. The server reads version 1 of both, and refuses any other, telling the one it reads.
- A file of the technologies with a mistake stops the start, and tells which, with its line. `simulation.md` tells those of the file of the systems. Refused:
  - an unknown field, a colour that is not one, an id twice or not known, no name;
  - a loop in the graph, with the technologies in it;
  - a recipe or a trial that takes nothing, or more than four cubes; a time or a number under 1, or a way of the capsules over 60 minutes;
  - a recipe that no technology gives, or that two do;
  - a study that needs a material which can be neither gathered nor made once all that it builds on is known;
  - a software on a world that is not in the file of the systems, or two on the same.
- So does a file without an id that the saved world still uses, wherever it is.
- When a server starts with another file of the technologies than the one before, the journal notes it. A comment changed is enough: the file is known by its digest, not by a number. What the ark knows and the trials made stay. What the file says is known from the start is known at once, trials that reach a number made smaller are enough at the next tick of the study, and a cube being made is ended by its recipe in the new file. A printer whose recipe is given by something the ark does not know has none any more, and a goal that is no longer to be studied is dropped.

## Stock

- There are cubes of ten materials. Five are raw: iron ore, coal, copper ore, ice and lithium. Five are made: steel, plastic, electric motor, lithium battery and cordless drill. A new world has 32 of iron ore and 32 of coal, and so has one saved before there were any. It has none of the others.
- They are all in one stock, which has no limit. Every reserve is a way into it: none has its own cubes.
- A cube is in the stock, in a printer, in a capsule that is back, or on a robot. Only a recipe, a trial and a capsule that comes back change how many there are: none is ever lost. What a printer is making or trying is still, until its end, the cubes it took.
- Only the capsules bring more raw materials aboard, and only the printers make the others.
- The stock lists a material once the ark has had some, or when it can make it, or gather it from the planet it is beside: the raw ones first.

## Printers

- A printer can be used once its 16 cells are there, with floor before its inputs and its output, and as long as the target has it.
- It follows a recipe, it studies, or it does nothing, as a new one. A recipe takes one cube at each input it uses, in this order from the first, and gives one:

| Recipe | Takes | Lasts aboard | Real time |
|---|---|---|---|
| Steel | iron ore, coal | 30 min | 30 s |
| Plastic | coal, ice | 30 min | 30 s |
| Electric motor | steel, copper ore | 45 min | 45 s |
| Lithium battery | lithium, copper ore | 45 min | 45 s |
| Cordless drill | plastic, lithium battery, electric motor | 1 h | 1 min |

- What a printer made goes to the stock, and from there to the printer that needs it.
- Each input holds up to 4 cubes of one material, and the output up to 4 cubes, the first made leaving first.
- It begins a cube as soon as each input has what the recipe asks and the output has room, takes it from the inputs at once, and always ends it. With its output full, it takes nothing.
- When a recipe or the study is chosen or taken away, or when what is studied changes, the cubes at the inputs stay if they are still wanted there. Otherwise they go back to the stock.
- A printer without a recipe, one that studies without a goal, a goal that no printer studies for and a world that could be searched are told to the players as what is to be decided (`simulation.md`).
- A player chooses the recipe of a printer, the study, or none, for all. The last order wins, and the choice stays when the players leave. For a printer that cannot be used, that the target no longer has, or that does it already, it does nothing. Nor does it for a recipe that no known technology gives.

## Technologies

- A technology is known or not, by the whole ark, for good. It gives a recipe, changes some numbers, or both.
- It is known from the start, found, or studied. Steel is known from the start. Four are found, each by its software on a forgotten world. Six are studied:

| Technology | Builds on | One trial takes | Trials | Changes |
|---|---|---|---|---|
| Tools | steel | steel, coal | 16 | a wall, a door or a cell of a thing: made in 20 min aboard, taken away in 10 |
| Large hold | tools | steel, copper ore | 16 | a capsule brings 24 cubes |
| Fast printing | plastic, electric motor | plastic, electric motor | 24 | recipes at 150 %: 20, 30 and 40 min instead of 30, 45 and 60 |
| Electric capsules | large hold, lithium battery | lithium battery, steel | 24 | a capsule goes in 30 min and comes back in 30 |
| Quick recharge | electric motor, lithium battery | lithium battery, electric motor | 24 | the engines rest 6 h after a jump |
| Power works | tools, cordless drill | cordless drill, steel | 16 | the works of the tools again: made in 10 min, taken away in 5 |

- What each builds on, its needs, makes a graph without a loop. The electric motor builds on steel, and the cordless drill on plastic, the lithium battery and the electric motor.
- For a found one, they only tell where it comes from: it is known as soon as its software is aboard, whatever else is. A studied one can only be studied once all its needs are known, and theirs, down to the foot of the graph.
- Six numbers can be changed, and no other. Without any technology, they are:

| Number | In the file | Usual |
|---|---|---|
| Making a cell of a wall, a door or a thing | `wall_make_minutes` | 30 min |
| Taking it away | `wall_away_minutes` | 15 min |
| Cubes of a trip | `capsule_cubes` | 16 |
| The way of a capsule to a planet, and as much back | `capsule_way_minutes` | 60 min |
| The pace of the recipes | `recipe_speed_percent` | 100 % |
| The rest of the engines after a jump | `jump_rest_hours` | 12 h |

- When several known technologies change the same number, the last one in the file wins. A time that does not fall on a whole minute goes up to the next.
- What is under way when a technology becomes known ends as it began: a cube being made, a work, a trip of a capsule, which keeps its hold and its way, a rest of the engines. The next ones follow the new number.

## Study

- Players choose a goal: any technology to study that is not known yet, even far in the graph. There is one for all, or none. The last order wins, and it stays when the players leave. An order for a found, a known or an unknown technology does nothing. The ark never chooses one alone. Once the goal is known, there is none.
- The ark works towards it by itself: of the goal and all that is missing below it, it studies the first of the file that can be. When all that is left waits for a software still to be found, it waits, and goes on by itself once it is aboard.
- A printer that studies makes trials of what is studied. A trial takes one cube of each of its materials, brought by the robots as for a recipe. It lasts 30 minutes aboard, 30 seconds of real time, whatever is known, and gives no cube: those it took are used up.
- Several printers may study at once, for the one same study. None begins a trial beyond the number needed.
- The trials made are kept for each technology. With another goal, or none, the study goes on later from there. A trial counts for the technology it was begun for.
- At the last trial needed, the technology is known.
- A printer that studies waits when there is no goal, when a software is missing, when a cube is missing, or when the last trials are being made by others.
- It goes on without players, under the Vigil, on the way, during a jump and in the ticks caught up.

## Software

- Four technologies are found. The software of each is on a forgotten world, a planet where people once lived, always the same, and gives its recipe:

| World | Software |
|---|---|
| HD 110067 d | plastic |
| HD 110067 g | electric motor |
| HD 136352 c | lithium battery |
| HD 136352 d | cordless drill |

- A forgotten world is searched once the ark has its software.
- Only a player has a world searched, by an order for one capsule. The ark never does it alone. It is possible beside a forgotten world that is not searched, when no capsule is to search it or is at it already. A capsule to be taken away cannot. Otherwise, the order does nothing.
- The capsule searches at its next trip, as soon as it can go, by the same rules as for cubes: one that is away or full first comes back and is emptied. One stopped by a player goes for this trip, then stays again.
- The trip lasts as long as for cubes, with 2 hours there to search. It brings no cube, and the software is aboard once the capsule is back.
- Called back before the end of the 2 hours there, it brings nothing, and the world can be searched again. Called back later, it has the software.
- After a search, found or not, the capsule does what it did before.
- A search asked for and not begun is dropped when the ark leaves or its jump begins, and when the capsule is to be taken away.

## Capsules

- Each planet holds one or two raw materials, which never run out. They are invented, as the looks of the planets are. The file of the game gives two to each:

| Planet | HD 110067 | HD 136352 |
|---|---|---|
| b | iron ore, copper ore | iron ore, copper ore |
| c | coal, ice | coal, lithium |
| d | iron ore, lithium | coal, ice |
| e | coal, copper ore | |
| f | iron ore, coal | |
| g | ice, lithium | |

- A capsule goes alone to the planet beside the ark, with nobody in it, and brings cubes of one material back to its cradle. The ark never lands.
- It can be used once its 16 cells are there, and as long as the target has it.
- A trip lasts 4 hours aboard, 4 minutes of real time: 1 hour to go, 2 to load 16 cubes one after the other, 1 to come back. Technologies change its way and its cubes. Loading always takes 2 hours.
- Of what the planet holds, it brings the one the ark has the least of in all when it leaves. When they are equal, it is the first in the file of the technologies: iron ore, coal, copper ore, ice, lithium. The cubes it has are aboard once it is back, not before.
- It goes by itself as soon as it is on its cradle, empty, and beside a planet, if it is back before the ark is due to leave. It never goes during a voyage, from the order of a jump to its arrival, nor while the ark waits
  to leave at once. It goes on without players, under the Vigil, and in the ticks caught up.
- Back, it is emptied by the robots, then goes again.
- No capsule is ever left behind. When a player makes the ark leave at once or prepares a jump, those away turn back at once with what they have: they are back in 1 hour at most, sooner when they were still on their way out. `simulation.md` tells how
  the ark waits for them.
- One to be taken away goes no more. Away, it turns back.
- A player may stop a capsule, or let it go again, for all. Stopped, it ends its trip and stays, and is still emptied. A new one goes. The last order wins, and the choice stays when the players leave. For one that cannot be used, that the target
  no longer has, or that is so already, it does nothing.

## Carrying

- Only robots carry, one cube at a time, walking like everyone. At the end of a stay, a work or a trip, a robot first looks for a cube to carry, then for a work. Nothing interrupts them for a cube.
- They bring what an input lacks from a reserve, and to a reserve what is at an output, at an input that does not want it, or in a capsule that is back.
- Printers and capsules to be taken away are emptied first. Otherwise, the nearest cube comes first, by the steps to walk, and from a reserve, the nearest input.
- A cube someone has set out for is taken, and so is its place at an input: nobody else goes for it.
- They take and put from the cell before the input or the output, or from any cell beside the reserve or the capsule, in a minute.
- Nobody stays before a printer: who is there freely leaves, and nobody is sent there, for a meal or a sleep neither. Robots wait there for each other.
- It is the same on the landing pad of a capsule that can be used, away or not: people still walk across it.
- When what they do no longer makes sense, robots without a cube yet do something else, and those with one bring it to the nearest reserve.
- Without a reserve that can be used, they wait with their cube, out of the way of the works, until there is one.

## Events

- A recipe chosen or taken away, with the printer, the recipe and the player. The study too.
- A printer that begins, for its first cube or trial after its recipe or what it studies has changed, or after it stopped; and that stopped, an hour aboard after its last one, with the reason: the material it lacks, its output is full, or a software is to be found first. For one that studies, with the technology. Each is told once, and not for a shorter wait. One that only waits for a goal, or for the last trials of others, is not told.
- A goal chosen or taken back, with the technology and the player.
- A technology studied, once known.
- A server that starts with another file of the technologies, or of the systems, with the first 12 signs of its SHA-256.
- A robot that goes to carry, when it was doing something else: not each cube.
- A capsule stopped or let go, with the capsule and the player.
- A capsule that is back, with the planet, the material and how many cubes, none if it turned back too soon. The cause tells whether it was called back before the end. Its departure is not told.
- A search asked for, with the capsule, the planet and the player. One that is dropped is not told.
- A software found, with the capsule, the planet, the software and the player who asked. The capsule that is back is not told besides. After a search cut short, it is told as back, without a cube.
