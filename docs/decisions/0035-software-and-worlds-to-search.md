# ADR 0035: Software, and worlds to search

Status: accepted (2026-12-29). Completes ADR 0032 (recipes) and ADR 0034 (what planets hold, what a capsule does).

## Context
There was one recipe, known from the start, and capsules went alone for cubes. There are now ten materials and five recipes, four of which are to be found on worlds where people once lived. A software must never be lost, a player alone decides
to search, and the pages must not tell what is still to be found.

## Decision
- Materials, recipes and what a planet has, its materials and its software, are tables in `domain`, each in one place. A material is known by its rank in the numbers of the stock: a new one goes at the end, never between two others.
- A software has no name of its own: it is the recipe it gives. `World.Software` lists those aboard, for all the printers. Nothing ever takes one away.
- Whether a world was searched is not kept: it is when the ark has its software. Nothing can then say one thing and the other.
- A search is asked of one capsule, `CapsuleAt.Search`, with who asked. It is a trip like the others, of the same length, for no material: `Of` empty while it is away. Going, coming back, being called back and the wait of the ark are the rules of ADR 0034, unchanged.
- The software is aboard at the tick the capsule is back, if the trip was not cut short. Cut short, the search is over and must be asked for again.
- One rule, `World.Searching`, tells whether a capsule may be asked, or why not. The order asks it and the pages receive its answer.
- An order is taken even when the capsule cannot go yet, or would not be back in time: it waits as for cubes, and its panel says why. A search that has not begun when the ark leaves or jumps is dropped, or it would be for another world. The departure tells it already: it is no event.
- A search that ends is one event, `software_found`, with the planet, the software and the player. One cut short is a `capsule_back` with no cube, called back.
- The pages receive the recipes aboard, the worlds searched with what each gave, and only the number of the others. The words left there are texts on screen, so they are in the page: who reads its code can find them, and nothing else gives them away.
- The stock lists what counts for the ark. A raw material that is used up must stay listed far from its planets, so `World.Had` keeps those that came aboard. What is made needs no such memory: its software is never lost.
- Format 13. An older world receives the software for steel, the new materials at 0, and iron ore and coal as those it has had.

## Consequences
- A drill needs the software of both systems, and five printers for its five recipes at once, or fewer that change of recipe.
- Without a capsule nor a printer, the digest of a year does not change.
- A tick with 10 printers on the five recipes and 10 capsules takes 0.090 to 0.092 ms, for a limit of 0.1. It took 0.090 to 0.0997 before, with steel alone. With printers alone, it takes 0.056 ms.
- The cubes stay one draw call, with as many cubes at most and the same material: only the tables of colours and finishes grew.
- With ten materials, the limit of ADR 0032 is met more often: printers may each keep a part of what is scarce, and none goes on. Taking a recipe away gives the cubes back.
- Rejected: a flag for each world searched, which could contradict the software aboard; a search as a kind of trip with its own length and rules, which would repeat those of ADR 0034; sending the hidden recipes with a mark, which anybody could read in the messages of the server.
