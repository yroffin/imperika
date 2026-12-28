# ADR 0025: Players set the course, by orders

Status: accepted (2026-12-28). Completes ADR 0012 and ADR 0013, which gave orders to admins only.

## Context
Players could only look. They now take their first decision: where the ark goes. An admin already acts on the world, by an
order that goes through the rules and is signed in the journal.

## Decision
- A player acts by an `Order` too, obeyed at the next tick by `domain`. There is one way to act on the world, and the journal
  keeps what is needed to live it again.
- Each order belongs to players or to admins, and `domain` says which. Players have a route of their own,
  `POST /api/imperika/orders`, and each route refuses the orders of the other. An admin who plays uses the one of the players.
- An order tells what the page was showing: the stop it is for, and for a departure at once the planet to go to. The answer takes up to
  a second, and several people play: without this, a choice sent as the ark leaves would be for the stop after.
- An order that is out of date is not an error for the page: the next news show what is true.
- A decision of a player has a cause of its own, `player`. An intervention of an admin still stands out from it.
- The world keeps one planet, the next one, empty when none is chosen: format 6.
- The server sends what may be done and why not, ready to show: the page computes no rule (ADR 0001).
- Where to look at the planet from is computed by the page: it depends on the window and on the panels, which the world does not know.
  It tries a few places of the planet on the screen, with the ship in the middle, then aside, once when V is pressed.

## Consequences
- A world is replayed from its seed, its presences and its orders, those of the players included.
- The journal holds the addresses of the players: it stays for admins only, and the news of players have no events.
- One choice for all: two players may undo each other. A vote would be a change of its own.
- With a choice at each stop, the ark hardly stops: a player may leave after 30 minutes aboard. It was 1 day at first, 24 minutes of real
  time: too long to wait when one wants to go on.
- The planet to reach goes down to 77 degrees under the horizon at the arrival. A search over 168 directions and four sizes of window, a panel open or not, found a
  clear view each time, most often with the ship aside.
- Behind the star, nothing can be done: it happens in 16 voyages out of 300, and 1 moment in 200.
- In the 30 minutes aboard when the bow turns, after a departure, a planet found with V may soon go out of sight: the view does not
  follow it.
- Cost, measured as in ADR 0024: 0.007 ms more per image while the name is written, for a limit of 0.05 ms. V itself takes under 10 ms,
  once.
- Rejected: a route for each action, which would write rules in `httpapi`; showing the choice before the server has it; a camera
  that follows the planet, which would take the view from the player.
