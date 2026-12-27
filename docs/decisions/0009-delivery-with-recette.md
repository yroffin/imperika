# ADR 0009: Delivery through a recette stage

Status: proposed (2026-12-26). Taken from pantryradar.

## Context
Each change should be played before it reaches the players, with the pipeline already known at home.

## Decision
- Two long-lived branches: `develop` feeds recette, `main` feeds prod.
- GitHub Actions checks every pull request and push (`make check-go`, `make check-web`, gitleaks) and builds the image.
- A push to `develop` publishes `develop-<UTC time>-<sha>` and `tree-<git tree hash>` on GHCR.
- A push to `main` waits for approval in the `production` environment, then gives that same image the tag
  `main-<UTC time>-<sha>`. It is rebuilt only when its tree never went through `develop`.
- The cluster watches GHCR; GitHub never reaches the cluster.

## Consequences
- The GitHub environments `recette` and `production`, and the deployment in the cluster, are to be created.
- The world is in the volume `/data`, to back up. Recette and prod each have theirs.
- One replica, strategy `Recreate`: a deployment stops the world for a few seconds, which it then lives again.
