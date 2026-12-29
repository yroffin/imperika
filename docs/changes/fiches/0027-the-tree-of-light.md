# Change 0027: The tree of light

Goal: the technologies have a screen of their own, a tree made of light that one turns around, exact enough to read each recipe and each link.
Specs: display.md. New ADR: a second scene in the same canvas; it completes ADR 0019 (one canvas) and ADR 0008 (colours).
Written on top of change 0026, whose file and state it shows, without a new rule nor a new order. The look comes from an idea, knowledge drawn as light in the air: no name, sign nor shape is taken from a book or a series.

Acceptance criteria:
1. G, or "Technologies", now opens this screen, whole, in place of the ship. Escape, G again or "Revenir à l’arche" goes back to the ship, as it was. B and S go back to it too, and open what they open there; the other keys of the ship wait. The hour, the Vigil and the messages stay in sight, and life aboard goes on. The panel of change 0026 is one button away, "Liste", and G opens it instead on a small screen, or when this scene cannot be drawn. The page of the observer keeps that panel, and has no tree.
2. The tree rises from bottom to top: at its foot what needs nothing, and each technology one level above the highest of its needs. Those of a level stand on a ring around the axis. A link is a curve of light from a need to what builds on it, always upwards. The places come from the graph of the file alone, always the same for the same file: a line added to the file
   is a node more in the tree, without touching the code. A test does it with 60 technologies on 8 levels: no two nodes at the same place, no name over another in the flat view, which is as wide as its names need.
3. Each node is a small solid of light with its name. Its recipe is written beside it as a fine line, "Plastique + Batterie au lithium + Moteur électrique → Perceuse sans fil · 1 min", with the names of the file and the real time of today; for a study, "Acier + Charbon × 16". A material not named yet is "Matière inconnue", as in change 0026. These lines show for the one chosen and those near the eye, and fade with the distance.
4. The states of change 0026 are told by the shape as well as by the light: known, full and bright; being studied, a ring that fills with its trials, which stays, still, when the study waits; within reach, an outline; not yet, a faint point. A software not found is a flickering point, "Logiciel inconnu", without its recipe.
5. The way to the goal is lit from its foot, and small lights rise along its links. When a technology becomes known while one looks, its light spreads to what it brings within reach.
6. Dragging turns the tree, A and E by a quarter turn, the wheel goes nearer, R comes back to the view of the opening. Left alone, it turns slowly. A click on a node, or the arrows along the links, chooses it: it comes to the front, and its description, its numbers, its needs and the choice of the goal open at the side, as in change 0026.
7. "À plat", or F, unfolds the tree on a plane, level by level, facing the eye, with all the names readable and the links crossing as little as the order within a level allows. The same button folds it again. The turn between the two is animated.
8. With reduced motion, nothing turns nor flickers by itself, the way is lit without moving lights, and the tree opens flat.
9. The scene uses the renderer and the canvas of the ship, which is not drawn meanwhile: an image takes less than the 2 ms of the ship, measured as in ADR 0025, with 60 technologies. Nodes are one `InstancedMesh`, links one mesh, names one texture, drawn again only when a name or a recipe changes. Opened and closed 20 times, the memory of the graphics card does not grow.
   Colours are in theme.css, but for those of the materials, from the file.

Out of scope: editing the graph on the screen, a sound, this tree shown inside a room of the ark, the past or the future of the convoy in it.
