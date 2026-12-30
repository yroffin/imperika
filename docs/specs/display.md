# Spec: Display

- **View**: the deck in perspective, without roof, on a sky of real stars. Walls are low.
  Each kind of cell has its colour, the hull that of the walls inside. Lines on the floors show the cells, stronger ones every 4 cells, 2 metres. The whole hull is visible when the game opens, in any shape of window, between the band and the bar, its bow at the lower right.
- **Marks**: painted flat on the floors, under the feet of everyone, the lines of the cells in sight on them. All have a thin dark edge, so that they are seen on any floor. An arrow is plain and white; a line is a yellow band 12 cm wide
  in the middle of its cells; a walkway has white stripes 50 cm wide, one cell out of two from the first, each from one long side to the other, a square being long along the ship; a landing pad is yellow, a circle with a cross in its middle and its four corners marked.
- **Things**: a printer is an ivory machine, with four open lanes on the side where it takes and one through it to the side where it gives; a reserve is a dark frame around a faint light. They are lower than the walls. A capsule is an ivory pod on four legs, in a dark cradle with a yellow edge. One that is not whole is a low block on each of its cells there.
- **Cubes**: they are seen where they are, at their true size of 50 cm: in the lanes of a printer, two side by side and two on top of them, in the cradle of a capsule that is back, and on the robot that carries one. Those of the stock are not. On a capsule, they are in up to three layers. Each material has its colour, from the file of the technologies (`production.md`): iron ore is red, coal dark and dull, steel pale and shining, copper ore brown and orange, ice pale blue and smooth, lithium pale purple, plastic yellow, a battery green, a motor orange and shining, a drill pink. One that the page has no finish for is a little dull.
- **Printers at work**: green lights are on along the lane where the printer gives, and its head goes to and fro above. When it is still, they are off and the head is at rest. With reduced motion, the lights alone tell it. When the link is lost, the heads stop where they are.
- **Capsules**: one that goes rises from its pad, passes over the walls and past the edge of the deck, then goes away towards the planet, on the left of the ship, smaller and smaller, in about 10 seconds. It comes back the same way. It never crosses the hull nor the walls. With
  reduced motion, or when the page opens or misses ticks, it is there or not at once. An empty cradle shows its hollow, with its lights on.
- **Works**: the deck is shown as it is, and changes cell by cell under the hands of those who work, for all the pages at once. Nothing marks what is still to come, but in the builder. Neither the camera, nor the people, nor the rest of the
  ship move for it. Who works stands beside their cell and turns towards it, without a gesture. The band tells how many cells are left, and how many people are at it or on their way.
- **Hull**: a smooth hull of metal plates goes around the ship, whatever its plan: a rounded rim on the outer walls, a belt
  with a line of lit portholes, a belly that narrows under the deck, a flat bottom that closes it. The bow is drawn out to a
  prow, the stern is almost flat. The metal catches the light. From above, it never hides the inside. From below, it hides
  all of it: the rooms, the crew, and the mark of the one chosen. One cannot walk on it.
- **Under way**: streaks of dust go by around and under the ship, from its bow, at the end of the larger x, to its stern,
  half as fast when it is slow, twice as fast when it is fast, 8 times when it is ultra. The faster, the longer the streaks: 0.8 tile
  when slow, 1.4 at cruise, 2.5 when fast, 9 when ultra. And the more of them: 70 % when slow, 85 % at cruise, all from fast on. Pace,
  length and number change together, in about 2 seconds.
  - A streak is a flat ribbon that faces the eye, bright at its head, on the side of the stern, and fading to nothing at its tail. A few
    are thick, and the near ones are larger than the far ones. None is thinner than 1.5 pixels: it is fainter instead.
  - They never cross the ship nor the Vigil. They also go by above the ship, but one only sees those from under the floor: none passes
    between the eye and the deck. A streak fades when it is close to the eye.
  - They only go by during a voyage, and during a jump at the pace of ultra. At the arrival they slow down, shorten and fade out in 2
    seconds: beside a planet, there is none. They come back the same way. When the page opens, they are there at once, or not at all.
  - When the link is lost, they stop at once and fade out, and come back with it. With reduced motion, there is none.
