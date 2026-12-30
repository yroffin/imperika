# Change 0032: The menus of a game

Goal: the screen is organised like the one of a commercial game. What one does is in a bar at the bottom, what one reads is at the top, what waits for a choice is at the left. Building, setting the course, reading the stock and studying stay one click away, and there is room for the functions to come.
Specs: display.md, production.md and simulation.md (what is to be decided). New ADR 0041: one bar and one table of its entries; what is to be decided is told by the server; it completes ADR 0025 and ADR 0029 (where the course and the builder are) and ADR 0037 (what stays over the tree).
Written for v0.30 (f1e8739). VERSION goes to 0.31. It comes before change 0030, whose "Air" button takes its place in this order.
The look is in the folder `0032-mockup/`, put beside this file in `docs/changes/` and taken away with it before the commit. Read `LOOK.md` first (colours, sizes, icons), then look at the images of the eleven screens; each has its page in HTML. The screens must look like them: the places, the sizes, the colours and the icons are part of what is asked. Where they differ from this text, this text is right.

This change moves and draws again. No order, no rule of the game, no saved world changes. All that can be done or read today still can be.

Acceptance criteria:

The bar:
1. At the bottom, in the middle, a bar has four entries: "Construire" (B), "Cap" (C, a new key), "Stock" (S) and "Technologies" (G). Each has an icon, its name and its key. The one that is open is in gold and says so to a screen reader (`aria-expanded`). Pressing it again, its key again or Escape goes back to the game. "Construire" is the new name of "Aménager".
2. The bar stays in sight while a panel is open, and over the tree of the technologies. From any entry, one goes to any other in one click. One panel is open at a time, as today, and closing it with the keyboard gives the focus back to its entry.
3. "Construire" is not there where the main pointer is a finger. The keys are not written there either.

The band at the top:
4. A band goes along the whole top of the window. At the left: the hour, the day, the Vigil, and the works while there are some. In the middle, a larger button with the colours of the planet: "En orbite : HD 110067 c" and under it "Départ dans 1 h 59", or the voyage and the time left, or the jump. It opens "Cap", as the bar does. The planet chosen for the next departure is there too.
5. At the right: for each material of the stock, its colour and the cubes in all aboard; the number of humans and of robots; the button "Menu". The name of a material shows under the pointer and with the focus, and is read by a screen reader. Pressing the materials opens "Stock". When there is no room for all of them, those with 0 cube go first, then the last of the list, and "+3" says how many are not shown.
6. "Menu" opens a small panel with the name of the game, its version, all the keys, and for an admin the link to their page. The panel at the top left and the line of keys at the bottom go. The builder and the tree keep their line of help, in their own panel.
7. A link that is lost, a page that connects and a crew that is late say so in words under the band, in the middle, as clearly as today.

What is to be decided:
8. At the left, "À décider" lists what waits for a choice of the players, one line per kind, in this order:
   - beside a planet, no course chosen and no jump asked for: "Choisir le prochain cap", "Sinon, une planète sera tirée au sort." It opens "Cap";
   - a capsule that could search the forgotten world the ark is beside, and nobody has asked for it: "Un monde oublié à fouiller", with the name of the planet. It opens the panel of that capsule;
   - printers without a recipe (`none`): "Une imprimante est sans recette", with its zone, or "3 imprimantes sont sans recette". It opens the panel of the first one;
   - printers that study without a goal (`no_goal`): "Choisir un objectif d’étude". It opens "Technologies";
   - a goal towards which something can be studied now, and no printer set to study: "Aucune imprimante n’étudie", with the goal. It opens "Technologies".
9. Under them, when something is being studied, a line tells it with its trials and a bar: "Étude : outillage", "14 / 16 essais". It opens "Technologies". It is not a choice and is not counted as one.
10. A line goes by itself as soon as the choice is made, by any player. When there is none, the title goes too: nothing says "rien à décider". No line blocks, flashes, makes a sound nor can be put away. The list is there with the ship alone, or with the panel of someone, of a printer, of a capsule or the stock; not with "Construire", "Cap" nor the tree.
11. The server makes the list and sends it when it changes, as it does for the stock: the kind, how many, and the corner, the zone, the planet or the technology it is about. The page writes the words and opens the panel, and decides nothing. It is made for the pages that follow, never in the ticks caught up, and is the same for all the players.

