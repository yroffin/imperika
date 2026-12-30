# ADR 0041: One bar, and one table of its entries

Status: accepted (2026-12-30). Completes ADR 0025 and ADR 0029 (how the course and the builder open) and ADR 0037 (what stays over the tree).

## Context
Each function had brought its own button at the top of the screen, its own key in the code, and its own words in a line of help. The screen was that of a page, not of a game, and there was no place for the functions to come.

## Decision
- What one does is in a bar at the bottom, what one reads is in a band at the top, and one panel at a time is between them.
- The entries of the bar are one table, `screens/entries.ts`: what each opens, its name, its key, its icon, and whether it is for a finger. The bar, the keys and the list of keys of the menu read it. An entry more is one line there, and its panel. The buttons of the view are a second table, read by the same list.
- The tools of the builder are one table too, `screens/tools.ts`: the tab of each, its name, its picture and its size. A tool more is one line there, and its picture. "Effacer" and "Gommer" are not cards: they belong to the tab, and going to another one puts them down, so that nobody clears without having asked for it there.
- What needs room, the builder and the course, is in a tray over the bar, not at the side: the deck and the ship are wide, and a side panel took from their width. The tray is held by its bottom: with more to say it grows upwards, and its cards and buttons stay under the pointer.
- The page holds one id of a material, the steel, which never leaves the band. It is a choice of what is shown, not a rule of the game.
- What waits for a choice is told by the server, in `domain/deciding.go`: a kind, how many, and the corner, the zone, the planet or the technology it is about. The page has the words, and what each kind opens. A rule in the page would be a second copy of those of the domain: whether a capsule could still search depends on its trip, on the departure and on the jump.
- That list is found again from the world, not kept by it. It is made for the pages open, once for each second, and sent when it changes, as the stock is: the ticks caught up do not make it.
- The list keeps its place in the page while it is folded into a button, without being seen: whether there is room for it beside a panel is measured, not written for each window.
- Nothing is put there for later: no empty entry, no button that does nothing yet.
- The band and the bar stay over the tree of the technologies, as over the ship. The tree gets what is over it at each side, and stands in the room left.
- All that is over the view has a mark in the page, `data-over`, whatever it looks like. The view takes the rectangles of those marks: to look for a planet, all of them; for the view of the opening, those of the band and of the bar; from above the deck, the one of the tray too. A panel more has nothing to declare elsewhere.
- The view of the opening keeps its turn and its tilt (ADR 0039). The eye goes farther and the ship goes down, until the hull is between the band and the bar, and clear of where the planet to reach comes: 25 degrees under the horizon, on the left. The page knows that place as a number, checked by a test: the view is chosen before any planet comes.
- The icons are paths drawn in the page, in the colour of the text. The pictures of the three things are images made from the game, 34 KB in all.

## Consequences
- The ship is about 15 % smaller than before in the view of the opening. Any larger, it would touch the planet to reach, or go under the bar.
- The names in the band are measured by their number of digits, not by the browser: a font whose digits are wider needs other numbers there.
- What waits is found in 1.2 µs, with eight printers.
- Rejected: lines that each player could put away, which would have to be kept for each of them; events in the journal, which tells what happened and not what did not. Also a library of icons, for some twenty-five paths; keys kept with each panel, which could not be listed nor checked against each other; the rectangles of the panels written in the code of the view, which would have to follow the style sheet.