- **Sky**: the real stars that a naked eye would see from the system of the ark, without its own star. The Sun is too faint to be among them from
  HD 110067, and a faint star from HD 136352. The brighter a star, the larger and brighter it is drawn, from blue to orange, white when its
  tint is unknown. The sky turns with the camera, and when the bow of the ark turns. The deck shows without waiting for it: until it is
  there, the background is plain. If it cannot be loaded, the page tries again as it does for the link, without a message.
  Each system has its own file of stars, made beforehand from a catalogue for its place in the sky (`simulation.md`), and the page only loads the one it needs.
- **Jump**: when it begins, the stars, the star and the planets fade in 1.5 seconds, and only the dust goes by. Those of the system reached appear as gently at the arrival. Nothing of a system is ever
  shown with the other. The new stars are loaded during the preparation; late, they come when they are there. It is the same with reduced motion, without the dust. When the page opens, comes back or misses ticks, there
  is no fading.
- **Star and planets**: seen from where the ark is, in front of the stars, at their true sizes, but never smaller than a bright
  star. Beside a planet, it is a disc of about 10 degrees. As the ark comes, it is under the horizon of the deck, on the left of the ship: in the view of the opening on a
  wide screen, it is whole, at the upper right, clear of the ship and of all that is over the view. In orbit, it is on the left of the ship, at the horizon, out of that view: one sees it by tilting the view close to the floor, or with V. From afar it is a bright point. It
  grows as the ark comes, and shrinks as it leaves.
- The star and the far planets are at the horizon: one sees them by tilting the view close to the floor, and the planet to reach
  by looking towards the bow.
- The planets of all the systems look different, and always the same: the colour of each star, and for each planet the colours of its clouds and of its bands, how many bands, how much they wave and where they begin, are in the file of the systems (`simulation.md`). How the real ones look is not known. Each has a lit side, towards
  its star, and a dark one, which can still be told from the sky. The light on the deck does not change.
- As the ark comes to a planet, that one goes up to the horizon in a minute. Then the sky turns slowly around the ship, as the ark goes
  around the planet (`simulation.md`): the planet stays where it is, and shows its day, then its night. The star hides behind it at each turn.
- The star, the planets and the sky slide from one tick to the next. With reduced motion, they go there at once, and the bow turns at
  once at the departure; beside a planet, nothing turns: all of it is put in place together once per minute, and at once at the arrival, at the departure and when the page opens. Without reduced motion, when the page opens, comes back or misses ticks, they are put where they are.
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
  make, and their feet do not slide. Standing, they breathe and shift their weight slowly, each at their own moment. Robots roll,
  their cube on top of them, and turn towards the reserve or the printer where they take one or put it down.
  With reduced motion, all go from cell to cell at once, and stand still. When the page opens, comes back or misses ticks,
  they are put where they are.
- **Crew on its way**: the deck shows without waiting for the bodies of the humans, a file of its own. Until they are there,
  clicks and the panel already work. If they cannot be loaded, a message says so, and the page tries again as it does for the link.
  Humans who are small on the screen are drawn with fewer details, never in the portrait.
- **Who is who**: a click on someone, or right beside, marks them on the deck and opens a panel: their portrait
  in 3D, their name with the colour of their suit, or their number, what they do
  (stay, walk, eat, sleep, work or carry, with the cube they have), where, where to when they walk or carry, a room, a site, a reserve, a printer or a capsule, then the hunger, fatigue and morale of a human, out of 100, each with its number and a bar, and whether they are a human or a robot, and since when they do it. It follows each tick. Its button, a click elsewhere on the deck or Escape closes it.
  It is at the bottom left, beside the bar in a window 1800 pixels wide or more, above it otherwise.
  From under the floor, a click chooses nobody and closes nothing; Escape still does.
  Dragging the deck changes nothing.
- **What is what**: a click on a reserve opens the stock, and one on a printer, or on a capsule or its cradle, its own panel. Someone right under the pointer comes first, then the thing, then someone beside. A thing hidden by a wall is not chosen. One that is not whole, or a printer or a capsule that cannot be used, opens nothing.
- **Printer**: its panel shows what it does, with the time left in real time, or why it waits: it has no recipe, what it lacks, its output is full, or it is emptied before it is taken away; for one that studies, no goal is chosen, a software is to be found, or others make the last trials. One that studies also shows what it tries, with the trials made out of those needed. Then the recipes that the ark knows, "Aucune" and "Étude" too, with what each takes, gives and how long it lasts now, and the one it follows: one
  chooses there, for all. A line tells how many are still to be found, and not which. When a software is found, its recipe comes at once. Then what is at its inputs and at its output, out of 4. It follows each tick. It shows a choice once the server has it, and says so when an order could not be sent. The recipe of a printer to be taken away can no longer be changed. Its panel closes when it is, on a click elsewhere on the deck, or with Escape.
