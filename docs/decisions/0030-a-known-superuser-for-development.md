# ADR 0030: A known superuser for development

Status: accepted (2026-12-28). Amends ADR 0003 (no credential in any tracked file): one exception.

## Context
During development, one looks into the database through the admin UI of PocketBase. Each new `dev_data/` asked for a superuser to be made by hand.

## Decision
- `make dev` makes a superuser at each start, or gives it its password back, with the command of PocketBase. Its address and its password are in the `Makefile`, and in no other file.
- This password protects nothing, and must not: it is only for `dev_data/`, which holds a world to play with, and the server of `make dev` only listens on `127.0.0.1`. `make run`, `make demo` and the image have no such account: a test holds it.
- It is the only credential a tracked file may hold. ADR 0003 stands for all the others.

## Consequences
- A `dev_data/` is never to be served elsewhere, nor taken for the data of a real server.
- With a `.env`, `dev_data/` also holds the OIDC secret, as ADR 0003 says: whoever uses this machine can read it in the admin UI.
- PocketBase wants an address and 8 characters at least: `admin` alone is refused, as a name and as a password.
- The password is written again at each start of `make dev`, which signs out of `/_/`. A reload after a change of code does not.
- Rejected: a password drawn by chance and told at the start, as in the demo, which one has to go and read each time; `admin` alone, which has to go around the checks of PocketBase.
