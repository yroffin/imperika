# ADR 0018: Humans with a look of their own

Status: accepted (2026-12-27). Completes ADR 0017.

## Context
Beside the robots of ADR 0017, humans in flat colours looked unfinished. And twelve of them with the same face and the
same hair were told apart by their suit only.

## Decision
- Humans take the light as robots do. The module that does it, `render/shine.ts`, is shared.
- Each has a skin, a hair and a haircut, drawn from their place in the crew, as their suit is. It is only a matter of
  the screen: the world knows nothing of it.
- All stay one geometry and one draw call. It holds every haircut, and the shader folds those not worn into a point.
  Skin and hair are colours of the instance.
- The shader makes them walk too. Each point knows its limb, each instance where it is in its steps: hips, knees, ankles,
  shoulders and elbows are bent from these two numbers. Steps follow the cells walked, not the time.
- A human has 4 000 triangles at most with all the haircuts, checked by a test. Shapes are made in code, colours are in
  the theme.

## Consequences
- Measured as in ADR 0017, with 12 humans and 24 robots on a GTX 1060: the mean time per image goes from 0.86 to 0.92 ms
  with the whole ship in sight, and from 0.95 to 0.98 ms up close. It is within what differs from one run to the next. The 12
  humans walking all together cost no more: 0.90 and 0.99 ms.
- With 5 skins, 4 hairs and 3 haircuts, 60 humans may live aboard before two have the same look.
- Another haircut costs its triangles for everyone: beyond a few, they will need a geometry of their own.
- Another gesture (sit, carry, sleep) is more lines of shader. Beyond two or three, a skeleton will be worth its cost.
- No test sees a gesture: it has to be looked at.
- Rejected: one mesh per haircut, for more draw calls; heads imported or drawn as pictures, against
  ADR 0015; a skeleton for each human, computed by the page and drawn one by one.
