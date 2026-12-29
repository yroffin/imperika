# Change 0028: The systems in a file

Goal: the systems the ark can go to, their star, their planets, what is gathered there and how they look, are described in one YAML file, so that a value, a planet or a system is changed in one place.
Specs: production.md, simulation.md, display.md, admin.md. New ADR: the file of the systems, and what the version of a file of `config/` protects; it amends ADR 0008 (the colours of stars and planets come from the file), ADR 0022 and ADR 0027 (the skies move; ADR 0027 refused such a file, "which nobody would edit": now somebody does) and ADR 0034 (what a planet holds leaves the code).
Written on top of changes 0025 and 0026, to be delivered first; it needs nothing of 0027. Nothing new is seen or done by the player: today's two systems stay exactly as they are.

Acceptance criteria:

The file:
1. All of it is in `config/systems.yaml`, given with this change: copy it as it is. The orbits and the look are those of the code of v0.25, what is gathered is the table of change 0025. The constants of `domain/system.go` and `application/sky.go`, the names of i18n.ts, the colours of theme.css and the clouds of `render/planets.ts` go away: nothing is written twice. The software of a world stays in `technologies.yaml`, which names its system and its planet.
2. It is read as `technologies.yaml` is (change 0026): in the binary, once at the start, by `infrastructure`; `SYSTEMS_FILE`, when set, names another one. `domain` gets what a rule reads (ids, order, what is held), `application` the star and the orbits, neither knows YAML. The sandbox lives by the same file.
3. A new value, planet or system is only a change of this file, and of the sky for a system (8): no code, no page. A test adds a planet and a third system to a copy of it, travels and jumps there, gathers, and draws them. The types of the pages no longer list the systems nor the planets: the server sends their names, their colours and their clouds in the welcome, and to the page of the observer.
4. A mistake stops the start, and says which, with the line. Refused: an unknown field; a colour that is not one; an id twice in its list, or not made of a to z, 0 to 9 and _; no system; fewer than 2 planets or more than 8; planets not from the closest to the farthest; a length, a distance or a time not above 0; a period under 9 days, which the ark cannot follow; a planet closer to its star than 15 of its radii;
   a planet whose distance and period do not fit those of the first one of its star (Kepler, within 2%, as the test of today): it finds a wrong digit; no material held, more than two, twice the same, or one that is not raw in `technologies.yaml`; a software on a world that is not there.

The version and the worlds already begun:
5. `version` is the shape of the file, not its content: it only grows when a field changes its meaning or goes away. The server says which one it reads, and refuses any other. This holds for `technologies.yaml` too, which already has the field.
6. The content has no number to keep by hand, which one would forget: the server knows it by its digest. The journal notes when a server starts with another `systems.yaml` than the one before, as change 0026 does for the technologies.
7. A saved world keeps living with a changed file. Its voyage keeps its ticks. A capsule away brings what it left for; the next one follows the new file. A changed orbit only moves what is seen, since no place is saved. A file without a system or a planet the world still uses is refused, saying where it is used: the one the ark is in, beside, comes from or goes to, the voyage before, the course chosen, the jump
   prepared, a trip of a capsule. The journal shows the id of what the file no longer names. The first system and its first two planets are only for a new world.

The skies:
8. The stars stay in binary files made from the catalogue: there are more than 8 000 for each system. `assets/sky/make.mjs` now reads the place and the turn of each system from `config/systems.yaml`, and makes one file for each, named by its id. A page finds it by this id, and only loads the one it needs. The two of today stay the same, to the byte.
9. The script keeps beside the skies the values each was made with. `make check` fails when a system of the file has no sky, or one made with other values, and says to run the script. A server whose pages have no sky for a system of its file refuses to start; without pages, as in `make dev`, it does not look.
10. The exception for CC BY-SA 4.0 now names the folder of the skies, where nothing else may be. CREDITS.md and its test follow.

The tests of the voyages (never too close to the star, no jolt) run on each system of the file. With the same materials held, the digest of a year does not change. No world has to be converted. No name is looked for in a tick: ids become ranks when the file is read. A tick stays under 0.1 ms (ADR 0034). The time per image does not grow. `.env.example`, `.dockerignore` and AGENTS.md follow.

Out of scope: a third system in the game, the solar system (the Sun is there the star itself, and the Moon goes around a planet: its own change will add what it needs to the file), several stars in a system, rings, moons, orbits that are not round, reading the file again without a new start, editing it from the game, asking the archive.