- **Capsule**: its panel shows what it does, going, loading, searching or coming back, with the time left before it is back in real time, or why it waits: it is stopped, the robots empty it, the ark is on its way, a jump is prepared or under way, it would not be back before the ark leaves,
  or it is emptied before it is taken away. Then the planet and the material it brings, how many cubes it has out of those it may bring, and "Arrêter" or "Laisser repartir". It tells a search from a trip for cubes, on the way too, and one that is still to begin.
  Beside a forgotten world, "Fouiller ce monde" is there too, and the panel says when another capsule searches it, or when it is already searched. It follows each tick, shows a choice once the server has it, and says so when an order could not be sent. It closes as the one of a printer.
- **Stock**: "Stock", in the bar, S, or the materials of the band open it, at the right, with a reserve aboard or not. For each material that counts for the ark (`production.md`), with its colour and its name, it shows how many cubes are aboard in all, a bar, the longest for the material that has the most, cut in where they are, and the same in words: "18 en réserve, 2 aux imprimantes, 1 dans une capsule, 1 en route". Those of a capsule are there once it is back. What has none is not written, and with none at all it is "Rien à bord". A cube being made counts as those it is made from. It follows each tick, works with
  the keyboard, and scrolls when the window is too small. Its button, S again or Escape closes it; a click on the deck does not.
- **Tree of the technologies**: "Technologies", in the bar, or G, opens it, whole, in place of the ship, between the band and the bar. "Technologies", G again, Escape or the button of its panel goes back to the ship as it was, with its camera and its panel, but for the builder and the menu. The other entries of the bar, their keys, and the buttons of the band go back to it too, and open what they open there. V and T do nothing. The band, the bar and the messages stay in sight, and life aboard goes on.
  - A panel at the top left tells the goal and what it changes, what is studied with its trials and a bar, when a software is missing on the way to the goal, and when no printer studies. It has the line of the keys, and "Changer d’objectif", or "Choisir un objectif", which opens the list at the goal. In a window 1200 pixels wide or less, it goes while one is chosen. "À plat" and "Liste" are at the bottom right.
  - It rises by levels, as the server gives them: at its foot what needs nothing, and each technology one level above the highest of its needs. Those of a level stand on a ring around the axis. A link is a curve of light from a need to what builds on it, always upwards. The rings and the order come from the graph alone, always the same for the same file.
  - The shape tells the state, as well as the light: a full solid is known, an outline is within reach, a faint point is not yet. A ring around the one that is studied fills with its trials, and a light runs along it while a printer studies. The ring stays, still, when the study waits, and so does the one of a technology begun and left. A software still to be found is a flickering point, "Logiciel inconnu", and nothing else is told of it.
  - Each has its name beside it, and its recipe in one line, with the colours and the names of the materials and the real time that it takes now: "Plastique + Batterie au lithium + Moteur électrique → Perceuse sans fil · 1 min". One that gives no recipe has what its study takes: "Acier + Charbon × 16". A material that players cannot know of yet is "Matière inconnue".
  - The recipe shows for the one chosen and for those near the eye, and fades with the distance. Where it would be over a name, or over the recipe of a closer one, it is not written. The names behind the axis are faint.
  - The way to the goal is lit from its foot, and small lights rise along its links. When a technology becomes known, its light goes up to those that it brings within reach, and they change when it is there.
  - Dragging turns the tree and tilts it, A and E turn it by a quarter, the wheel goes nearer to the height of the pointer, and R gives the view of the opening back. When nobody touches it for 4 seconds and none is chosen, it turns slowly.
  - A click on a technology or on its name chooses it: it comes to the front, and what there is to read of it opens at the right, as in the list, with the choice of the goal. The tree moves aside to stay clear of the panels. The up arrow goes along a link to what builds on it, the down arrow to one of its needs, the closest one, and the left and right arrows to its neighbour in the level. From none, they choose the goal, or one of the foot. A click elsewhere chooses none.
  - "À plat", or F, unfolds it on a plane, level by level, facing the eye. No name is over another, and the links cross as little as is found by moving those of a level. The same button folds it again. Both are animated. There, dragging slides the plane, the wheel goes nearer to the pointer, and A and E do nothing. It opens with names of 12 pixels at least: when it does not fit then, it opens around the goal.
  - With reduced motion, the tree opens flat, nothing in it turns nor flickers by itself, the way is lit without moving lights, and all goes at once where it is asked to.
  - It opens and closes with the keyboard, and once closed the keyboard goes back to its button.
