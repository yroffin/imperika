# ADR 0033: Cubes and printers on the screen

Status: accepted (2026-12-29). Completes ADR 0017 (how each part shines goes with its points) and ADR 0031 (each kind of thing is one mesh).

## Context
Printers make cubes and robots carry them (ADR 0032), and the pages saw nothing of it. There may be 640 cubes in printers, most of them still for minutes, and 24 on robots, which move at each image. The time left to a printer changes at each tick.

## Decision
- The server tells what a printer does, why it waits, the time left, and whether its recipe may still change. The page works out none of it. The news hold only the printers that came or changed, and the corners of those that went.
- All the cubes are one mesh: first those of the printers, then those on robots, put again at each image. Only what changed goes to the graphics card: all of them when a printer changed, those on robots otherwise.
- How a cube takes the light goes with the cube, and not with its points: coal is dull and steel shines, with one shape for all.
- A printer is three meshes: its body, its head, which moves, and its lights, of one colour when it works and another when it does not. The lights alone are enough to tell, so that the head may stay still with reduced motion.
- A click looks for a thing along the line of sight, in the very shapes that are drawn, walls included: what one sees is what one chooses. People, who are small on the screen, are still chosen by their outline: right under the pointer they come before the thing, beside it after.
- A plan being drawn has no cubes: only the printers that are on the deck as well show theirs.

## Consequences
- Five draw calls with things and cubes aboard, and none without: two for the bodies, one for the heads, one for the lights, one for the cubes. The portrait of a robot with a cube takes one more.
- With 31 printers full and at work, a reserve, and 24 robots with a cube, an image takes 0.053 ms more: 0.416 for 0.363, on a GTX 1060 at 1400 by 850 pixels, for a limit of 0.1.
- A printer at work is about 220 bytes in the news of each second.
- Rejected: a mesh for each material, which takes a draw call more with each new one; the tick when a cube ends instead of the time left, which makes smaller news but leaves the page to count; choosing a thing by the cell under the pointer, as the builder does, which takes the floor behind it when seen from the side.
