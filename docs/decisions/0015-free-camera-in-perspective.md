# ADR 0015: A free camera in perspective, in few draw calls

Status: accepted (2026-12-27). Replaces ADR 0005. ADR 0021 allows imported models, for people only.

## Context
The isometric view was readable, but held the player at a distance: they want to look at the ship from where they
like. The game must stay smooth on an old graphics card.

## Decision
- A camera in perspective, which turns, tilts and comes closer freely around a point of the deck. Its field is narrow,
  35 degrees, so that the edges are not stretched.
- Never under the floor, and never looking outside the deck: one cannot get lost. R gives the first view back.
- Where the camera is and what is under the pointer are plain numbers in `render/framing.ts`, tested against Three.js.
- Kept from ADR 0005: no roof and low walls; what repeats is an `InstancedMesh`; simple shapes made in code and flat
  colours; no imported model, shadow nor post-processing for now; pixel ratio limited to 2.

## Consequences
- Seen from low, walls hide the crew. Making them fade would be a change of its own.
- Up close, simple shapes show how simple they are.
- The near limit of the camera follows its distance, or the lines of the floor would flicker.
- Models or effects will need an ADR, with their cost measured.
- Rejected: OrbitControls of Three.js, which does not keep the floor under the pointer nor the ship in sight.
