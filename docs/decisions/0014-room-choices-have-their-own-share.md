# ADR 0014: The choices of a room have their own share of the journal

Status: accepted (2026-12-27). Completes ADR 0012.

## Context
36 people choose a room about 600 times per day aboard. In a journal of 100 000 events, they would push out in three
real days the interventions and the visits, which are rare and are what a world is replayed from.

## Decision
- The journal keeps the last 100 000 choices of a room, and the last 100 000 of all the other events.
- The admin page leaves the choices out unless asked for. The server does it, so that a page of 200 events stays full.
- One table with an index for each part, not two tables: the events keep one order and one numbering.

## Consequences
- The numbers of the events kept have gaps, once the oldest choices are gone.
- A world can be replayed from its birth as long as its other events are all kept: the choices follow from the seed.
  A world born before its crew can only be replayed from a copy.
- Writing them has a cost: a server stopped for a week takes about 30 seconds to start, most of it for the journal.
- Another kind of event as frequent will need the same question asked again.