Someone, a printer, a capsule:
12. The panel of someone is at the bottom left: portrait, name, what they do and where, then hunger, fatigue and morale, each with its number and a bar. Where they go, since when, whether they are a human or a robot and the colour of their suit stay there. A robot has no bars. It is above the bar in a window less than 1800 pixels wide. If it and the list "À décider" do not both fit, the list folds into one button, "À décider (2)".
13. The panels of a printer and of a capsule stay at the right, under the band, with all they have today.
14. At the bottom right, four buttons with their key: a quarter of a turn to the left (A), to the right (E), the view of the opening (R), the planet (V). They do what the keys do, so a finger can turn the view. They are there with the ship, and not with the tree.

Construire:
15. A tray over the bar, 1360 pixels wide at most, with four tabs: "Zones" (six), "Murs et portes" (two), "Équipements" (three), "Peinture" (four). Each tool is a card with a picture, its name, and what is told of it today: its square metres in the plan or its size. The tabs work with the arrows, as tabs do. Going back to a tab finds its last tool again; the first time, its first one.
16. Beside the cards, for all the tabs: "Effacer" and "Tourner" (T). "Effacer" puts the corridor back and tells its square metres; in "Peinture" it is "Gommer", which rubs out the marks, as today. "Tourner" can be pressed only for an arrow or a printer.
17. At the right of the tray, always in sight without scrolling in a window of 1024 by 600 pixels or more: the draft in one line ("3 traits, 16 cellules à changer"), "Lancer les travaux" in gold, "Annuler" and "Abandonner". The reasons of a refusal, the limit of 100 strokes and an order that could not leave are written there, over the buttons, and never hide them. When these buttons can be pressed does not change.
18. The number of things out of 32 and of marks out of 500 is at the right of the tabs, in their own tab.
19. The view goes straight above the deck, the whole deck in the middle of what the band and the tray leave, not under them. A cell is at least 13 pixels wide at 1920 by 1080, and 8.5 at 1366 by 768. For that, in a window less than 800 pixels high, the pictures of the cards and the bar are lower.

Cap:
20. A tray over the bar. The planets are in a line, from the closest to the star, their sizes in proportion: colour, name, size and rank, what can be gathered there, "L’arche est ici", "L’arche y va", "Choisie" or "Monde oublié". Choosing one asks for that course, as today. "Partir vers HD 110067 d" leaves now, and "Annuler le choix" takes it back.
21. The four speeds are beside, with the time of a voyage. All that the course says today stays there: why the ark cannot leave or change its speed and how long to wait, the capsules to wait for, an order that could not be sent.
22. On a forgotten world already searched, "Lire le message" opens its words over the tray. "Préparer un saut vers HD 136352" puts the part of the jump in place of the planets, with its choice of system, its distances, its reasons, its confirmation and "Annuler le saut", and a button back to the planets.
23. "Voir la planète" and "Voir le Soleil" stay there. They close "Cap", then turn the view. So does V, with "Cap" or the builder open. With another panel open, V keeps it when it can: if no place is found for the planet beside it, it closes and the view looks again.

Stock and Technologies:
24. "Stock" is at the right, under the band. For each material: colour, name, total in large, a bar cut in its parts, and the parts in words: "18 en réserve, 2 aux imprimantes, 1 dans une capsule, 1 en route". Parts of 0 are not written; with none at all, "Rien à bord".
25. The tree keeps the whole window under the band. A small panel at the top left has the goal, what it changes, what is being studied and its trials. "À plat" (F) and "Liste" are at the bottom right, in place of the buttons of the camera. What there is to read of the technology chosen stays at the right, and the tree stays clear of it. "Technologies", G or Escape goes back to the ship, so "Revenir à l’arche" goes.
26. The list of the technologies does not change. It takes the width of a tray, over the bar.

The view:
27. The view of the opening leaves the bar and the band out: the whole hull is between them, and the planet is whole at the upper right, clear of the ship and of all that is over the view. The turn (24 degrees) and the tilt do not change. R gives it back.
28. All that is over the view counts when it looks for a planet: the band, the button of the voyage, the list, the panels, the bar and the buttons of the camera. V finds the planet whole in all the windows of criterion 30.

