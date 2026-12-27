# Spec: Display

- **View**: the deck in perspective, without roof, on a sky of real stars. Walls are low.
  Each kind of tile has its colour. Lines on the floors show the cells, stronger ones every 4 cells, 2 metres. The deck is entirely visible when the game opens, in any shape of window.
- **Hull**: a smooth hull of metal plates goes around the ship, whatever its plan: a rounded rim on the outer walls, a belt
  with a line of lit portholes, a belly that narrows under the deck. The bow is drawn out to a prow, the stern is almost
  flat. The metal catches the light. It never hides the inside, and one cannot walk on it.
- **Under way**: streaks of dust go by around and under the ship, from its bow, at the end of the larger x, to its stern,
  always at the same speed. They never cross the ship nor the Vigil, and the far stars stay still. It is only shown: the
  world knows no speed nor course. Nothing goes by with reduced motion, nor while the link is lost.
- **Sky**: the real stars that a naked eye would see from a fixed place, 100 light-years from the Sun towards Orion. The Sun is
  too faint to be among them. The brighter a star, the larger and brighter it is drawn, from blue to orange, white when its
  tint is unknown. The sky turns with the camera and never moves otherwise. The deck shows without waiting for it: until it is
  there, the background is plain. If it cannot be loaded, the page tries again as it does for the link, without a message.
- **Crew**: everyone aboard stands on their cell. Humans are adults of about 1.70 m, with a face, hands, and a suit, a skin, a
  hair and a haircut of their own, always the same: the 12 aboard all look different. All wear the same ivory work suit:
  charcoal forearms, knees and sides, a dark harness and belt, dark boots, a small lit box on the chest, a hard backpack.
  The colour of each is on their collar, their shoulders and a band of the backpack, and nowhere else.
- Robots are low and round, all alike: an ivory shell in one piece, a dark
  visor with one glowing eye at the front, two large wheels under cyan fenders, an orange belt and fin. Their shell and
  metal catch the light, their eye shines in the shade.
- **How they move**: who walks slides from cell to cell, four per second, and waits when they waited
  aboard: two bodies never cross. They face the way they go, and keep facing it once there. Before a first step, all face
  the same way. Humans walk from heel to toe, knees and elbows bending, two steps every 1.40 m: their steps follow the way they
  make, and their feet do not slide. Standing, they breathe and shift their weight slowly, each at their own moment. Robots roll.
  With reduced motion, all go from cell to cell at once, and stand still. When the page opens, comes back or misses ticks,
  they are put where they are.
- **Crew on its way**: the deck shows without waiting for the bodies of the humans, a file of its own. Until they are there,
  clicks and the panel already work. If they cannot be loaded, a message says so, and the page tries again as it does for the link.
  Humans who are small on the screen are drawn with fewer details, never in the portrait.
- **Who is who**: a click on someone, or right beside, marks them on the deck and opens a panel: their portrait
  in 3D, their name with the colour of their suit, or their number, whether they are a human or a robot, what they do
  (stay, walk, eat or sleep), where, where to when they walk, since when, and the hunger, fatigue and morale of a human, out of 100. It follows each tick. A click elsewhere on the deck or Escape closes it.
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
