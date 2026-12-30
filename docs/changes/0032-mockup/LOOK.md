# The look of change 0032

What the mock-up looks like, in numbers. The change says what the screen does and is right wherever the two differ. The pages beside open in any browser, without the network; their HTML holds the exact styles. They are a picture to be compared with, not code to be copied: no inline style, no colour outside `theme.css`, no text outside `i18n.ts`.

## The pages
Each `.html` has its image, `.jpg`, at the size of the window.

| Page | Window | What it shows |
|---|---|---|
| 1-en-jeu | 1920 × 1080 | the game, "À décider", someone |
| 2 to 5-construire | 1920 × 1080 | the four tabs of the builder |
| 6-cap | 1920 × 1080 | the course |
| 7-technologies | 1920 × 1080 | the tree and its panel |
| 8-stock | 1920 × 1080 | the stock |
| 9 and 10-construire-1366 | 1366 × 768 | the lower tray and bar, under 800 pixels high |
| 11-en-jeu-1366 | 1366 × 768 | the game, the panel of someone above the bar |

The ship behind is an image of v0.30: it does not show the new framing of criteria 19 and 27, and its place is not to be copied. The names, the numbers and the planets are examples. What the pages lack is made from the text, in the same look: "Menu", the part of the jump, the message of a forgotten world, refusals, "À décider" folded, the panels of a printer and of a capsule, the list of the technologies, small windows. In 6-cap, "Voir la planète", "Voir le Soleil", the rank and the size are missing: criteria 20 to 23 ask for them. In 7-technologies, the goal says what it changes; "Changer d’objectif" opens the list at the goal.

## Colours
In `theme.css`, by role. A role that is there already keeps its name and takes this value: `surface`, `border` and `text-muted` change a little, for the other pages too. The 3D view does not read these three.

| Role | Value |
|---|---|
| panel, band | rgb(12 17 27 / 93%) |
| button, card | #1c2434 |
| button of the voyage | #182031 |
| edge of all of them | #3a4660 |
| text, quiet text | #f3f5f9, #a9b4c8 |
| gold, its edge, text on it | #f2b84b, #ffd98a, #1b1405 |
| card chosen, behind | #332d24, with an edge of 2 px in gold |
| empty part of a bar | #2c364a |
| hunger, fatigue, morale | #e58a4a, #8fb8ff, #7fe3d4 |
| study | #7fe3d4 |
| shadow of a panel | 0 14px 40px, black at 50 % |

The colours of materials and planets come from their files, as today.

## Text
Geist. 15 px, line of 1.35. Hour 20 px, 700. Titles of panels 20 px; of the tray of the course 17 px. Entries of the bar 14 px, 600; their key 13 px, 600, at the upper right. Second lines 14 px, on the cards 13 px, quiet. "Lancer les travaux" 16 px, 700. Total of a material in the stock 22 px. Numbers with `tabular-nums`. Nothing smaller than 13 px.

## Sizes, in pixels
| What | 800 high or more | less than 800 high, builder open |
|---|---|---|
| Band | 58, padding 20 | 58 |
| Button of the voyage | 72 high, from the top, lower corners 14; planet 42 | the same |
| Edge of the window to the panels | 20 | 20 |
| Panels at the left and right, from the top | 84 | 84 |
| Bar, from the bottom | 20 | 12 |
| Entry of the bar | 104 × 74, icon 30 | 104 × 48, icon 22 |
| Bar: padding, gap | 6, 6 | 6, 6 |
| Tray, from the bottom | 116 | 80 |
| Tray: widest | 1360 | the window less 40 |
| Tabs | 44 high, line of 3 in gold under the one chosen | 38 |
| Card of a tool | 152 wide at most, picture 70 high | picture 38 high |
| "Effacer", "Tourner" | 116 wide | 116 |
| Part of the draft | 290 wide | 290, the line of the draft goes beside the tabs, and so do refusals |
| "Lancer les travaux" | 46 high | 40 |

"À décider" 320 wide, 8 between two lines, padding 11 and 14, icon 24. Someone 400 wide, portrait 128 × 168, bars 8 high. Stock 400 wide, bars 8 high, the widest for the material that has the most. Panel of the tree 340 wide. Buttons of the camera 48 × 58, 6 apart. Part of the course with the speeds 340 wide; planets 19 pixels across for the radius of the Earth, on a line of 2. Corners: 6 for a panel, 4 for a button or a card. Edges of 1.

Under the pointer, the edge of a button goes gold, in 0.15 s. The focus is a line of 2 in #ffd98a, 2 away.

## Icons
In a square of 24, without fill, in the colour of the text, round ends and joins, line of 1.8 (1.7 in the bar, 1.6 on the cards).

