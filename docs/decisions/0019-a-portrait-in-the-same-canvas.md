# ADR 0019: A portrait in the same canvas

Status: accepted (2026-12-27). Completes ADR 0015.

## Context
The panel of the one chosen shows them alone, in 3D, to be turned around. A browser gives each canvas its own memory on
the graphics card: a second one would load every shape and shader again.

## Decision
- The renderer of the deck also draws the portrait, in a part of its canvas. The panel has a hole there, and the page
  shows through it. The panel says where the hole is by giving its element to the view, which listens to it.
- The portrait shares the points and the material of the crew. Only what is someone's own is copied, from the body on the
  deck: the two cannot differ.
- The body turns, not the camera: the light stays on the side of who looks.

## Consequences
- Measured as in ADR 0018: the mean time per image goes from 0.95 to 1.14 ms with the panel open and the whole ship in
  sight, from 1.01 to 1.17 ms up close. Closed, it costs nothing.
- Nothing of the page may stand between the canvas and the hole, or it shows through: on small screens, the panel
  keeps away from the others.
- When the panel moves or grows, the image is drawn again at once, or the hole would show the deck for a moment.
- The same window can serve a room or a machine later.
- Rejected: a second canvas; a picture of the portrait copied into the page at each image, slow to read back.