- **List of the technologies**: "Liste", in the tree, opens them in a panel over the bar, up to 1360 pixels wide. In a window less than 640 pixels wide or 560 high, or when the tree cannot be drawn, "Technologies" and G open the list instead of the tree. If the window gets that small, the list takes the place of the tree. They are in columns: none is left of one of its needs. The panel scrolls when the window is too small, the columns by themselves.
  - Each is known, being studied, within reach (to study, and it may be now), or not yet. A word, a mark and the edge tell it, not the colour alone. One begun shows its trials out of those needed, also when it waits. The goal is marked.
  - One still to be found is "Logiciel inconnu", with "À trouver sur un monde oublié", and nothing of what it gives.
  - Above, the goal, what is studied and its trials. A line says when a software is missing on the way to the goal, and another when no printer studies.
  - Choosing one shows its description, the numbers it changes, before and after, its recipe with its role, its needs, what a trial takes and how many are left. "Before" is what the ark has now, and "after" what it will have once this one is known, with all it builds on. For one already known, they are without it and with it. A material that players cannot know of yet is "matière inconnue".
  - "En faire l’objectif" or "Abandonner l’objectif" is there for one that may be chosen, for all. It shows a choice once the server has it, and says so when an order could not be sent.
  - When the panel opens, the goal is the one shown, if there is one. It follows each tick, and works with the keyboard. Its button or Escape closes it; a click on the deck does not. G opens the tree in its place, or closes it where there is no tree.
- One panel is open at a time: the course, the builder, the one of someone, of a printer, of a capsule, the stock, the list of the technologies, or the menu. Another one takes its place. With the tree, there are only its own.
- **Portrait**: the one chosen, alone and whole, with the cube a robot has, as they look on the deck, three quarters from the front. Dragging it, or
  the left and right arrows, turns it without limit; dragging up and down tilts it, up to 60 degrees above. It walks on the
  spot when they walk, and stands with reduced motion. It comes back to the opening for someone else. Nothing done in the
  panel moves the deck. On a small screen, the portrait gets smaller first.
- **Moving around**: dragging with the right button turns around the point looked at, and tilts from straight above to straight
  below, without a jump. The wheel comes as close as 3 tiles, and as far as 150. The point looked at stays at the height of
  the floor, and goes up to 40 tiles beyond the edges of the deck: the ship may leave the screen.
- **Dragging**: seen from 10 degrees above the floor or more, the floor taken stays under the pointer, as far as the point
  looked at may go. From lower, from below, or in the sky, the view slides with the hand, at the pace of the point looked at. The
  height of that point does not change: seen from the side, dragging up or down brings the ship closer or farther.
- **Clear of the ship**: the eye never enters the hull, nor goes down between the walls. Too close, it moves back along its line, and
  finds the distance chosen again as soon as there is room. This starts under 24 degrees above the floor, when one is very close.
  While the point looked at is over the ship, it moves back smoothly. From a point beside the ship, the eye goes past
  the ship at once. Zooming out starts from what one sees.
- A and E turn by a quarter, from any angle. The turn is animated, unless the system asks for reduced motion. R gives
  the view of the opening back.
- **Buttons of the view**: at the bottom right, four buttons do what A, E, R and V do, for a finger too. They are there with the ship, and not with the tree.
- **Looking at the planet**: V, its button, or a button of the course, turns the view towards the planet to reach during a voyage, or towards the
  one the ark is beside. It is whole on the screen, with a part of the ship, which goes aside when needed: neither the ship nor what is over the view, the band, the bar, the buttons and the panel open,
  hides it, whatever the moment and the shape of the window. Only the star may pass in front, about once in 20 voyages, for a short while. The course and the builder close first, and so does any panel on a
  small screen. Another panel stays, unless there is no place for the planet beside it: it closes then. The turn is animated, or at once with reduced motion; moving the camera stops it.
