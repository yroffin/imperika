# The stars of Imperika

`make.mjs` makes one file for each system of `config/systems.yaml` (ADR 0022, ADR 0038): the direction, the brightness and the tint of each star that a naked
eye would see from there. It is `web/src/render/skies/<id>.bin`, with the id of the system. The files made are versioned: the script is only needed to change them.

Run it after a new system, or a change of `sky` or of `star.parsecs`: `make check` fails until then. The values each sky was made with are kept beside them,
in `web/src/render/skies.json`. The sky of a system that the file no longer has is taken away.

After `make setup`, from the root of the project: `node assets/sky/make.mjs`. It downloads the catalogue, 34 MB, and stops
if it is not the one expected. A catalogue already downloaded can be given as an argument.

The catalogue is the HYG Database v4.1 of David Nash. All the files of `web/src/render/skies/` are made from it, and stay under its licence, CC BY-SA 4.0:
nothing else may be in that folder.
