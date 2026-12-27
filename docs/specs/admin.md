# Spec: Admin

The page `/admin`, for the emails of `ADMIN_EMAILS` only. Someone else gets the game there, and the routes refuse them.

- **Now**: clock aboard, tick, whether a player watches, the Vigil. It follows each tick, also when the tab is hidden.
- **Aboard**: everyone, with their name or number, what they do, where they are, and since when they do it. It follows
  each tick. The page of the game does not receive it.
- **Journal**: when, what, why, the last event first. New ones come by themselves. A button reads older ones, 200
  at a time. After a cut, the events missed come back. The choices of a room are hidden, unless a box is ticked.
- The last 100 000 choices of a room are kept, about three days, and the last 100 000 of all the other events.
- An event has a cause: it was due, a player is there, no player watches, or an intervention, with its author. Those
  of an intervention stand out.
- Events today: the world wakes, a day begins, a player comes or leaves, the Vigil goes, comes, is lifted or restored,
  someone chooses a room.
- **Intervene**: lift or restore the Vigil. An order is obeyed at the next tick. One that changes nothing leaves
  no event.
- **Sandbox**: lives a copy of the world for 1 to 365 days, with nobody watching, and tells the time it took, the
  clock reached, and how many events of each kind happened. The real world does not change. One at a time.
- The admin UI of PocketBase (`/_/`) also shows the journal and the accounts, to its superusers.
