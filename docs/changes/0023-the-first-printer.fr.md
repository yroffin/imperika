# Change 0023: The first printer

Goal: the ark makes something. The ark has a stock without limit, a printer takes iron ore and coal and gives steel, and the robots carry the cubes.
Specs: a new one, production.md; deck.md, crew.md, simulation.md, display.md, access.md, admin.md. New ADR: cubes, machines and who carries; it completes ADR 0029 (what a
target holds) and ADR 0014 (carrying is as frequent as the choices). Written for v0.21. Three parts, in this order, may be three commits: things to place (1 to 5), cubes and
carrying (6 to 10), printing and the screen (11 to 16).

All matter comes in cubes of 50 cm, the size of a cell. There are three for now: iron ore, coal, steel.

The stock takes no room aboard: long ago, humans learned to fold space with antimatter, and whatever they put in it stays there, without limit. A **reserve** is a way into it. All the reserves open on the
same stock: what a robot puts in one can be taken from another.

Acceptance criteria:
1. Two things can be placed, each 4 by 4 cells, 2 metres: a **reserve**, the way into the stock, and a **printer**. The deck and the target both hold them, with their
   corner and, for a printer, the way it faces, one of four. A thing is known by its place, 32 at most.
2. They are drawn in the builder like the rest: same draft, same trial, same order. One click places a thing, T turns the printer, and it follows the pointer before
   the click. It only goes on floor, and takes the place of the zone under it. Zones and walls drawn later leave it as it is. "Effacer" takes whole each thing it touches, down to the corridor.
3. The works build and take away its 16 cells as they do walls, with the same times and the same rules: nobody is ever under it, the floor stays in one piece. It serves
   only once whole. No one walks on it, and `Path`, `joined` and `cuts` know it as closed.
4. A printer takes on one side and gives on the opposite one. In front of the 4 cells of its inputs and of the one of its output, there must be floor. A reserve is used from any side, and needs one
   cell of floor beside. A target without them is refused, with a reason of its own and the place. So is a target with a printer and no reserve.
5. Without any thing placed, the crew lives exactly as before: the digest of a year (ADR 0029) does not change. An older world has no thing, and loses nothing.
6. The world holds one stock: how many cubes of each material, without limit. A cube is always in the stock, in a printer or on a robot: never on the floor, never lost. A test counts them over a year of life with orders drawn by
   chance: only a recipe changes their number.
7. A new world has 32 cubes of iron ore and 32 of coal in its stock: what the ark had kept since it left. So does an older world. Nothing else brings cubes for now. Without a reserve aboard, they are there but nobody can reach them.
8. Only robots carry, one cube at a time: to the inputs that lack one, and from an output to the nearest reserve. A robot looks for a cube to carry when it is free, before the works.
   As for the works, no list is kept: it is found each time from what the things hold, the nearest first. Two robots never go for the same cube nor the same place.
9. Taking and putting last one tick each, from the cell beside. Nobody chooses to stay on the cells in front of an input or an output. A robot whose cube is no longer wanted takes it back to a reserve. When there
   is none for a while, during works, it waits with it, and leaves as soon as there is one.
10. A reserve is taken away without emptying it: the stock stays whole. A printer is taken away only once empty: it ends the cube it is making, and the robots take all it holds to a reserve. So the last reserve aboard stays until the
    printers to be taken away are empty and, when the target has no reserve, until no robot carries a cube. Whatever the order, it is always reached: tests hold it on targets drawn by chance.
11. A recipe is data: the cubes it takes, the one it gives, how long it lasts. The first: 1 iron ore and 1 coal give 1 steel in 30 minutes aboard, 30 seconds of real time. It may take up to four kinds: one input each.
12. A player chooses the recipe of a printer, or none, by an `Order` for that printer. A new printer has none. It is kept when players leave, and the last order wins. An order for a printer that is gone does nothing.
13. A printer keeps up to 4 cubes at each input and 4 at its output, and never more.
    - Output: it begins a cube only when each input has what the recipe takes and the output has room for what it gives. Without room, it takes nothing from its inputs and waits. It begins again by itself once a robot has made room.
    - Input: a full input takes no cube. A cube on its way to an input has its place kept there, so no robot sets out for an input that is full, or that will be with the cubes on their way.
    - Each of the two has its test: an output left full for a day, and inputs with more robots than places.

    When the recipe changes, it ends the cube under way, then what is
    left at its inputs goes back to the stock. It works under the Vigil, on the way, during a jump, and in the ticks caught up.
14. Events: a recipe chosen or taken away, with the player; a printer that begins, and one that has made nothing for 60 ticks, with why: a cube is lacking and which one, or its output is full. Not each cube.
    Who goes to carry joins the choices of a room in their share of the journal. A new migration.
15. On the screen, the cubes are seen where they are: at the inputs and the output of a printer, and on the robot that carries one. Those of the stock are not seen: a reserve is a dark frame around a faint light. Each material has its colour, in the theme. A printer at work is told from one that is still, and with reduced motion too.
    A click on a thing opens its panel: for a reserve, the stock (16); for a printer, what it holds, its recipe, its state, why it waits, the time left. It is never open with another panel, and Escape closes it.
16. The stock can be read at any time, with or without a reserve aboard: "Stock", in the panel at the top, or S, opens its panel; a click on a reserve opens the same one. For each material, with its colour and its name: how many cubes are in
    the stock, how many are in the printers, how many are on robots, and the total aboard. A cube being made counts as the ones it was made from until it is done. A material known but lacking shows 0. It follows each tick, works with the keyboard and on a small
    screen, and the server sends the numbers ready to show. The admin page shows the same table.

Also: the zone `engines` is called "Machines" on the screen. It becomes "Moteurs", or two things would have the same name. The code does not change.

The shapes are made in code. At most 5 draw calls more, and 0.1 ms per image with 32 things and all the cubes seen, measured as in ADR 0025. The news hold only what changed. A tick stays under 0.1 ms
with 10 printers at work, and under 0.3 during works. The same seed, presences and orders give the same world.

Out of scope: other recipes, software to collect, gathering, what steel is for, a limit or a danger of the stock, a cost to build, a quantity to reach, drones, energy, breakdowns, humans who carry, robots that follow the paint on the floor, several floors.
