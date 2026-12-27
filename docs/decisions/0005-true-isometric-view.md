# ADR 0005: True isometric view, in few draw calls

Status: superseded by ADR 0015 (2026-12-27)

## Context
The inside of a ship must be read at a glance, and the game must stay smooth on an old graphics card.

## Decision
- An orthographic camera at the isometric elevation (35.26°), turning by quarters.
- The deck has no roof and low walls.
- What repeats is drawn with an `InstancedMesh`: the deck is one draw call, and the lines of
  its small cubes two.
- Simple shapes made in code and flat colours. No imported model, shadow nor post-processing for now.
- Pixel ratio limited to 2.

## Consequences
- No loading, and nothing to draw by hand before the game is fun.
- A deck that changes means building its mesh again: rare enough.
- Models or effects will need an ADR, with their cost measured.
