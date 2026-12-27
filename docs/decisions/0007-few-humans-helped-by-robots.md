# ADR 0007: Few humans, helped by robots

Status: accepted (2026-12-27)

## Context
The deck is lived in, as in a city builder. The game must not slow down, and each loss must count. Yet twelve
people cannot keep a ship going.

## Decision
- About twelve humans, each with a name, needs and a temper. Their death counts.
- Twenty to forty robots, without a name: a task, a battery, breakdowns. They can be lost.
- Budget: 60 of them in all, 60 images per second on a GTX 1060, a tick under 0.1 ms.

## Consequences
- The rich behaviours are for the few; the many stay simple.
- The difficulty moves from drawing to making the humans believable: needs come one at a time, one change each.
