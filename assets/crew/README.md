# The people of Imperika

`make.py` makes `web/src/render/crew.glb` (ADR 0021): four people in their suit, six haircuts, their
pictures, how they walk and rest, and a list of faces for afar. It is only needed to change them: the file made is versioned. Made with Blender 5.3.1 and MPFB 2.0.18.

1. Put MPFB in a profile of Blender apart from yours: set `BLENDER_USER_RESOURCES` to an empty folder, then
   `blender -b --factory-startup --command extension install-file -r user_default --enable mpfb.zip`, with the
   archive of https://extensions.blender.org/add-ons/mpfb/.
2. In a folder of downloads, unpack from https://files.makehumancommunity.org/asset_packs/ the pack
   `makehuman_system_assets` as `system/`, and the pack `suits03` as `suits/`.
3. `blender -b --python-exit-code 1 --python make.py -- <downloads> ../../web/src/render/crew.glb`

It takes about two minutes. With `DRAFT=1`, 45 seconds, for a coarse one. A last argument, a folder, keeps the pictures to look at.
The walk and the rest are in `walk.py`, and need no Blender to be tried. `fewer.py` chooses the faces seen from afar.

What was downloaded, on 2026-12-27:

| File | SHA-256 |
|---|---|
| `mpfb.zip`, MPFB 2.0.18 | `c075b3e9b94b8e5556a5f03f4653602d02ea306de08126e8f55ed6dee28a2dad` |
| `makehuman_system_assets` | `b542127a8e25547c7c29c19f2d1d2adb9a664c80396ecd694095dbc8028a0107` |
| `suits03` | `74ace28794d27186a3f3ee26058f16906fe3c46f9f7e35a9ac7f622cd5e821eb` |

A work added here is added to `CREDITS.md` with its licence: a test compares them.

Who wears which haircut is known by the page too: `HAIRCUT_OF` in `web/src/render/people.ts`. The looks of the crew are chosen there.
