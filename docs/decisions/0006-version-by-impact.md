# ADR 0006: Version by impact

Status: accepted (2026-12-26). Same principle as pantryradar.

## Context
A browser may keep an old page for a while, and a bug report must tell which game was played.

## Decision
- The version is MAJOR.MINOR.PATCH. It starts at 0.1.0; 1.0 will be the first journey playable to its end.
- `VERSION` holds MAJOR.MINOR, edited by hand in the commit that deserves it. PATCH is the number of
  commits since `VERSION` last changed. `scripts/version.sh` computes it.
- The impact on the player decides:
  - major: the saved world can no longer be read, or a feature is removed (before 1.0, this is a minor);
  - minor: something new can be done or seen;
  - patch: everything else.
- The version is set at the build, and shown beside the name.

## Consequences
- The jobs that publish need the whole history. The script fails on a shallow clone rather than count wrong.
- After a squash the number may go down: merge `develop` with a merge commit.
