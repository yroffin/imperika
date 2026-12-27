# ADR 0017: Robots that shine

Status: accepted (2026-12-27). Completes ADR 0015.

## Context
Flat colours made the robots look like toys in plain plastic. ADR 0015 asks for the cost of any effect to be measured.

## Decision
- The robots use the physical material of Three.js. How a part takes the light (roughness, metalness, its own light) goes
  with its points, like its colour: a robot of many materials is still one shape, and all of them one draw call.
- What they reflect is a small room of lamps, drawn once when the view opens. It does not show the real ship.
- A robot has 3 000 triangles at most, checked by a test. Its shapes are made in code.
- Kept from ADR 0015: no shadow, no post-processing, no imported model nor picture.

## Consequences
- Measured with 24 robots and 12 humans, 1400 by 850 pixels, on a GTX 1060, the mean time per image goes from 0.81 to
  0.89 ms with the whole ship in sight, and from 0.87 to 0.94 ms up close. An older card was not measured.
- The material of Three.js is completed by a few lines of shader. An update that changes it is caught by a test.
- Humans, walls and floors keep their flat colours: beside the robots, it shows. They may follow, one change each.
- Rejected: one mesh per material, which multiplies the draw calls; a glow around the eye, which needs post-processing.
