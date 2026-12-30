# ADR 0024: A camera all around the ship

Status: accepted (2026-12-27). Amends ADR 0015 ("never under the floor, and never looking outside the deck"), ADR 0020 (the
hull open under the deck) and ADR 0022 (the sky above the ship, never seen). The rest of them stays.

## Context
The ark now travels among planets, which are at its horizon and around it. The camera only looks down on the deck: one sees
little of them, and never the ship from below.

## Decision
- The camera still turns around a point at the height of the floor. It tilts from straight above to straight below, and the point
  goes up to 40 tiles beyond the deck. One cannot get lost: R gives the first view back.
- That point has no height of its own. Everything stays told by five numbers, and "above" and "below" by the sign of one.
- The camera stays out of a simple box around the hull. On its line from the point looked at, it is moved to where that line leaves
  the box. From a point inside, a line leaves a box only once: the distance changes without a jump.
- From a point beside the ship, the line may enter the box and leave it. Then nothing can be both smooth and outside: the camera goes
  past the ship at once.
- The floor is held under the pointer from 10 degrees above it, as before. Lower, a pixel is worth too much floor: 0.14 tile
  at 10 degrees, 1.45 at 1 degree. The view then slides with the hand.
- The near limit of the camera follows its distance to the ship, and no more to the point looked at: they are no longer in the same place.
- The profile of the hull goes on until it closes, in the same mesh. It keeps under 10 000 triangles: 9 280, for 8 024 before.
- The planets and the stars stay a background without distance. The camera does not fly to them.

## Consequences
- One can no longer stand between the walls of a room, 3 tiles away and 10 degrees above the floor: the camera would have
  gone through them to come out under the ship.
- What is drawn over everything else, like the mark of the one chosen, must be hidden from below by hand: the hull does not do it.
- The belly only has the light of the reflections and of the shade. It stays readable: no lamp is added for it.
- Measured as in ADR 0022, beside planet b, on a GTX 1060 at 1400 by 850 pixels: 0.45 ms per image from the opening, in v0.14 and now, and
  0.45 from straight below. With the panel open, 0.55, 0.55 and 0.54. That is within what differs from one run to the next.
- Rejected: a point with a height, which would make "under the floor" depend on two numbers; a camera pushed away from the middle
  of the ship, which would no longer look at the point one turns around; crossing the hull quickly to stay smooth.
