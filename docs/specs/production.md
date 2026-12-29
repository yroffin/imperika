# Spec: Production

## Stock

- There are cubes of ten materials. Five are raw: iron ore, coal, copper ore, ice and lithium. Five are made: steel, plastic, electric motor, lithium battery and cordless drill. A new world has 32 of iron ore and 32 of coal, and so has one saved before there were any. It has none of the others.
- They are all in one stock, which has no limit. Every reserve is a way into it: none has its own cubes.
- A cube is in the stock, in a printer, in a capsule that is back, or on a robot. Only a recipe and a capsule that comes back change how many there are: none is ever lost. What a printer is making is still, until its end, the cubes it is made from.
- Only the capsules bring more raw materials aboard, and only the printers make the others.
- The stock lists a material once the ark has had some, or when it can make it, or gather it from the planet it is beside: the raw ones first.

## Printers

- A printer can be used once its 16 cells are there, with floor before its inputs and its output, and as long as the target has it.
- It follows a recipe, or none, as a new one. A recipe takes one cube at each input it uses, in this order from the first, and gives one:

| Recipe | Takes | Lasts aboard | Real time |
|---|---|---|---|
| Steel | iron ore, coal | 30 min | 30 s |
| Plastic | coal, ice | 30 min | 30 s |
| Electric motor | steel, copper ore | 45 min | 45 s |
| Lithium battery | lithium, copper ore | 45 min | 45 s |
| Cordless drill | plastic, lithium battery, electric motor | 1 h | 1 min |

- What a printer made goes to the stock, and from there to the printer that needs it. Nothing is made for a drill yet: it stays in the stock.
- Each input holds up to 4 cubes of one material, and the output up to 4 cubes, the first made leaving first.
- It begins a cube as soon as each input has what the recipe asks and the output has room, takes it from the inputs at once, and always ends it. With its output full, it takes nothing.
- When a recipe is chosen or taken away, the cubes at the inputs stay if the new one wants them there. Otherwise they go back to the stock.
- A player chooses the recipe of a printer, or none, for all. The last order wins, and the choice stays when the players leave. For a printer that cannot be used, that the target no longer has, or that follows it already, it does nothing. Nor does it for a recipe whose software is not aboard.

## Software

- A recipe needs its software. The ark has the one for steel from the start. The four others are each on a forgotten world, a planet where people once lived, always the same:

| World | Software |
|---|---|
| HD 110067 d | plastic |
| HD 110067 g | electric motor |
| HD 136352 c | lithium battery |
| HD 136352 d | cordless drill |

- Those aboard are for all the printers, and are never lost. A forgotten world is searched once the ark has its software.
- Only a player has a world searched, by an order for one capsule. The ark never does it alone. It is possible beside a forgotten world that is not searched, when no capsule is to search it or is at it already. A capsule to be taken away cannot. Otherwise, the order does nothing.
- The capsule searches at its next trip, as soon as it can go, by the same rules as for cubes: one that is away or full first comes back and is emptied. One stopped by a player goes for this trip, then stays again.
- The trip lasts 4 hours aboard, 4 minutes of real time, as for cubes: 1 hour to go, 2 to search, 1 to come back. It brings no cube, and the software is aboard once the capsule is back.
- Called back before the end of the 2 hours there, it brings nothing, and the world can be searched again. Called back later, it has the software.
- After a search, found or not, the capsule does what it did before.
- A search asked for and not begun is dropped when the ark leaves or its jump begins, and when the capsule is to be taken away.

## Capsules

- Each planet holds two materials, which never run out. They are invented, as the looks of the planets are:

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
- A trip lasts 4 hours aboard, 4 minutes of real time: 1 hour to go, 2 to load 16 cubes one after the other, 1 to come back.
- Of the two materials, it brings the one the ark has the least of in all when it leaves. When they are equal, it is the first in this order: iron ore, coal, copper ore, ice, lithium. The cubes it has are aboard once it is back, not before.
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

- A recipe chosen or taken away, with the printer, the recipe and the player.
- A printer that begins, for its first cube after a recipe was chosen or after it stopped; and that stopped, an hour aboard after its last cube, with the reason: the material it lacks, or its output is full. Each is told once, and not for a shorter wait.
- A robot that goes to carry, when it was doing something else: not each cube.
- A capsule stopped or let go, with the capsule and the player.
- A capsule that is back, with the planet, the material and how many cubes, none if it turned back too soon. The cause tells whether it was called back before the end. Its departure is not told.
- A search asked for, with the capsule, the planet and the player. One that is dropped is not told.
- A software found, with the capsule, the planet, the software and the player who asked. The capsule that is back is not told besides. After a search cut short, it is told as back, without a cube.
