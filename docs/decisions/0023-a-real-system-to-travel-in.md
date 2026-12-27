# ADR 0023: A real system to travel in

Status: accepted (2026-12-27). Replaces the place and the direction of the ark in ADR 0022; the rest of it stays.

## Context
The ark must be somewhere and go somewhere else, and one must see it. Its sky is already the real one. The world
must stay small, whole and replayable, and the page computes no rule (ADR 0001, ADR 0004).

## Decision
- The system is HD 110067: six planets close to each other, whose orbits are well known. Sizes, orbits and dates are those of Luque et
  al. 2023, from the NASA Exoplanet Archive. They are constants of the code: the game asks nothing to the archive.
- `domain` holds the rule: stay 5 days, travel 2, draw the next planet. The world keeps its last two voyages, in whole numbers:
  planets, departure, arrival. Two, because the ark leaves from the side of the planet where the voyage before put it.
- `application` computes the places from the tick, with real numbers, when they are sent. Nothing computed goes back in the world,
  so that a rounding never gives two lives to the same world.
- The server sends, in each news, the direction, the apparent size and the lit side of the star and of each planet, on axes that do
  not turn, and beside them the angle of the bow, now and at the end of its turn. The page turns the whole sky by one angle, and slides.
  With reduced motion, it takes the end of the turn at once.
- On its way, the ark is on the line between the two planets as they are at each moment. A line fixed in space would leave
  with a jolt: planet b moves by 0.4 of its radius at each tick.
- Orbits are round and in one plane, the one of the deck. The Sun is in it, since the planets were found passing in front of
  their star. The angle left free around the Sun is chosen by eye, in `assets/sky/make.mjs`, which makes `sky.bin` again.
- The planets are drawn by code, in colours of the theme, without picture, in 2 draw calls at most with the star.
- The world takes format 5. The journal gets a field for the planet, in a new migration.

## Consequences
- The bow points to the planet to reach, so that planet is at the horizon, ahead. The view of the opening looks down and
  astern: it shows the planet one is beside, not the one to come.
- That line passes within 3 radii of the star about once in 20, and through it once in 63. The ark stays above the plane
  of the planets, so that only the star can be in the way.
- The sky holds 8 412 stars. The closest, HD 110376, is 1.8 light-years away in the catalogue: distances have errors, and such a neighbour may
  be nearer or farther.
- Changing the length of a stay or of a voyage changes nothing to the voyage under way: its ticks are saved.
- Measured as in ADR 0022, beside planet b, on a GTX 1060 at 1400 by 850 pixels: the mean time per image goes from 0.41 to 0.44 ms with the
  panel closed, and from 0.50 to 0.52 ms open. One draw call.
- The places take about 0.03 ms of the server at each tick sent, and nothing in the ticks caught up or in the sandbox.
- Rejected: saving places, which would have to be converted and could drift; computing orbits in the page, which would hold a
  second truth; an opening view towards the bow, which would hide the crew behind the walls.
