# Change 0002: Seen in the ship

Goal: the player sees the crew live on the deck, and can tell who is who.
Specs: display.md, crew.md, admin.md (the page of the game now receives the crew).

Acceptance criteria:
1. The 36 people aboard are on the deck, each standing on the cell the server gives.
2. Humans and robots are told apart at a glance, by shape and by colour. Their colours are in theme.css.
3. Someone who walks slides through each cell walked during the tick, in one second: never a jump, never through
   a wall, also around a corner. The server sends these cells, the page computes no path.
4. With reduced motion, they go from cell to cell without sliding.
5. When the page opens, comes back or misses ticks, they are put where they are, without crossing the ship.
6. A click on someone opens a panel: name or number, what they do, where, since when. It follows the news.
7. The one chosen is marked on the deck. A click elsewhere or Escape closes the panel. Dragging never chooses.
8. When the link is lost, everyone stays still.
9. Two draw calls at most for the bodies, one more for the mark, and nothing allocated per image.

Out of scope: animated bodies, furniture, orders given to someone, the camera following someone, the 3D view for an
admin, choosing with the keyboard.
