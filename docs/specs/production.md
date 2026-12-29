# Spec: Production

## Stock

- The ark has cubes of three materials: iron ore, coal and steel. A new world has 32 of iron ore and 32 of coal, and so has one saved before there were any.
- They are all in one stock, which has no limit. Every reserve is a way into it: none has its own cubes.
- A cube is in the stock, in a printer, in a capsule that is back, or on a robot. Only a recipe and a capsule that comes back change how many there are: none is ever lost. What a printer is making is still, until its end, the cubes it is made from.
- Only the capsules bring more iron ore and coal aboard.

## Printers

- A printer can be used once its 16 cells are there, with floor before its inputs and its output, and as long as the target has it.
- It follows a recipe, or none, as a new one. There is one recipe: steel, a cube of iron ore at the first input and one of coal at the second, for one of steel, in 30 minutes aboard.
- Each input holds up to 4 cubes of one material, and the output up to 4 cubes, the first made leaving first.
- It begins a cube as soon as each input has what the recipe asks and the output has room, takes it from the inputs at once, and always ends it. With its output full, it takes nothing.
- When a recipe is chosen or taken away, the cubes at the inputs stay if the new one wants them there. Otherwise they go back to the stock.
- A player chooses the recipe of a printer, or none, for all. The last order wins, and the choice stays when the players leave. For a printer that cannot be used, that the target no longer has, or that follows it already, it does nothing.

## Capsules

- Each planet holds one or two materials, which never run out. They are invented, as the looks of the planets are:

| System | Iron ore | Coal | Both |
|---|---|---|---|
| HD 110067 | b, d | c, e | f, g |
| HD 136352 | b | c | d |

- A capsule goes alone to the planet beside the ark, with nobody in it, and brings cubes of one material back to its cradle. The ark never lands.
- It can be used once its 16 cells are there, and as long as the target has it.
- A trip lasts 4 hours aboard, 4 minutes of real time: 1 hour to go, 2 to load 16 cubes one after the other, 1 to come back.
- Of two materials, it brings the one the ark has the least of in all when it leaves, iron ore when they are equal. The cubes it has are aboard once it is back, not before.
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
