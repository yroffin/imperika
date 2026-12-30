# ADR 0039: The ark in orbit

Status: accepted (2026-12-30). Amends ADR 0023: the ark leaves a planet from where its orbit has taken it, and no longer from the side where the voyage before put it. The rest of it
stays. It also changes the view of the opening.

## Context
Beside a planet, the ark did not move: for 2 hours of real time, the sky was a picture. An orbit gives it a slow life. It must stay a thing to look at: no rule may depend on it, and
the world must neither change nor grow.

## Decision
- The ark goes around any planet in 1 day aboard, at 12 radii from its centre, the way the planets go around their star. The pace grows in 1 hour. Both numbers are constants of `application/sky.go`:
  they are a choice of the game, not a fact of a planet, so they are not in the file of the systems.
- The bow follows the tangent. The place beside a planet already followed from the bow: with the planet at 90 degrees on the left, turning the bow is enough, and one angle tells all of
  it. The planet is 25 degrees under the horizon, and no longer 40.
- The angle is computed from the ticks the world already keeps: the arrival and the departure of its last two voyages. The world, its format, its rules and its orders do not know the orbit.
- The pace grows by the same gentle curve as a voyage. The angle is the sum of that curve, written as a formula: nothing is added up from tick to tick.
- At the departure, the place left is no longer a fixed point: it goes on around the planet for 30 ticks, from the pace it had, which may not be the whole one, down to nothing. The bow adds the short
  way to the planet to reach. That way is chosen once, from where the bow will rest: chosen again at each tick, it could change side.
- The view of the opening looks from 24 degrees, and no longer 45: the bow stays at the lower right, and the planet is at the upper right.
- With reduced motion, the page takes the sky once in 60 ticks beside a planet. The server sends the same thing to all, at each tick.
- A capsule turned by a quarter at most, one way or the other: the limit was right on the left, where the planet now is. The limit is now 45 degrees from there.
- The panel says "En orbite : HD 110067 b". With "En orbite autour de", it went to a second line in a window 1120 pixels wide.

## Consequences
- A world saved before shows the ark at another place around its planet: nothing else changes for it.
- On 300 voyages of each system, after 6 lengths of stay and at the 4 speeds: the bow turns by 11.35 degrees in a tick at most, for 11.25 before, and the pace of the ark changes at the departure by
  0.002 radius of the planet per tick. The ark never comes closer than 5.05 radii to the planet it leaves, nor than 5.8 to another.
- The ark is less high above the planets: 5 radii of the one it is beside, for 7.7 before. A planet put in the file between two others that are 1.7 times smaller could be passed at less than 3
  radii. The tests of the voyages go through every system of the file, and would tell.
- The planet to reach is never far under the horizon any more: 25 degrees at most on the voyages tried, for 85 before.
- The sky of a tick takes about 0.02 ms of the server, for a limit of 0.3, and nothing in the ticks caught up. Nothing is added to an image.
- Rejected: a real orbit, whose length would come from the mass of the planet: more than 3 days aboard for HD 110067 b, too slow to be seen; a bow that stays still, with the planet going around the
  ship: it would pass behind the hull and the panels; an orbit kept in the world, which ADR 0023 refuses.
