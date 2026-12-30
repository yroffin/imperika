# ADR 0004: One tick per real second, and replayable chance

Status: accepted (2026-12-27)

## Context
The world lives day and night. Too fast, a night of sleep would be months aboard; too slow, nothing would
happen under the eyes of the player. A bug seen once must be seen again.

## Decision
- One tick is one minute aboard and one real second. A day aboard lasts 24 minutes: 20 days go by in a night
  of 8 hours.
- No pause and no speed in the real world. The sandbox (ADR 0012) goes as fast as it can.
- `Step(world, input)` is a pure function: it returns the next world and what happened. The input is all that comes
  from outside: a player watching, orders.
- Chance comes from a generator whose state is in the world, and never leaves the server.
- After a stop, the missed ticks are lived one by one, 7 days at most.

## Consequences
- A seed and the inputs are enough to replay a world. The journal holds the inputs, and a test proves it.
- A tick must stay under 0.1 ms, or a start after a long stop would last minutes.
- The page smooths moves between two ticks.
- Changing the pace later moves every duration of the rules: to settle early, by playing.
