# ADR 0032: Cubes, and who carries them

Status: accepted (2026-12-29). Completes ADR 0014 (one more kind of choice), ADR 0029 (why a target is always reached) and ADR 0031 (what the things do).

## Context
Reserves and printers were there and did nothing. Printers now make cubes out of others, and robots carry them. No cube may ever be lost, whatever is ordered meanwhile, and the works must still always end.

## Decision
- There is one stock, a number for each material. Reserves hold nothing: each is a way into it. Building, moving or losing one then moves no cube, and nobody has to choose where a cube goes but by the way.
- What a printer holds is beside the deck, in `World.Printers`, from when it can first be used until its first cell is taken away. A plan stays a plan: the target has no cubes.
- Nothing lists what is to be carried. A free robot finds it from what the printers hold and lack, and what others have set out for counts as done. There is nothing to keep in step, and nothing to clean when an order changes all of it.
- A robot has one cube, and it is always in one place: the stock, a printer or a robot. A trip that no longer makes sense is dropped before the cube is taken, and ends at a reserve after.
- A printer is emptied before it is taken away, and emptying comes before any other trip, or the works would wait behind printers that are always nearer. The last reserve that can be used waits for that, and for the robots when no other is to come.
- An order is refused, `cubes_waiting`, when no reserve can be used now and it takes away a printer that is not empty, or has no reserve while a robot carries. It is the only refusal that depends on the state aboard, and it ends by itself with the works under way.
- The cells before a printer and the last one beside a reserve are never closed, and nobody stays before a printer. A robot that waits for a reserve leaves the cells to be changed, and those from where they are.
- No cell is closed when it is the last one from where to take away its neighbour: an old wall in the middle of a thing goes before the cells around it.
- Setting out to carry is as frequent as going to work: it is in the share of the choices.
- The searches of a tick share one copy of the floor, in which a work changes its cell. The nearest of several cells is found by spreading over whole rows, a bit for each cell, and not cell by cell.

## Consequences
- A target is always reached:
  1. an accepted order leaves a reserve that can be used, or no printer to empty. The reserve stays until they are empty. A printer to be taken away receives nothing more and makes one cube at most, so this ends;
  2. then all that must go can go, since something always stays open beside it, and all the floor of the target is there;
  3. what is left closes cells, one of which never cuts the floor (ADR 0029), nor is needed before a thing of the target.
- Tests hold it on plans drawn by chance with printers at work, some of them without a reserve for a while, and over a year with an order each day. The cubes are counted at each tick.
- Without a printer, a crew lives exactly as before: the digest of a year does not change, and a tick takes 0.021 ms.
- With 10 printers always at work, a tick takes 0.08 ms, for a limit of 0.1. It was 0.21 when each search went over the floor by itself. During works, 0.11, and 0.13 with many walls, for a limit of 0.3.
- With few cubes and many printers, some may keep the iron ore and others the coal, and none goes on. Taking a recipe away gives the cubes back.
- Rejected: a stock in each reserve, which asks where to put each cube, and what to do when one is full or goes; a list of trips, which must be mended at each order; giving the cubes of a printer back at once when it is taken away, which nobody would see happen.
