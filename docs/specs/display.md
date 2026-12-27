# Spec: Display

- **View**: the deck in isometric view, without perspective nor roof, on a sky of fixed stars. Walls are low.
  Each kind of tile has its colour. Lines on the floors show the small cubes, stronger ones the big cubes. The deck is entirely visible when the game opens, in any shape of window.
- **Crew**: everyone aboard stands on their cell, humans tall and round, robots low and square, each kind in its
  colour. Who walks slides through each cell walked during the tick, in one second. With reduced motion, they go from
  cell to cell at once. When the page opens, comes back or misses ticks, they are put where they are.
- **Who is who**: a click on someone, or right beside, marks them on the deck and opens a panel: name or number, what
  they do, where, since when. It follows each tick. A click elsewhere or Escape closes it. Dragging changes nothing.
- **Moving around**: dragging moves the deck with the pointer; the wheel zooms, from 6 to 60 tiles high;
  A and E turn by a quarter. The turn is animated, unless the system asks for reduced motion.
- **Vigil**: a pale glow of facets surrounds the deck while it guards, and fades as it goes.
- **Panels**: name and version on the left; day, hour and Vigil on the right, with the time left before it comes
  or goes; the keys at the bottom.
- **Link**: the page opens on the panels, and the deck shows once the server has answered. When the link is
  lost, the last world stays on screen, still, and a message says so. The page tries again by itself, after 1
  second, then less and less often, every 15 seconds at most.
- A hidden page leaves the server, and comes back when it is shown again.
- An admin has a link to the admin page.
- Without WebGL, a message says what to do instead of an empty screen.
- On a touch screen, one can move the deck, but neither zoom nor turn.
