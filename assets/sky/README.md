# The stars of Imperika

`make.mjs` makes `web/src/render/sky.bin` (ADR 0022): the direction, the brightness and the tint of each star that a naked
eye would see from the ark, at the star HD 110067 (ADR 0023). It is only needed to change them: the file made is versioned.

With Node 20 or later, from the root of the project: `node assets/sky/make.mjs`. It downloads the catalogue, 34 MB, and stops
if it is not the one expected. A catalogue already downloaded can be given as an argument.

Where the ark is and how it is turned are at the top of the script.

The catalogue is the HYG Database v4.1 of David Nash. `sky.bin` is made from it, and stays under its licence, CC BY-SA 4.0.
