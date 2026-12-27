# ADR 0013: Accounts by OpenID, roles by settings

Status: accepted (2026-12-27). Taken from pantryradar.

## Context
Whoever opens the page of the game sends the Vigil away, and an admin can change the course of the world.

## Decision
- PocketBase holds the sessions. Signing in goes through an OpenID provider, Cloudflare Access, sending back to our own page
  `/auth/callback`, never to `/api/oauth2-redirect`.
- Two lists in the settings: `ADMIN_EMAILS` and `PLAYER_EMAILS`. They are checked at the sign-in and on each request.
- A demo mode opens one account with a password, and is refused together with OpenID.

## Consequences
- The server must reach the issuer when it starts.
- Adding someone needs a restart: fine for a few people.
- One role per list. Players with their own rights in the world would need an ADR.
