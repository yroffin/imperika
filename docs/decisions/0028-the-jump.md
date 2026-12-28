# ADR 0028: The jump to another system

Status: accepted (2026-12-28). Amends ADR 0023 (a sky in each news), ADR 0025 (orders of the course, a planet chosen is used at the departure) and
ADR 0026 (a stop is named by its departure, reasons not to change speed). Uses the systems of ADR 0027.

## Context
The ark can be in two systems, and nothing leads from one to the other. A jump is the largest decision players take: it is shared, it cannot be undone once begun, and one must see it
without ever seeing two systems at once.

## Decision
- `domain` keeps the jump asked for, with the ticks when it begins and ends, and the tick from which the engines may jump again. A world without them has no jump and its engines ready: format 8
  does not change.
- Two orders for players, `prepare_jump` and `call_off_jump`. Both name the stop, like those of ADR 0025. At the tick when the jump begins, calling off is too late.
- From the order to the arrival, the course, the speed and the departure are held by one question, `Held`. A departure that comes due waits, and happens at the tick when the jump is
  called off. Once the jump begins, that departure and the planet chosen are dropped, without an event of their own: the one of the jump tells it.
- The arrival makes up a voyage, as a new world does: from the planet before the farthest one to the farthest, between the beginning and the end of the jump. The voyage before is the same. So all the planets of the world
  are always those of its system, the rules and the places in the sky need no special case, and the stop has a name of its own.
- During the jump the server sends neither system, nor voyage, nor sky: a page cannot show what it does not have.
- The page fades what it has in 1.5 seconds, and only changes system once nothing of it is seen. After missed ticks, all is in place at once. The stars of the other system are
  loaded as soon as a jump is asked for, and kept.
- The dust goes by at the pace of the ultra speed during a jump: it is only a look.
- "See the Sun" uses the view of ADR 0025: in every file of stars, the Sun is along x. The server says whether it is seen, from its distance.
- The page asks to confirm a jump, as nothing stops it later. Calling off asks nothing.

## Consequences
- A world is still replayed from its seed, its presences and its orders. Without players, nothing changes.
- One player may call off what another has prepared, and they may do so without end: no rest is asked for a jump called off.
- The Sun is a faint point among others: only its name tells it. The closest star as bright is 0.85 degree away.
- On a phone, the course is too high for the window: all of it scrolls, and no more only its list.
- Measured on a GTX 1060 at 1400 by 850 pixels, panel closed, the middle of 60 runs of 300 images, the systems by turns in the same page: 0.60 ms per image before, 0.61 now in each system, 0.58 during a
  jump. The limit was 0.05 ms more.
- Rejected: a voyage of a special kind between two systems, which every rule of the voyages would have to know; sending the old sky until the end, with a sign to hide it; a fade
  through a colour, which would hide the crew.
