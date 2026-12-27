# ADR 0008: One theme file, for the panels and the 3D

Status: accepted (2026-12-26). Same principle as pantryradar.

## Context
Agents scatter colours. Here they would be in two places, the styles and the 3D view.

## Decision
- `web/src/theme.css` holds the font and every colour, named by role (`primary`, `wall`,
  `vigil`). The 3D view reads the same variables when it starts.
- One dark theme: the game happens in space.
- The font, Geist, comes from an npm package: nobody is told about the visit.
- A test refuses a colour written elsewhere. A colour missing from the file stops the view.

## Consequences
- The whole mood changes in one file.
- The icon is an image: it does not follow.