- **Looking at the Sun**: a button of the course turns the view to it in the same way, and writes "Le Soleil" under it. From HD 110067, the button says that it is too faint to be seen.
- During a jump, there is nothing to look at: V does nothing.
- Then the name of the planet, from the file of the systems, is written under it, and follows it on the screen. It goes as soon as the player moves the camera, or
  when the planet is no longer in sight. The view does not follow the planet: V finds it again. The one the ark is around stays
  in sight with its name. The Sun leaves the view little by little, as the ark goes around its planet, and its button finds it again.
- **Vigil**: a pale glow of facets surrounds the deck while it guards, and fades as it goes.
- **Band**: along the whole top of the window, what one reads. At the left, the hour, the day, the Vigil with the time left before it comes or goes, and the works while there are some. In the middle, a button with the colours of the planet: the one the ark is beside and the time
  before the departure, or the one it goes to and the time left, in real time as for the Vigil; the planet chosen for the next departure; and the jump, prepared or under way, with the time left. During the jump it has the colour of the star to reach. It opens the course.
  At the right, the cubes aboard of each material that counts, by its colour, the number of humans and of robots, and "Menu". The name of a material shows under the pointer and with the focus, and a screen reader tells it. Pressing one opens the stock. When there is no room for all, those with no cube go first, from the last, then the last of the list, and "+3" says how many are not shown. The steel never goes.
- **Bar**: at the bottom, in the middle, what one does: "Construire" (B), "Cap" (C), "Stock" (S) and "Technologies" (G), each with an icon, its name and its key. The one that is open is in gold, and a screen reader tells it. Pressing it again, its key again or Escape goes back to the game. It stays in sight with a panel open and over the tree: from any entry one goes to any other in one move. A panel closed with the keyboard gives the focus back to its entry.
  Where the main pointer is a finger, "Construire" is not there, and no key is written.
- **Menu**: its button in the band opens a panel with the name of the game, its version, all the keys, what the mouse does, and for an admin the link to their page. Where the main pointer is a finger, it tells what a finger does, and neither the keys, the buttons of the mouse nor the wheel.
- **Small windows**: less than 640 pixels wide or 560 high, the bar shows icons and names only, the materials leave the band, the buttons of the view are hidden while a panel is open, and a panel takes all the width between the band and the bar, and scrolls. The planets of the course are then one under the other. Nothing overlaps in a window of 390 by 780 pixels, nor larger.
- The keyboard reaches everything, in the order of the screen: the band, the panel, the bar, then the buttons of the view.
- **Course**: "Cap", in the bar, C, or the button of the voyage opens it, in a tray over the bar, 1360 pixels wide at most. At its top, the system, its distance to the Sun and the time before the departure.
  The planets are in a line, from the closest to the star, their sizes in proportion: 19 pixels for the radius of the Earth, less when the largest would pass 60. Each has its colour, name, size compared to the Earth, rank, and what can be gathered there, with the colours of the materials. A word says where the ark is or goes, the one chosen, and a forgotten world, searched or not.
  Pressing a planet chooses it. The page shows a choice once the server has it, and says so when an order could not be sent.
- Beside them are the four speeds: the present one, how long a whole voyage takes with each, in real time, and why a speed cannot be chosen for now, with the time to wait. Under them, "Partir vers", with the name of the planet, leaves now, and "Annuler le choix" takes the choice back. The course says why the ark cannot leave: a voyage is under way, no planet is chosen, or how long
  to wait. When capsules are away, it says before one leaves or jumps how long they need to come back, and once one has asked to leave, that the ark waits for them.
- Under a forgotten world that was searched, "Lire le message" opens the words found there in a panel above the tray, and closes it.
- "Préparer un saut" puts the part of the jump in place of the planets: the system to go to, which one chooses among the others when there are several, its number of planets, its distance to the Sun and the one of the present system. "Sauter" asks to confirm, and says why when it is not possible, with the time to
  wait. "Annuler le saut" is there during the preparation. "Revenir aux planètes" puts the planets back. The course opens on that part while a jump is prepared. During the jump, no planet is listed.