| Icon | Path |
|---|---|
| Construire | `M3 21h18M5 21V10l7-5 7 5v11M9.5 21v-6h5v6` |
| Cap | `M12 21a9 9 0 1 0 0-18 9 9 0 0 0 0 18zM15.5 8.5l-2 5-5 2 2-5z` |
| Stock | `M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9` |
| Technologies, study | `M12 21v-7M12 14l-6-4M12 14l6-4M12 10V6M6 10a2.2 2.2 0 1 0 0-4.4A2.2 2.2 0 0 0 6 10zM18 10a2.2 2.2 0 1 0 0-4.4 2.2 2.2 0 0 0 0 4.4zM12 6a1.8 1.8 0 1 0 0-3.6A1.8 1.8 0 0 0 12 6z` |
| Menu | `M4 6h16M4 12h16M4 18h16` |
| Vigil | `M12 3l8 3v6c0 4.6-3.3 7.6-8 9-4.7-1.4-8-4.4-8-9V6z` |
| Humans | `M9 11a3.5 3.5 0 1 0 0-7 3.5 3.5 0 0 0 0 7zM2.5 20c0-3.6 2.9-6 6.5-6s6.5 2.4 6.5 6M16 4.5a3.5 3.5 0 0 1 0 6.3M18 14.5c2.1.8 3.5 2.8 3.5 5.5` |
| Robots | `M12 4v3M6 10a6 6 0 0 1 12 0v6a2 2 0 0 1-2 2H8a2 2 0 0 1-2-2zM9.5 12h5M4 13v3M20 13v3` |
| Printer to decide | `M4 20h16M6 20V9l4-4h8v15M10 5v5H6M10 14h4v3h-4z` |
| Close | `M6 6l12 12M18 6L6 18` |
| Quart de tour à gauche | `M4 12a8 8 0 1 0 3-6.2M7 2v4h4` |
| Quart de tour à droite | `M20 12a8 8 0 1 1-3-6.2M17 2v4h-4` |
| Vue de départ | `M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5` |
| Voir la planète | `M12 18a6 6 0 1 0 0-12 6 6 0 0 0 0 12zM3 15.5c3 1.6 15-3.5 18-7` |
| Effacer, Gommer | `M4 16l9-9 6 6-6 6H8zM9 11l6 6` |
| Tourner | `M20 12a8 8 0 1 1-3-6.2M17 2v4h-4` |

## Cards of the tools
The picture of a zone, of a wall, of a door or of a mark is this path, 40 wide (28 in the lower tray), on its colour. White, but #1b2436 on "Infirmerie" and #ffd02e for "Ligne" and "Atterrissage". A little darker than the floors, so that white is read on them.

| Tool | Behind | Path |
|---|---|---|
| Dortoir | #5366ab | `M3 18V7M3 15h18v3M21 15v-2a3 3 0 0 0-3-3H9v5M6 12.5a1.5 1.5 0 1 0 0-3 1.5 1.5 0 0 0 0 3z` |
| Serre | #3f7f52 | `M12 21V11M12 11c0-4 3-6 7-6 0 4-3 6-7 6zM12 14c0-3-2.500-5-6.500-5 0 3.500 2.500 5 6.500 5z` |
| Infirmerie | #cfd8e3 | `M9.500 4h5v5.500H20v5h-5.500V20h-5v-5.500H4v-5h5.500z` |
| Moteurs | #a3532f | `M13 2L5 13h6l-1 9 9-12h-6z` |
| Salle commune | #2f8497 | `M4 20v-8a2 2 0 0 1 4 0v3h8v-3a2 2 0 0 1 4 0v8M6 10V6h12v4M4 18h16` |
| Prison | #8a4a6b | `M5 3v18M9.700 3v18M14.300 3v18M19 3v18M3 7h18M3 17h18` |
| Mur | #5d6880 | `M3 6h18v12H3zM3 12h18M9 6v6M15 6v6M6 12v6M12 12v6M18 12v6` |
| Porte | #a8741a | `M5 21V3h14v18M3 21h18M12 3v18M9.500 12v1M14.500 12v1` |
| Flèche | #48536a | `M3 10h10V6l8 6-8 6v-4H3z` |
| Ligne | #48536a | `M2 11h20v2H2z` |
| Passage piéton | #48536a | `M4 5h16v2H4zM4 11h16v2H4zM4 17h16v2H4z` |
| Atterrissage | #48536a | `M12 18a6 6 0 1 0 0-12 6 6 0 0 0 0 12zM12 9v6M9 12h6M3 7V3h4M17 3h4v4M21 17v4h-4M7 21H3v-4` |

"Réserve", "Imprimante" and "Capsule" have an image of the game: `images/reserve.jpg`, `printer.jpg` and `capsule.jpg`. They come from v0.30 and may be used as they are, made smaller to keep the 60 KB of criterion 32.

## Is it right?
Open the page of the game and the page of the mock-up in windows of the same size, one screen after the other, and compare the two images: places, sizes, colours, texts, what is in gold. Mend what differs without a reason in the change, then show both images to the one who asked.
