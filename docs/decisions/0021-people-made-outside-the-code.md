# ADR 0021: People made outside the code

Status: accepted (2026-12-27). Replaces ADR 0018, and ADR 0015 on imported models, for people only.

## Context
Humans made of simple shapes look childish, however fine the shapes. A face, a hand or a fold of cloth cannot
reasonably be written in code. ADR 0015 refuses imported models until an ADR allows them, with their cost measured.

A trial outside the game, a man and a woman rendered in Blender, gave the look wanted with about 18 500 triangles each.

## Decision
- People, and only them, are imported models: a glTF file, made by a script with Blender, MPFB and the
  assets of MakeHuman. The script and the file made are versioned. Building the game does not need Blender.
- Only works under CC0 or CC-BY come in, read in the file of the work itself and not only on the page of its pack.
  `CREDITS.md` names them all.
- The suit is a work of Elvaerwyn, CC-BY, of which only the shape is kept: its pictures carry logos, ours are drawn anew.
- Pictures hold greys and masks. Skin, hair and suit colours stay in the theme (ADR 0008) and go with the instance.
- The walk and the rest are computed once, when the file is made, and saved as a picture of the bones. The shader reads it
  from three numbers: the place in the steps, the pace, and the place in the rest. No skeleton is computed by the page.
- One `InstancedMesh` per body and per haircut, never one per person. Each has two lists of faces on the same points, for up
  close and for afar, and draws the one that its largest wearer in sight needs: under 160 pixels tall, the few faces do.

## Consequences
- Measured as in ADR 0018, on the same card, mean of six runs with 12 humans of up to 17 300 triangles, 4 900 from afar. Time
  per image: 1.48 ms with the whole ship in sight, 1.55 ms up close, 1.95 and 1.93 ms with the panel open. Before, with bodies
  made in code: 1.04, 1.04 and 1.25 ms. The limit is 2 ms, and with the panel open 2 measures in 12 passed it: little is left.
- The humans take 10 draw calls instead of one, 4 bodies and 6 haircuts, whether 12 or 60 are aboard.
- The file weighs 2.65 MB. All the people come from the same body: they share their faces, their suit and its pictures.
  Each only adds a shape, a skin, its moves and haircuts. A haircut is what costs the most, about 0.2 MB.
- A haircut is made for the head of one of the people, and fits no other.
- The page gets heavier, up to 3 MB, and the crew comes a moment after the deck. When it fails, the page tries again as for the
  link.
- Changing a body needs Blender, and gives a new binary file in the history: to be done rarely, and all at once.
- Another gesture is another animation in the file, no longer lines of shader.
- Beside them, the robots and the deck may look simpler than they do today.
- Rejected:
  - an STL file: neither colours, pictures nor bones;
  - Universal Base Characters of Quaternius, lighter and ready to use, but stylised: kept if the budget cannot be held;
  - the space suit and the diving suit found with the others, for their licences: AGPL, and CC-BY-NC-SA;
  - a skeleton per person, computed by the page and drawn one by one.