- In a window 1200 pixels wide or less, the speeds and the buttons are under the planets. When the tray is too high for the window, it scrolls.
- The course works with the keyboard and on a small screen. Escape closes it.
- **Message**: when a software is found, all those in the game see, at the top, the world, what can now be made, and the words left by those who lived there. When a technology is studied, they see its name and what it changes. It takes no keyboard from what they do. Its button or Escape closes it, before anything else. Who was not there reads the first in the course, and the second in the technologies.
- **Builder**: "Construire", in the bar, or B, opens the tools in a tray over the bar, 1360 pixels wide at most, with four tabs: "Zones", "Murs et portes", "Équipements" and "Peinture". The left and right arrows, Home and End go from one to another. Each tool is a card with a picture, its name, and its square metres in the plan drawn or its size. A tab finds its last tool again, its first one at first.
  Beside the cards, in all the tabs, "Effacer" puts the corridor back in place of zones, walls, doors and things, and tells its square metres; in "Peinture" it is "Gommer", which rubs out the marks. Changing tab puts it down. "Tourner", or T, turns an arrow or a printer by a quarter, and can be pressed only for these.
  At the right, always in sight in a window of 1024 by 600 pixels or more: the draft in one line, its strokes and the cells to change, "Lancer les travaux", "Annuler" and "Abandonner". What is refused, the limit of 100 strokes and an order that did not leave are written over them, at the right of the tabs: the cards and the buttons never move for it. Without anything to say, the help is there; in a low window, until one has drawn.
- The view goes straight above the deck, the bow to the right, the whole deck in the middle of what the band and the tray leave, or in the whole window when they leave hardly anything. A cell is at least 13 pixels wide in a window of 1920 by 1080, and 8.5 in one of 1366 by 768. Less than 800 pixels high, the pictures of the cards and the bar are lower, and the line of the draft is beside the tabs. The way is animated, or at once with reduced motion. Closing leaves the
  camera where it is.
- One draws by dragging: a rectangle from the cell taken to the one under the pointer, cut at the edges of the grid. A wall is a line from the first cell, along the longer of the two sides. A door goes where the pointer is when the button is released: a click on a wall, or in an opening, is enough. The cells light up at once, and so does the one under the pointer before that. The cell aimed at is the
  one seen: the top of a wall when there is one. In the sky and from below, there is none. The right button turns and the wheel zooms as elsewhere. The middle button, or the left one with Space held, moves the
  deck; Space then does nothing else. A click chooses nobody.
- "Équipements" has "Réserve", "Imprimante" and "Capsule", with the number of things out of 32 at the right of the tabs. The thing follows the pointer, whole, and is placed where the button is released: a click is enough. T, or a button, turns a printer by a quarter, and two arrows on the floor show where it takes and gives until it is placed. With "Capsule", the middle of each landing pad that has none is lit, and over a pad the capsule goes to its middle by itself.
- "Peinture" has the four marks, with the number of marks out of 500 at the right of the tabs. An arrow or a landing pad follows the pointer, whole, and is painted where the button is released: a click is enough. T, or a button,
  turns the arrow by a quarter. A line, a walkway and "Gommer" are drawn by dragging, and a line or a walkway shows as it will be; one too short draws nothing. The cells are not lit under a mark about to be painted.
- While it is open, the deck shown is the plan drawn, with its things, whole, and its marks. Only the printers that it keeps show their cubes and their work. Nothing tells the marks already ordered from those only drawn. A small square marks each cell that is not so yet: yellow when it is ordered, pink when it is only drawn, on top of the walls and things to come. A printer only turned has them on all its cells. The yellow ones go as the works go on. The cells for which a plan
  is refused are red, and the panel says why. A door, a mark or a thing that does not fit goes out of the draft by itself: the cells at fault stay red, and the reason written, until the next stroke.
- "Lancer les travaux" orders that plan and its marks, also when only marks change. It waits for the answer of the server, and is not possible when the draft changes nothing, is refused, or when the link is lost. The strokes then go: they are the target of
  all. If the order does not leave, they stay, and a message says to try again. The last stroke can be taken back, or all of them. After 100, one can only order or take back.
- The draft, the tool of each tab and the way of the arrow and of the printer stay while the page is open, also when the builder is closed. When another player orders, the same strokes are drawn again on their target.
- Escape, B, C, S, G, V, the menu and the course close the builder, for good with G, and a stroke under way is lost. Where the main pointer is a finger, there is no builder.
- **Link**: the page opens on the panels, and the deck shows once the server has answered. When the link is
  lost, the last world stays on screen, still, and a message says so under the band, in the middle. The bar and what may no longer be true go until it is back. The page tries again by itself, after 1
  second, then less and less often, every 15 seconds at most.
- A hidden page leaves the server, and comes back when it is shown again.
- Without WebGL, a message says what to do instead of an empty screen.
- On a touch screen, one can move the deck, and turn it with the buttons of the view, but not zoom.
