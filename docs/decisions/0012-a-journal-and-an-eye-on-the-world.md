# ADR 0012: A journal, and an eye on the world

Status: accepted (2026-12-27)

## Context
Much happens when nobody plays. The world must be seen evolving without the interface of the game, its behaviours
understood, and sometimes pushed. All this is painful to add once the rules are written.

## Decision
- Whatever the rules decide leaves an event: a number, a tick, what, and why. `Step` returns them with the world.
- The journal and the world are saved in the same transaction. The journal keeps the last 100 000 events.
- An admin observes: they receive all the news and the events, and are never a presence.
- An admin intervenes by an order, obeyed at the next tick, signed in the journal. It follows the rules, the Vigil included.
- A sandbox lives copies of the world as fast as it can, to see where the rules lead.

## Consequences
- A rule costs one more line, and its sentence in French.
- What happened alone and what was provoked can always be told apart.
- Once the first events are gone, a world can be replayed from a copy, no longer from its birth.
- Too many events would hide what matters: decisions, not moves.
