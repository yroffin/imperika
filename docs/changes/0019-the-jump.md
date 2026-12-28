# Change 0019: The jump to another system, how it works

Goal, scope and the 12 criteria are in `fiches/0019-the-jump.md`: this file does not repeat them. It settles what they leave open, for whoever writes the
code. Both files are deleted before the last commit of the change. "C5" is criterion 5.

## 1. Corrections to the brief

- **Radius of the star HD 136352**: 1.054 radius of the Sun, and not 1.00. It is the value of Ehrenreich et al. 2023 in the NASA Exoplanet Archive, the source the
  brief names. Voyages were tried with both: no difference one could see.
- **HIP 75181** is 0.13 parsec from the place of the brief in the catalogue, not 0.07 (14.813 parsecs for 14.682). It would shine there at magnitude -4.6. C4
  does not change.

## 2. Rules (`domain`)

### Systems
- `System` is a name: `hd110067`, `hd136352`. `domain` holds, for each, its planets from the closest to the farthest. Orbits, radii and stars stay in `application`.
- A `Planet` stays a letter. `World.System` says of which system, and `Event.System` too. The planets open are those of the present system.
- A new world is at `hd110067`. The draw of the next planet does not change, so neither do the voyages of a world without players (C12).

### The jump, tick by tick
An order obeyed at tick T gives `Jump{To, Leaves: T+30, Arrives: T+60}`. `World.Ready` is the tick from which the engines may jump again, 0 at first.

| Ticks | State | What happens |
|---|---|---|
| T | preparing | event `jump_prepared` |
| T+1 to T+29 | preparing | any player may call it off: event `jump_called_off`, and `Jump` is empty again |
| T+30 | jumping | event `jump_began`. An order to call off obeyed at this tick is too late |
| T+60 | arrived | the system changes, event `jump_ended`, `Ready` = T+60+720 |

- **When**: beside a planet, at any time of the stay, without a planet chosen, and with no jump already asked. The 30 minutes of ADR 0025 before leaving a planet do not apply.
- **Why not**: `under_way`, with the ticks to the arrival; `engines_rest`, with those left; `preparing` and `jumping`, with the time left. When both of the first two
  hold, the one that ends last is told, as in ADR 0026.
- Calling off does not tire the engines: one may prepare again at once.
- **Orders** of players: `prepare_jump`, with the system and the stop, and `call_off_jump`, with the stop. One for another stop, for the present
  system or for an unknown one changes nothing and leaves no event.
- **What is held** from T to T+60: choosing, taking back, leaving at once and changing the speed do nothing. `Leaving` and `Throttle` gain the
  reason `jump`. The planet chosen is kept during the preparation, and found again if it is called off.
- **A departure due** during the preparation waits. Called off after it was due, the ark leaves at that same tick, its cause being that it was due. If the jump
  begins, that departure is dropped, and so is the planet chosen, without an event of their own: `jump_began` explains them.
- An arrival is never held: an order obeyed at the very tick of an arrival is accepted, and `ark_arrived` is still told.

### The arrival
- The ark is beside the farthest planet, d or g, for 5 days from T+60, at the speed it had, with no planet chosen and no change of speed.
- `Voyage` is then made up, as `Moor` does: from the next planet towards the star to the farthest one, `Left` = T+30, `Arrives` = T+60. `Before` is the same, so
  that nothing of the other system is left. The stop is named T+30, which no other stop can be.
- Only `jump_ended` is told, never `ark_arrived` as well.

### Events

| Kind | Cause | Who | System | Planet |
|---|---|---|---|---|
| `jump_prepared`, `jump_called_off` | `player` | the player | the one to reach | |
| `jump_began` | `time` | | the one left | the one left |
| `jump_ended` | `time` | | the one reached | the one reached |

Every event with a planet now has its system. An older line, with a planet and no system, is read as HD 110067.

## 3. Places in the sky (`application`)

- One table for each system: radius of the star, distance to the Sun, orbits. `starRadius`, `orbits` and what uses them take the system of the world, and the memory of
  the ways (`chart`) is dropped when it changes.
