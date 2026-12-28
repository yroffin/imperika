# ADR 0026: The speed of the ark

Status: accepted (2026-12-28). Amends ADR 0023 (a voyage takes 2 days, and its ticks never change) and ADR 0025 (a stop is named by
the tick of its arrival). ADR 0004 stays: time has no speed.

## Context
A player sets how fast the ark goes, also on the way. The arrival then moves, and so do the planets: the place to reach, the line to it and
the bow are others. The world must stay in whole numbers, and nothing may jump on the screen.

## Decision
- `domain` keeps the speed, and for the last voyage its changes: the tick, and the arrival and speed before it. A voyage allows 61 at most. For
  the voyage before, its arrival is enough. Format 7: an older world is at cruise, without changes.
- A change multiplies the ticks left by the ratio of the two lengths, rounded to a whole tick. So a speed is a length of voyage: the share of
  the way made is what is left, divided by that length.
- `application` computes the place on the way before the change and on the way after it. For 30 ticks, the ark goes gently from one to the other.
  At the change, both have the same share of the way made. The bow turns likewise.
- Around the star, a new way keeps the side the ark is on, when it is within 30 radii of the star. Each way alone could choose the other
  side, and the ark would go through the star.
- Whatever the way, the ark is pushed away from the star, gently, under 3.02 radii. Between a fast way around the star and a slow one, it would
  cut the corner: down to 2.2 radii with the ultra speed.
- A stop is named by the tick of the departure that leads to it. An order about the speed names none: it is right for this voyage and for
  the next ones.
- For each speed, `domain` says whether it may be chosen, or why not and how long to wait. Several reasons: the one that ends last. When the
  wait would end too close to the arrival, the reason is the arrival.
- The journal gets a field for the speed, in a new migration.
- The page chooses how fast the dust goes for each speed: it is only a look.

## Consequences
- Tried before writing it, on 4 000 voyages with 26 000 changes at random: without the side kept, the ark had to cross 2.6 million kilometres in
  30 minutes, and 2 voyages came within 3 radii of the star. With it, the closest was 3.03 radii.
- The bow may turn by 95 degrees after a change: the planet to reach may be aside again for 30 minutes.
- The planet to reach goes down to 85 degrees under the horizon, and no longer 77. The search of ADR 0025 still finds a clear view there.
- The engines rest for 1 hour between two changes. It was 6 hours at first, as long as a whole ultra voyage: one could not slow down again.
- `application` remembers the ways of the voyage, which never change: only the last one is computed, at the tick of a change. What surrounds the
  ark takes 0.02 ms of the server at each tick sent, whatever the changes, for a limit of 0.3 ms. The memory is not saved: after a start, the ways
  are computed again once, and a test checks that the places are the same without it.
- Without players, at cruise, voyages are those of today. With other speeds, a year has about 41, 61 or 70 arrivals and not 52. The ultra
  speed came last: 4 times as fast as the fast one, with the same rules.
- Rejected: saving the place at each change, which ADR 0023 refuses; a new line from where the ark is, which would need that place too; a voyage
  whose length depends on the distance, which is out of the change.
