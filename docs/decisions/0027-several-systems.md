# ADR 0027: Several systems

Status: accepted (2026-12-28). Amends ADR 0022 (one file of stars, one file under CC BY-SA) and ADR 0023 (one system).

## Context
The ark is to go from one star to another. Until now the planets, the star and the sky were those of HD 110067, written as the only ones there could be.

## Decision
- A second real system: HD 136352, 47.9 light-years from the Sun, with three planets. Its orbits, sizes, dates and star are those of Ehrenreich et al. 2023, from
  the NASA Exoplanet Archive, as constants of the code. The rules and the ways of ADR 0023 to 0026 are the same in both.
- `domain` holds the name of each system and the letters of its planets, `application` its star, its orbits and its distance to the Sun. The world keeps the name of
  the one it is in: format 8, where an older world is at HD 110067.
- A planet stays a letter, and is known with its system. In the world, all planets are those of the present system. An event names both: the journal gets a field in a new
  migration. A line with a planet and no system is older, and is read as HD 110067: nothing is written again.
- One file of stars for each system, made by the same script. Each has the Sun in the plane of the orbits. A page only loads the one it needs.
- The star of a system is left out by its number in the catalogue, HIP 75181. The catalogue puts it 0.13 parsec from the place of the archive: by its
  distance, it would be a false star of magnitude -4.6. HD 110067 is not in the catalogue. The script stops when it does not find what it must leave out.
- The exception of ADR 0022 for CC BY-SA 4.0 now names two files, `sky.bin` and `sky-hd136352.bin`, and nothing else. A test checks it.
- The server tells the page all the systems when it opens: one that is open needs nothing more when the ark is elsewhere.
- What the page needs to draw the planets of each system is made once, when the view opens, for one draw call at a time.

## Consequences
- `sky.bin` is the same, to the byte. The other one holds 8 684 stars, 69 KB. The Sun is among them, at magnitude 5.7, the 3 461st.
- Without players, a world has the voyages it had: a test holds a year of them, from before.
- No order leads to the second system yet: tests put a world there.
- On 300 voyages of the second system: never within 3.1 radii of the star nor 7.7 of a planet, the planet to reach aside by 39 degrees at most. The longest step after a change of
  speed is 790 000 km, a little more than in the first system: its planets are farther from each other.
- Measured on a GTX 1060 at 1400 by 850 pixels, 600 images without a pause, panel closed: 0.55 ms per image before and after, 0.54 in the second system. What surrounds the ark still
  takes 0.02 ms of the server.
- Rejected: a name for each planet in one list, such as `hd136352-b`, which would change every world and every line of the journal; the systems in a file or in the database, which
  nobody would edit.
