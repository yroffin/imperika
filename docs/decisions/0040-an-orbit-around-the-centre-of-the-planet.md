# ADR 0040: An orbit around the centre of the planet

Status: accepted (2026-12-30). Amends ADR 0039: the length of a turn, the plane of the orbit, and where the planet is from the ship. The rest of it stays.

## Context
In ADR 0039 the ark went around a point above the planet, which was on its left, 25 degrees under the horizon. Its side was not towards the centre of the planet, and it looked as if it went past it. A turn of 24
minutes was too slow to be felt.

## Decision
- In orbit, the ark goes around the centre of the planet, in the plane of the planets, its left side towards that centre and its bow along its way. A turn takes 8 hours aboard, 3 times less than before.
- It comes as before, 25 degrees above that plane, so that the rules of the voyages stay: it is never at the height of a planet on its way. In the hour when its pace grows, it goes down to the plane at the same 12 radii. One
  number from 0 to 1, computed from the ticks as the rest, tells how far it is.
- At the departure, that number goes back to 0 from what it is, by a product of two gentle curves: nothing jumps, also when the ark leaves before the end of the hour. It goes up in 20 ticks. In 30, as long as the bow
  turns, an ark at the ultra speed passed over the planet it leaves at 4.8 radii, for the 5 promised.
- The ark never leans: one angle, the one of the bow, still tells how the whole sky is turned. Neither the page nor what the server sends changes.

## Consequences
- The planet is no longer in the view of the opening once the ark is in orbit: that view looks down on the deck, and the planet is at its horizon. It is there as the ark comes, and V finds it at any time.
- In the first hour, the way really made is not the tangent: the ark also goes down. Then the bow is within 0.1 degree of it. The planet is right on the left of the bow all along.
- The star passes behind the planet at each turn, as all are in one plane. The light on the deck does not change.
- After it leaves, the ark goes on around the planet by 11 degrees at most, for 4 before.
- The world, its format and its rules do not change. Nothing is added to an image.
- Rejected: the belly towards the planet, as real ships do. Written and tried, it made the whole sky lean at each arrival and at each departure, and the ship hid the planet.
