# ADR 0020: A hull drawn from the plan

Status: accepted (2026-12-27). Completes ADR 0015 and ADR 0017.

## Context
From outside, the ship was the bare edge of its walls, in steps of 50 cm. A hull drawn by hand would have to be drawn
again each time the plan changes, and rooms will be built one day.

## Decision
- The page draws the hull from the plan it receives: it takes the outline without its hollows, and sweeps a profile
  along it. Another plan gives another hull, with nothing to draw.
- It is only shown. The outer walls of the plan stay what holds the air in, and the world knows no hull.
- It shines like the robots, with the same material (ADR 0017), in one draw call and less than 10 000 triangles.
- The bow is at the end of the larger x, for the hull as for the dust that goes by.

## Consequences
- Measured as in ADR 0018: the mean time per image goes from 0.96 to 1.02 ms with the whole ship in sight, and from 0.96
  to 1.05 ms up close.
- A plan with a deep hollow, a ship in U for instance, would have its hollow covered: the outline will have to follow it.
- The hull is open under the deck, where the camera never goes.
- Beside it, the walls inside look flat. They may follow.
- Rejected: an imported model, against ADR 0015; bigger cubes of metal in the plan, which would make the ship thicker to
  walk around and keep its steps.
