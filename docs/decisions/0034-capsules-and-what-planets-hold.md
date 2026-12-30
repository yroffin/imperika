# ADR 0034: Capsules, and what planets hold

Status: accepted (2026-12-29). Completes ADR 0025 (leaving at once), ADR 0028 (the preparation of a jump), ADR 0031 (a third thing, which needs a mark) and ADR 0032 (cubes come from outside).

## Context
Printers use iron ore and coal, and nothing brought any more aboard. Capsules now fetch some from the planet beside the ark: where the ark goes matters. None may ever be left behind, no cube may be lost, and the works must still always end.

## Decision
- What a planet holds is in `domain`, with the systems: a rule reads it. Its orbit and its size stay in `application`, which only shows them.
- On the deck, a capsule is its cradle, a thing like the others: closed cells, whether it is there or not. So nothing of the paths nor of the works knows that it goes.
- What it does is beside the deck, in `World.Capsules`, with the life of `World.Printers`: from when it can first be used until its first cell is taken away.
- A trip is two ticks: when it left, and when it turns back. The rest follows from them: when it is back, what it has loaded. Calling it back only brings the second one to now. The way back is never longer than the way out.
- Cubes are counted aboard from the tick a capsule is back. Before, they belong to nobody, and no total has to tell those that may still turn back too soon.
- A capsule only goes if it is back before the ark is due to leave: a departure by itself never waits. Only a player makes the ark leave sooner, and then the ark waits: `World.Parting` keeps who asked, until the last one is back.
- That wait is ended by what changes the choice, as an order to leave names its planet. A jump prepared meanwhile holds it, as it holds a departure that is due, and drops it when it begins.
- Asking to leave while capsules are away is an event of its own, `departure_asked`: they turn back at that tick, and the departure comes later. Without it, the journal would not be enough to live the world again.
- The pad is the only mark that a rule reads, and only when a plan is judged: a target with a capsule outside the middle of a pad is refused, `no_pad`. Aboard, the place where nobody stays is worked out from the capsule. A capsule is the only thing that keeps the mark it
  covers, and a pad the only mark that may lie under a thing.
- For who carries, a capsule is one more place to empty, with a number of side of its own after those of a printer. It is emptied before it is taken away, under the rule of ADR 0032, and one that is away counts as not empty.
- The server sends how many ticks a capsule is from its cradle, on the way out as on the way back. The page makes the flight out of this number alone: one called back in the middle of its rise comes down from where it is.
- Format 12 tells that there may be capsules. An older world has none, and nothing to convert.

## Consequences
- A target is still always reached: a capsule to be taken away is back within an hour, never goes again, and holds 16 cubes at most.
- Without a capsule, nothing changes: the digest of a year is the one of before.
- A tick with 10 printers and 10 capsules at work takes 0.088 to 0.1 ms, close to the limit. To stay under it, the ground of the deck is kept from a tick to the next to be filled again, and a search for a way gives up early when it starts from a pocket closed by a crowd. No life
  depends on either. With printers alone, a tick goes from 0.090 to 0.057 ms.
- Two draw calls more, one for the cradles and one for the pods. When their pads are the first marks aboard, the marks add their own, as before.
- With 10 capsules full on their cradles, an image takes 0.033 ms more, 0.424 for 0.391, and 0.022 to 0.035 ms with the 10 in flight, on a GTX 1060 at 1400 by 850 pixels, for a limit of 0.05.
- A capsule away is at most 250 bytes in the news of each second.
- Rejected: opening the cells of the cradle while the capsule is away, which would have someone standing there when it is back; counting the cubes from their loading, which makes the total aboard wrong for an hour.