- During a jump, the server sends **no sky at all**: the page cannot show what it does not have.
- "The Sun can be seen" is computed from the distance: its magnitude, 4.85 at 10 parsecs, against the 6.5 of the sky files. It is 5.7 from HD 136352, 7.4 from HD 110067.
- Tried on a copy of the code, on 300 voyages of the second system: at least 3.1 radii from the star and 7.7 from a planet, the planet to reach aside by 39 degrees at
  most, and 1 voyage in 17 within 3 radii of the star before it is bent. The rules of ADR 0023 to 0026 hold as they are.
- Some **tests** do not, because their numbers are those of the first system: Kepler's ratio, the lists of six planets, and the longest step after a change of speed near the star
  (790 000 km for a limit of 780 000). Each system gets its own values. A planet left may also grow a little at first, when the ark passes by it.

## 4. What the pages receive

| Type | Change |
|---|---|
| `Welcome` | `planets` becomes `systems`: for each, `system`, `lightYears`, `sunSeen`, `planets`. All of them, so that a page opened before a jump knows the next one |
| `Welcome`, `News` | `sky` is null during a jump. `SeenSky` gains `system` |
| `Seen` | `system` and `voyage` are null during a jump. New `jump` |
| `SeenJump` | `can` (`ready`, `under_way`, `engines_rest`, `preparing`, `jumping`), `wait` in ticks, `to` (null when no jump is asked), `open`: the systems one may jump to |
| `SeenCourse` | `held` is true from the order to the arrival: then `open` is empty and `departs` is null |
| `Told` | `system`, null when there is none |
| `CourseRequest` | `system`, null but for `prepare_jump` |

The player who prepared or called off is only told to admins, as for the course.

## 5. Saving

- Format 8: `system`, `jump`, `ready`. An older world is at `hd110067`, without a jump, its engines ready. A world of format 7, saved during a voyage with a change of speed and a planet chosen, is
  added to `testdata/` **before** `World` changes.
- A new migration adds the field `system` to the journal. The lines already there are not touched.

## 6. On the screen

### Sky files
- `make.mjs` holds the two systems: place, turn around the Sun (chosen by eye for the new one), number of the star to leave out. It makes `sky.bin`, unchanged to the byte (HD 110067 is not in the
  catalogue), and `sky-hd136352.bin`: 8 684 stars, 69 KB, the Sun being the 3 461st.
- It stops if the star to leave out is not found, if the Sun is missing from the second file, or if it is in the first.

### Passing from one to the other
- The page loads the stars of the present system. It asks for the others as soon as `jump.to` is known, and keeps both. Opened during a jump, it only loads those of `jump.to`.
- When the jump begins, stars, star and planets fade together where they were, in 1.5 seconds. At the arrival, those of the new system come in as long. Reduced motion changes nothing to it.
- What is shown only changes system when it is fully faded. If ticks were missed, it changes at once, without fading. Between two systems, nothing slides and the bow does not turn.
- Stars that come late come in with the same fading; the star and the planets do not wait for them.
- Dust goes by from the start of the jump to its end at the pace of the ultra speed, whatever the speed of the ark, and never with reduced motion or without the link.
- When the jump begins, a turn of the view towards a planet stops, and the name written goes. V then does nothing until the arrival.

### Looks
- The colours of the planets are named by system in `theme.css`: `--color-planet-hd110067-b`, and so on. The new three have a cloud, a band and a pattern of their own, and the new star, a little hotter
  (5 664 K), has its own colour.
- Still one draw call. What each system needs is made once, when the view is built; the fading is one number given to the shaders.

### Seeing the Sun
- The button turns the view as V does, towards the Sun: a point, at the horizon. "Le Soleil" is written under it, by the same rules as the name of a planet.
- As for V, only the star or its glow may hide it, for a short while. Another star of the same brightness is 0.85 degree away: the name must be right under the Sun.
- From HD 110067, the button is disabled, with the reason beside it. During a jump, there is no button.

### Texts

