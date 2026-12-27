# Spec: Vigil

The Vigil ("la Veille") watches over the ark when no player does. While it guards, nothing can harm the ship nor
its crew. Nothing harmful exists yet.

- A player watches while the page of the game is open and visible: it says so every 10 seconds. After 30
  seconds of silence, they have left. Several players count as one presence, until the last one leaves.
- An admin who observes is never present.
- A new world is guarded.
- When a player comes, the Vigil still guards for 1 minute, then goes. If they leave before, it stays, and the
  minute starts again next time.
- When the last one leaves, the Vigil comes after 5 minutes. Until then, the ark is as exposed as if it were
  watched. If someone comes back before, the 5 minutes start again next time.
- An admin may lift it: it goes at once, and stays away until an admin restores it. Restored, it guards at once if
  no player watches.
