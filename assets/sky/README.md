# The stars of Imperika

`make.mjs` makes one file for each system (ADR 0022, ADR 0027): the direction, the brightness and the tint of each star that a naked
eye would see from there. `web/src/render/sky.bin` is for HD 110067, `sky-hd136352.bin` for HD 136352. It is only needed to change them:
the files made are versioned.

With Node 20 or later, from the root of the project: `node assets/sky/make.mjs`. It downloads the catalogue, 34 MB, and stops
if it is not the one expected. A catalogue already downloaded can be given as an argument.

The systems, their places and how they are turned are at the top of the script.

The catalogue is the HYG Database v4.1 of David Nash. Both files are made from it, and stay under its licence, CC BY-SA 4.0.
