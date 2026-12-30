# ADR 0038: The file of the systems

Status: accepted (2026-12-30). Amends ADR 0008 (the colours of the stars and of the planets come from a file of the server), ADR 0022 and ADR 0027 (the skies move, and the exception for CC BY-SA names their folder; ADR 0027 refused such a file, "which
nobody would edit": now somebody does) and ADR 0034 (what a planet holds leaves the code). Completes ADR 0036 (what the version of a file protects).

## Context
A planet was written in five places: its name and what it holds in `domain`, its orbit in `application`, its name again in the texts of the page, its colours in the theme, its clouds in the 3D view. The place of its star was in a sixth, the script of the skies. One more system touched all of them.

## Decision
- All of it is in one YAML file, `config/systems.yaml`, embedded in the binary and read once, at the start. `SYSTEMS_FILE` names another one. Only the far stars stay in binary files: there are more than 8 000 for each system.
- `domain` gets what a rule reads: the ids, the order and what is held. There, a system is a rank in the file and a planet a rank in its system: no id is looked for in a tick. `application` gets the rest, in an `Atlas`: names, stars, orbits, clouds. Each checks its own part, and the reader finds the line.
- `infrastructure/files` reads what the files of `config/` have in common. `systems` and `technologies` each read one.
- The world and its events are saved with ids, as before: `hd110067` and `b`. A file without one that the world still uses stops the start, and says where it is used. The journal, which is only read, shows the id of what is no longer there.
- `version` protects the shape of a file, not its content. It only grows when a field changes its meaning or goes away: a new field is refused by an older server anyway, since it does not know it. The server reads one version, and refuses any other before it looks for other mistakes. This now holds for both files.
- The content has no number, which one would forget to raise: it is known by the first 12 signs of its SHA-256. The world keeps them, and the journal notes when a server starts with another file. A world saved before this change has none, and its first start is not told.
- A period under 9 days, a planet within 15 radii of its star, or one that does not fit the law of Kepler within 2 % is refused. The first two are what the ways of ADR 0023 hold for; the third finds a wrong digit. The tests of the voyages run on every system of the file.
- The server sends the names, the colours and the clouds with the welcome, and to the page of the observer. In the page, a system and a planet are plain texts, no longer lists of types.
- `assets/sky/make.mjs` reads the same file, and makes `web/src/render/skies/<id>.bin` for each system. Beside the folder, `skies.json` keeps the values each was made with: a test fails when they are not those of the file, and says to run the script.
- The build puts the skies in `assets/skies/`, with their ids in their names. A server whose pages have no sky for one of its systems refuses to start. Without pages it does not look: `make dev` drops the page of an old build first, since its pages come from Vite.
- The exception for CC BY-SA 4.0 is now the folder `web/src/render/skies/`, where nothing else may be. A test checks it. `skies.json` is ours, and is beside it.
- The script needs a YAML reader: `yaml`, a development dependency of `web/`, which is never in the page.
- With more than two systems, a player chooses which one to jump to: the course shows them only then.

## Consequences
- A test adds a planet and a third system to a copy of the file, travels and jumps there, gathers and draws them, without a line of code.
- An id is for ever once it was played.
- The two skies are the same, to the byte, and so is what the server sends of the stars and the planets: compared on 57 600 ticks. The digest of a year does not change, and no world is converted: the format stays 14.
- A date in BJD is a large number, and what is left after a subtraction is noise beyond a millionth of a day: it is rounded there.
- A tick takes as long as before: 0.013 ms aboard, 0.050 with 10 printers, 0.067 with capsules, 0.092 with printers that study, for a limit of 0.1.
- An image takes as long as before, on a GTX 1060 at 1400 by 850 pixels, without a pause, in the same world: 1.27 ms for 1.30, which is within what two runs differ by.
- Another `systems.yaml` given to an image already built can change values and add planets, but not add a system: its sky must be in the pages.
- Rejected: one file for the technologies and the systems, which are not changed together nor by the same reasons; the software of a world in this file, which would write its id twice; a number for the content, to be raised by hand; the skies computed by the server, which would need the catalogue, 34 MB;
  reading an older version of a file, before there is any.
