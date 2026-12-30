# ADR 0037: A second scene in the same canvas

Status: accepted (2026-12-29). Completes ADR 0019 (one canvas) and ADR 0008 (the colours of the 3D).

## Context
The technologies were columns in a panel over the ship. They get a screen of their own, a tree made of light that one turns around, where each recipe and each link can be read. Their file will grow: the tree must stand with 60 technologies as with the few
of today, without code. An image of the ship is close to its limit of 2 ms, and a browser gives each canvas its own memory on the graphics card.

## Decision
- The renderer and the canvas of the ship draw the tree, in place of the ship and never with it. `View.showTree` draws one image of it, `View.show` one of the ship: the page calls one or the other, and what the other one had is kept, or given back, there.
- The ship is not drawn meanwhile, and nothing of it listens to the mouse nor to the keys. It stays in memory, as it was: coming back costs nothing. The tree is made when it opens, and all that it holds is given back when it closes.
- If the tree cannot be made or drawn, a shader refused included, `showTree` throws, and the page shows the list instead until it is loaded again.
- The page computes the places, not the server: they are how the graph is shown, not a rule. The level is the column that the server sends already, so the list and the tree cannot differ.
- The order in a level, with the least crossings, is searched for: each technology is put at the middle of its links, then tried at each place of its level, then the best order is shaken 160 times, by draws that are always the same. A link that jumps
  over levels holds a place in each. The same order serves the ring and the plane. It is kept for a graph, and searched for again only when the graph changes.
- In the plane, a level is as wide as its names need. This is where no name is over another. On the ring, names may be one behind the other: those of the back are faint, and one turns the tree.
- Nodes are one `InstancedMesh`, whose parts (solid, edges, ring, halo) show or not by the numbers of each instance. Links are one mesh, whose points follow their curve in the shader. Names and recipes are one texture, painted with the font of the page, and
  painted again only when one of their texts changes. All of them are light: added to what is behind, without depth nor order.
- What changes at each image is written in arrays that are there already. The way to the goal, the light that spreads and the states are numbers computed without WebGL, and tested so.
- The colours of the states, of the links and of the way are in `theme.css`, read as those of the ship. Those of the materials, in the recipes, are the ones of the file (ADR 0036).

## Consequences
- Measured as in ADR 0025, on a GTX 1060 at 1400 by 850 pixels, with 60 technologies on 8 levels: 0.10 ms per image for the tree in the round, 0.11 with one chosen, 0.12 in the plane, 0.21 up close, for 0.43 for the ship before and after, and a limit of 2 ms.
- Opened and closed 21 times, the graphics card holds as many buffers, textures, programs and frames as after the first time.
- The order gives 4 crossings for the technologies of the game, which is the least there can be, and 71 for the 60 of the test, for 427 as they are in the file. Nothing says that 71 is the least.
- The search takes up to 150 ms with 60 technologies, once, at the first opening. If the file grows well beyond, it goes in a worker or gets fewer shakes.
- A technology added may move the others, since the order is searched for the whole graph: one does not learn their places by heart from one version of the file to the next.
- The same way can show another scene later, one at a time.
- Rejected: a second canvas, which would load its own shaders and hold its own memory; the tree drawn over the ship, which would add the two costs; one element of the page for each name, 60 of them moved at each image; a library for the graph, much code for one
  layout; places written in the file, which would have to be mended by hand at each line; the tree in place of the list everywhere, which a small screen and a browser without 3D could not read.
