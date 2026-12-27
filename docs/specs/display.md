# Spec: Display

- **View**: the deck in perspective, without roof, on a sky of stars that turns with the camera. Walls are low.
  Each kind of tile has its colour. Lines on the floors show the cells, stronger ones every 4 cells, 2 metres. The deck is entirely visible when the game opens, in any shape of window.
- **Hull**: a smooth hull of metal plates goes around the ship, whatever its plan: a rounded rim on the outer walls, a belt
  with a line of lit portholes, a belly that narrows under the deck. The bow is drawn out to a prow, the stern is almost
  flat. The metal catches the light. It never hides the inside, and one cannot walk on it.
- **Under way**: streaks of dust go by around and under the ship, from its bow, at the end of the larger x, to its stern,
  always at the same speed. They never cross the ship nor the Vigil, and the far stars stay still. It is only shown: the
  world knows no speed nor course. Nothing goes by with reduced motion, nor while the link is lost.
- **Crew**: everyone aboard stands on their cell, humans tall, with a head, arms and legs, each with
  a suit, a skin, a hair and a haircut of their own, always the same: no two humans aboard look alike. All wear light
  shoulders, boots, gloves, a belt and a backpack. Robots are low and round, all alike: an ivory shell in one piece, a dark
  visor with one glowing eye at the front, two large wheels under cyan fenders, an orange belt and fin. Their shell and
  metal catch the light, their eye shines in the shade. Who walks slides from cell to cell, four per second, and waits when they waited
  aboard: two bodies never cross. With reduced motion, they go from
  cell to cell at once.
  They face the way they go, and keep facing it once there. Before a first step, all face the same way. Humans walk with
  their legs and arms, two steps every 1.40 m, and sway a little: their steps follow the way they make, and stop when
  they wait. Robots roll. Nobody moves their limbs nor sways with reduced motion. When the page opens, comes back or misses ticks, they are put where they are.
- **Who is who**: a click on someone, or right beside, marks them on the deck and opens a panel: their portrait
  in 3D, their name with the colour of their suit, or their number, whether they are a human or a robot, what they do,
  where, where to when they walk, and since when. It follows each tick. A click elsewhere on the deck or Escape closes it.
  Dragging the deck changes nothing.
- **Portrait**: the one chosen, alone and whole, as they look on the deck, three quarters from the front. Dragging it, or
  the left and right arrows, turns it without limit; dragging up and down tilts it, up to 60 degrees above. It walks on the
  spot when they walk, and stands with reduced motion. It comes back to the opening for someone else. Nothing done in the
  panel moves the deck. On a small screen, the portrait gets smaller first.
- **Moving around**: dragging moves the deck, and the floor taken stays under the pointer. Dragging with the right
  button turns around the point looked at, and tilts from 10 degrees above the floor to straight above. The wheel comes
  as close as 3 tiles, and as far as 150. The point looked at never leaves the deck.
- A and E turn by a quarter, from any angle. The turn is animated, unless the system asks for reduced motion. R gives
  the view of the opening back.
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
