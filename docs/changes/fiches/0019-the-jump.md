# Change 0019: The jump to another system

Goal: the player takes the ark from one star to another, closer to the Sun, and the Sun appears in the sky for the first time.
Specs: simulation.md, display.md, admin.md, access.md. New ADR: several systems, the jump, their data; it amends ADR 0022 (one file of
stars), 0023 (one system) and 0025 (orders of the course). Written for v0.17. Two parts, in this order, may be two commits: several
systems (1 to 4), then the jump.

The second system is a real one too: HD 136352, also called nu2 Lupi, 47.9 light-years from the Sun, 105 from HD 110067.
- Place: right ascension 15h 21m 45.63s, declination -48° 19' 07.74", 14.682 parsecs. Star: 1.00 radius of the Sun, 5664 K.
- Planets, from Ehrenreich et al. 2023 (https://exoplanetarchive.ipac.caltech.edu/overview/HD%20136352), in the units of change 0015.
  The passage is BJD - 2 459 600, less than 0 when before:

| Planet | Period, days | Orbit | Radius | Passage |
|---|---|---|---|---|
| b | 11.577794 | 0.0963 | 1.643 | -655.62936 |
| c | 27.592076 | 0.1717 | 2.857 | -645.59058 |
| d | 107.1363 | 0.4243 | 2.507 | -268.81239 |

Acceptance criteria:
1. A system is data: its star, its place, its planets. Voyages, course, speeds and the view on the planet follow the same rules in both, and a test
   runs those of changes 0015 to 0018 on both. With three planets, the course offers the two others.
2. A planet is known by its system and its letter: both systems have a b. The journal tells which; older events are those of HD 110067.
3. The three planets have looks of their own, in colours of the theme, and none looks like one of the six others.
4. The script makes one file of stars for each system, under 150 KB each, with the Sun in the plane of the orbits. The star of the system is
   left out by its number in the catalogue (HIP 75181), and not by its distance: the catalogue puts it 0.07 parsec away, where it would be a dazzling false star.
5. Only a player decides to jump, by an order: the ark never does it alone. They may from beside a planet, to the other system, back and
   forth. The first jump is possible at once; then the engines need 12 hours aboard after each jump, 12 minutes of real time. The server
   says what may be done, or why not and how long to wait.
6. A jump is prepared for 30 minutes aboard, 30 seconds, during which any player may call it off. Then it lasts 30 minutes more and nothing
   stops it. From the order to the arrival, the course, the speed and the departure cannot be changed, and a departure that was due waits.
7. The ark arrives beside the farthest planet of the other system, as after a voyage, at the speed it had, without a choice of course. It stays 5
   days, as anywhere. Life aboard, needs and the Vigil go on as if nothing happened, and a server stopped during a jump ends it when it lives the ticks missed.
8. Preparing, calling off, leaving and arriving are events, with the system, their cause, and the player when there is one.
9. On the screen, the stars, the star and the planets fade as the jump begins, only the dust goes by, at the pace of the fastest speed, and the new sky
   appears at the arrival. Nothing of a system is ever shown with the other. The new stars are loaded during the preparation; if they are
   late, the background stays plain, as in change 0014. With reduced motion, no dust, and the same fading.
10. The panel at the top tells the preparation and the jump, with the time left. The course has a part for the jump: the name of the other system, its number of
    planets, its distance to the Sun and the one of the present system, "jump", "call off", and why it is not possible. It asks to confirm.
11. From HD 136352, the Sun is in the file, magnitude 5.7: a faint star, like the 3 500th of the sky. A button of the course, "see the Sun",
    turns the view to it as V does for a planet, and writes "Le Soleil" beside it. From HD 110067, the button says that it is too faint to be seen.
12. An older world loses nothing (format 8): it is at HD 110067, its voyage goes on. Without players, a year gives the same voyages as before. The same
    seed, presences and orders give the same world. A tick stays under 0.1 ms, and the time per image, measured in both systems and in a jump,
    does not grow by more than 0.05 ms.

Data: the ADR names Ehrenreich et al. 2023 and the NASA Exoplanet Archive, and CREDITS.md too. `sky.bin` and the new file stay under CC BY-SA 4.0:
the exception of ADR 0022 and its test now name both, and nothing else.

Out of scope: a third system, the solar system, the Earth and the Moon, fuel or any cost of a jump, a danger at the arrival, the convoy, a new look for the dust
(change 0020), names of our own, planets that go around in less than 9 days: voyages of 4 days would no longer be straight there.
