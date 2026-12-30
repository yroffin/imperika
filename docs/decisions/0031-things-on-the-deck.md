# ADR 0031: Things on the deck

Status: accepted (2026-12-29). Completes ADR 0016 (what a cell is) and ADR 0029 (what a target holds, and why it is refused).

## Context
The deck had floors, walls and doors. It now has things that take several cells and have a side: a reserve, a printer. They are placed, built and taken away like the rest, and people walk around them.

## Decision
- A thing is a kind, a corner and a way. It is known by its place: moved or turned, it is another one. Both plans hold a list of them, `Deck.Things`, 32 at most.
- Its 16 cells also have a sign of their own in the rows, `T`, which cannot be walked on. Paths, cuts of the floor, areas and works then know a thing as they know a wall, without looking at the list. The list only tells which one it is.
- Two cells `T` of different things differ. So a printer turned on its place is to be made again, though no sign changes.
- On the deck, a thing is listed from its first cell made to its last one taken away, and is whole when its 16 cells are there. Nobody makes a cell of a thing while another one of the deck has a cell in its way:
  a cell never belongs to two of them.
- There is one order for the list, by rows. Two plans with the same things are the same, whoever drew them.
- A target whose signs and list do not say the same is an error of the page: 400. One in which a thing could not be used, or with printers and no reserve, is refused by the rules, like a room too small.
- A thing takes the marks it covers, as a wall does. No zone, wall nor door drawn later goes over it: only what clears takes it away, whole.
- Each kind is one mesh, only for those that are whole. The others are low blocks of the mesh of the deck, which has a box for each cell anyway.
- Format 11 holds the things and the stock at once, though nothing uses the stock yet: the world is only converted once.

## Consequences
- A target is still always reached: what is to go can always go, a thing in the way included, and what is left closes cells, one of which never cuts the floor. Tests hold it on targets drawn by chance, and over a year with an order each day.
- Without a thing, a crew lives exactly as before: the digest of a year does not change.
- A tick takes 0.023 ms, as before. During works, 0.143 ms for 0.140, and 0.146 for 0.128 with many walls, for a limit of 0.3.
- 32 things take 0.034 ms more per image, 0.470 for 0.436, on a GTX 1060 at 1400 by 850 pixels, for a limit of 0.1. Two draw calls.
- Rejected: a list alone, which every search on the floor would have to read; a sign for each kind and each way, which would still not tell two things side by side; a new thing begun while the old one goes, which leaves cells of both.
