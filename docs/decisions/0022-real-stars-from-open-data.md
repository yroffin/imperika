# ADR 0022: Real stars from open data

Status: accepted (2026-12-27). Completes ADR 0021 on licences, for one file.

## Context
The stars were 6 000 points drawn by chance. The ark comes from a real place, and its sky can be a real one. The HYG Database
gives the place in space of about 109 000 stars, so the sky can be computed from elsewhere than the Earth. Its licence,
CC BY-SA 4.0, is not one of those ADR 0021 allows.

## Decision
- The stars are those of the HYG Database v4.1, by David Nash, that a naked eye would see from the ark: magnitude under 6.5.
  Those without a known distance are left out.
- The ark is 100 light-years from the Sun, towards Orion. The camera only looks down, so the sky is turned to have Orion beside
  the ship when the game opens. Both were chosen by eye, and are constants of the script.
- `assets/sky/make.mjs` makes `web/src/render/sky.bin`: direction, brightness and tint, 8 bytes for each star. The script and
  the file are versioned, the catalogue is not: the script holds its address and its SHA-256, and refuses any other.
- CC BY-SA 4.0 is accepted for this data only: `sky.bin`, which stays under that licence, and the few rows of the catalogue
  its test holds. The code keeps its own licence. Anything else still needs CC0 or CC-BY, and a test checks it.
- The page draws them in one draw call, with tints between three colours of the theme (ADR 0008).

## Consequences
- 8 698 stars, 70 KB. Building the game needs neither the script nor the network.
- Measured on a GTX 1060, 1400 by 850 pixels, 12 humans and 24 robots, images drawn one after the other without a pause. Mean
  time per image of six runs, before and after: 0.46 and 0.44 ms with the panel closed, 0.59 and 0.55 ms open. That is within
  what differs from one run to the next. With and without the sky in the same page, the whole sky costs 0.01 ms at most.
- Those times do not compare with the ones of ADR 0021: without a pause, the card stays at full speed.
- More than 40% of the sky, above the ship, is never seen: the camera does not look up.
- A sky that changes with a jump would need another file for each place, or the places of the stars in the page.
- Rejected: keeping only what is under the ship, to save 30 KB, which would tie the file to the limits of the camera.