| Where | Text |
|---|---|
| Top panel | `Saut vers HD 136352 dans 28 s`, then `Saut vers HD 136352, arrivée dans 28 s` |
| Course, title | `Saut` |
| Course, the other system | `HD 136352 : 3 planètes, à 47,9 années-lumière du Soleil` |
| Course, the present one | `Ici, HD 110067 : à 104,9 années-lumière du Soleil` |
| Buttons | `Sauter`, then `Confirmer le saut` and `Renoncer`; `Annuler le saut` |
| Why not | `Sauter : impossible pendant un voyage, arrivée dans …`, `Sauter : les moteurs seront prêts dans …` |
| Course held | `Le cap et la vitesse attendent la fin du saut.` |
| The Sun | `Voir le Soleil`, `Le Soleil`, `Le Soleil est trop pâle pour être vu d’ici.` |
| Journal | `Saut préparé vers …`, `Saut annulé vers …`, `L’arche saute depuis …`, `L’arche arrive à …` |

- The confirmation is in the panel, works with the keyboard, and goes if the jump is no longer possible. Calling off asks nothing.
- During the jump, the list of planets is not shown: it belongs to neither system. The speeds stay, disabled.
- The admin page shows the system, the preparation and the jump under "Voyage".

## 7. Two parts

| | Part 1: several systems (C1 to C4) | Part 2: the jump (C5 to C12) |
|---|---|---|
| Brings | tables by system, `system` in the world, the journal and the contract, second sky file, looks, format 8, migration | orders, events, `jump` and `ready`, sky absent, fading, panels, the Sun |
| On screen | nothing new: the second system is only reached by tests | all of it |
| `VERSION` | 0.17: nothing new to do or see | 0.18 |

`jump` and `ready` are empty when missing: a world saved by part 1 is read by part 2 without another format.

## 8. Tests

| | At least |
|---|---|
| C1 | the tests of voyages, course, speeds and sky run on both systems; in the second, the course offers two planets; V finds a clear view there |
| C2 | the journal tells b of each system; an older line is read as HD 110067 |
| C3 | nine planets, all different by colour alone, colours in the theme |
| C4 | both files under 150 KB and up to date with the script; the Sun along x in both; HIP 75181 left out by its number; without it, the script stops |
| C5 | each reason and its wait, one tick before and at the end; back and forth; no jump in a year without players |
| C6 | calling off at T+29 and T+30; each order held changes nothing; a departure due waits, then leaves when called off |
| C7 | farthest planet, 5 days, speed kept, no choice left; the crew and the Vigil live the same with and without a jump; a stop of the server in the middle |
| C8 | the four events; the journal alone replays a world with jumps |
| C9 | never two systems in one image, also after missed ticks; late stars; pace of the dust; reduced motion |
| C10 | each state gives its text and buttons; nothing is sent without confirming |
| C11 | Sun in one file and not in the other, magnitude 5.7; the view turns to where it is drawn; button disabled at HD 110067 |
| C12 | conversion of format 7; same voyages over a year; time of a tick |
| Data | the exception of the licence names the two files, and refuses a third |

Time per image: measured as in ADR 0022, in each system and during a jump, before and after. The result goes in the ADR.

## 9. Documents, with the code

- **ADR 0027**, several systems (part 1), and **ADR 0028**, the jump (part 2). They amend 0022 (one file for each system, the exception names both), 0023 (one system, a sky always sent), 0025 (orders, a planet chosen that is lost) and 0026 (a
  stop named by the departure: here, the beginning of the jump; one more reason not to change speed).
- **simulation.md**: the two systems, the jump, its rules and events. No longer true: HD 110067 as the only system, "the five others", what the world remembers.
- **display.md**: no longer true: the Sun "too faint", "the six planets", dust "only during a voyage". To add: the fading, the jump in both panels, seeing the Sun.
- **admin.md**: system and jump in "Now", the four events. **access.md**: preparing and calling off a jump is playing.
- **CREDITS.md**: `sky-hd136352.bin`, Ehrenreich et al. 2023. **AGENTS.md**: "One exception, `sky.bin`" names both files. **assets/sky/README.md**: two files.
- **changes/README.md**: the systems and the jump leave the list of ideas.

## 10. What to look at

With `make demo`: open the course, "Sauter", confirm. Watch the 30 seconds of preparation, the fading, the dust, then the new sky; "Voir le Soleil"; V on planet d; voyages to b and c. Then the same with reduced motion,
on a small screen, by reloading the page in the middle of the jump, and by stopping the server there.