For all:
29. The keyboard reaches everything, in the order of the screen: band, list, panel, bar, camera. The focus is seen on each. Colour is never alone to tell a state. With reduced motion, nothing slides nor fades.
30. Nothing overlaps nor goes out of the window at 2560 × 1080, 1920 × 1080, 1366 × 768, 1024 × 640, 844 × 390 and 390 × 780. Under 640 pixels wide or 560 high, as today, the list of the technologies takes the place of the tree, and here: the bar shows icons and names only, the materials leave the band (the stock has them), "À décider" is a button that opens the list, the buttons of the camera are hidden while a panel is open, and a panel takes all the width between the band and the bar, and scrolls. The planets of "Cap" are then one under the other.

In the code:
31. The entries are one table: what each opens, its name, key and icon, whether a finger has it. The bar, the keys and the list of keys of "Menu" read it. The tools of the builder are one table too: tab, tool, picture, what is told. Adding an entry is a line and its panel; adding a tool to a tab is a line and its picture. Nothing for later is put in them: no empty entry, no grey button "bientôt".
32. The icons are paths drawn inline, in the colour of the text, without a new dependency. The pictures of the cards are of the same kind or flat images made from the game, 60 KB in all at most, and their origin is told where the credits are. Texts are in i18n.ts, colours in theme.css, the font does not change.

Tests: `panel.test.ts` follows the table: each entry opens, closes and replaces the others, C too, by key and by button, from the ship and from the tree, with a finger or not. `builder.test.tsx` gets the exact buttons of each tab, and "Lancer les travaux" in each of its states. `course.test.tsx` keeps each of its reasons. For the list: one test in Go for each kind, there and then gone, the order, two players, and nothing sent when nothing changes; on the page, what each line opens. `framing.test.ts` checks `frameAbove` with room taken at the top and at the bottom, and the size of a cell of criterion 19. `planets.test.ts` checks criterion 27 on its four windows and on 1366 × 768, with the real rectangles, the hull included. `look.test.ts` takes the new rectangles, in the windows of criterion 30. `rules.test.ts` does not change. A key held down, a key with Ctrl, and Escape with a message open behave as today. The places of criterion 30 are checked in a browser. Each screen of `0032-mockup/` is compared with the real page at the same size, as `LOOK.md` says, and the pictures are shown to the one who asked.

Hints, from a trial on a throwaway copy of v0.30:
- `frameAbove` takes room at the right only. Given the free rectangle, the deck of today has cells of 13.2 pixels at 1920 × 1080 (16.9 today) with 74 pixels taken at the top and 304 at the bottom; at 1366 × 768, 7.3 with the same trays (11.0 today), and 8.8 when the top takes 66 and the bottom 230. Hence the lower tray of criterion 19.
- For criterion 27, going farther and sliding the point looked at along the floor is enough: it moves the ship, not the planet, whose place on the screen depends on the turn and the tilt only. With 66 pixels at the top and 114 at the bottom, the hull stayed between them in the five windows, and at 72 pixels or more from the planet (9 to 13 today).
- `lookAt` tries 7 × 7 places. With the list, the card of someone, the bar and the band about where they will be, it found the planet in orbit, and at every height down to 39 degrees under the horizon, in windows of the six sizes of criterion 30 (the ark never has a planet lower than 25). With "Cap" open it found nothing at 1024 × 640, nor with the stock: hence criterion 23. Lower than that, where the test of today looks too, it found nothing at 844 × 390 from 52 degrees on, nor at 1024 × 640 at 86: there, the test may stop at 39 degrees, and says why.
- `Game.tsx` gives `view.look` the rectangles of `.panel, .help`, and `view.above` the one of `.builder`: one mark on all that is over the view serves both.
- On v0.30, the builder is 839 pixels high, 642 of them in sight at 1366 × 768: "Lancer les travaux" is out of sight there today.
- It may be three commits: the bar and the band; "Construire" and "Cap"; the list "À décider". Each leaves a game that works.
- Not tried: the trays in the real page, the phones, the cost of the list on the server.

The time per image does not grow (limit of 2 ms), and what is over the view is not drawn again at each image. A tick stays under 0.1 ms, the ticks caught up cost nothing more, and nobody waits longer for the first image.

Out of scope: entries for the crew, defence, a convoy or a journal, views of the deck (air, energy, temperature) and decks on several levels, each with its own change; a radial menu, a search among the tools, keys that one can change, a gamepad; settings, sound; signing out from the game; lines that one can put away or that each player would have for themselves; any new order, rule or price.
