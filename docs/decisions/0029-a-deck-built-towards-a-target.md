# ADR 0029: A deck built towards a target

Status: accepted (2026-12-28). Amends ADR 0014 (who goes to work is in the share of the choices) and ADR 0016 (the hull is no longer a wall like the others; building goes by zones of cells, not by
tiles). Completes ADR 0025 (one more order for players).

## Context
Every world had the same deck, which nobody could change. Players are to lay it out, and what they order is to be made by those aboard, little by little, whether someone watches or not. Meanwhile players
change their mind, the server stops, people sleep where a wall should come.

## Decision
- The world keeps two plans: `Deck`, as it is, and `Target`, as it is wanted. It is the desired state and the actual one of Kubernetes. An order of a player only writes the target. Life, paths and needs only
  know the deck.
- No list of works is kept. Who is free compares the two plans, takes the nearest cell that differs, changes it, and looks again. So a target changed on the way, an order received twice or a server stopped in the
  middle need no rule of their own.
- The order and its event hold the target, whole: 4 KB. The world is still replayed from its seed, its presences and its orders. The last target wins, as a whole.
- A target that cannot be one for this deck (another size, an unknown sign, other cells of hull, void, wall or door) is an error of the page: 400, and no order is taken. One in which nobody could live (floor in
  several pieces, no room for everyone in the dormitory, the greenhouse or the engines) is refused at the tick, by the rules, without an event. Only the target is judged, never the deck during the works.
- Nothing is made over something else: what is there is taken away first, down to the corridor. They are two works.
- The floor never changes under anybody, and nobody is pushed aside. A cell is not worked on while someone stands or will stop there; the end of a work waits for who passes. Who stays freely on a cell to be changed
  leaves it at once; a meal or a sleep goes to its end.
- Each works beside their cell, and one person per cell. Needs come first, then the company a low morale lacks, then the works, then a room by chance. Who works is, for the morale, as who walks.
- The hull is a place of its own, `hull`: no works change it. It is what is within 2 cells of the void in the first plan.
- A room is a zone, with or without walls: no rule looks for walls. Company is counted by kind of room: two dormitories are one, whatever is between them.
- The news hold the cells that changed, and the target only when it did. The page changes its mesh in place: void and hull never change, so the number of boxes does not either. The hull is made before the deck: Three.js
  draws first what has the older material, and from below the deck would otherwise be drawn for nothing, for 0.25 ms per image.
- A plan is drawn by strokes, which only go from a page to the server: a zone on a rectangle of cells. The server applies them to the present target, and answers with the plan, its areas and why it would be refused. It is a
  dry run: the page computes no rule, and sends back the plan it was given with the order. It asks one question at a time, about the last strokes.
- While the builder is open, the mesh of the deck shows the plan drawn. Two more draw calls mark it: small squares on the cells that are not so yet, and squares over the cells aimed at and those of a refusal. They leave the
  scene when it closes. What is ordered and not built is read by the page from the two plans it has: it is not a rule.
- The cell under the pointer is found along its line, from the height of the walls down to the floor: at the ends of the ship, seen from straight above, the top of a wall is 1.5 cells beside its foot.
- Who goes to work is as frequent as the choices of a room while there are works. It joins them in their share of the journal, with one line when they start and not one for each cell.

## Consequences
- Format 9. An older world gets the new first plan, which differs by the sign of the hull alone, as its deck and as its target: everyone keeps their cell and their way. Without works, a crew lives exactly as before:
  a test compares a year of it with a digest taken before.
- A zone of 100 cells is made in about 75 ticks, 75 seconds of real time. The dormitory and the greenhouse, exchanged, take 305 to 470 ticks for 1 185 cells.
- A tick takes 0.025 ms without works, for 0.022 before, and 0.12 ms on average while two rooms are exchanged, for limits of 0.1 and 0.3.
- Time per image, measured as in ADR 0025 at 1400 by 850 pixels: 0.62 ms before and after, 0.64 during works. The limit was 0.05 ms more.
- With the builder closed, an image takes as long as before: 0.57 and 0.58 ms. Open, it takes 0.01 ms more, and 0.04 more with 960 cells marked and 680 lit, seen from straight above.
- A draft of 100 strokes over the whole deck takes 0.8 ms, for a limit of 5.
- Resources are without limit: nothing counts what is made. They will be a change of their own.
- Works do not change morale: 69 on average with 300 cells changed each day, for 72 without. A fifth room does: with a common zone, chosen by chance like the others, humans are more often alone, and their morale
  falls to 47. What a zone does for morale is left to a change of its own. A deck without one does not change.
- Works go on under the Vigil, and do not ask it: what is taken away can be made again, and nobody can be hurt.
- Rejected: the gestures of the player in the order, which may not fit the target they reach, and do not give the same plan twice; a list of works, to be mended at each change of target; pushing people out of the way;
  a deck that changes at once, which would leave nothing for the crew to do.
