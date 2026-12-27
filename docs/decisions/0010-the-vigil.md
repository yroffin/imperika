# ADR 0010: The Vigil protects the world in our absence

Status: accepted (2026-12-26), durations proposed

## Context
The world goes on without the player, and death is final. Losing the crew while asleep would be unfair, yet a
world where nothing happens in our absence would not be alive.

## Decision
- A supernatural force, part of the story, guards the ark when no player watches: the crew cannot be killed, the
  shield cannot be pierced. Everything else goes on.
- It is a state of the world, in `domain`, not an option of the server: every rule that harms asks it.
- It comes 5 minutes after the last player leaves, so that closing the page is no way out of an attack.
- It goes 1 minute after a player comes, so that nobody arrives in the middle of a disaster.
- The page of the game says every 10 seconds that a player is there, while it is visible. A forgotten tab, or a
  phone out of reach, is not a presence. Neither is an admin who observes.
- An admin may lift it, and restore it.

## Consequences
- Losses only happen under the eyes of a player, just after they fled, or because an admin wanted it.
- Being away is safer than playing: the game must give reasons to come back (docs/vision.md).
- A connection lost for more than 5 minutes in the middle of an attack saves the ark. Accepted.
