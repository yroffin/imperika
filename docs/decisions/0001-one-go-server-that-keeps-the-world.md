# ADR 0001: One Go server that keeps the world, pages that show it

Status: accepted (2026-12-27)

## Context
Imperika is a game in isometric 3D, in the browser, mostly written by AI agents. Its world must go on when nobody
plays, and be observed: a closed tab computes nothing.

## Decision
- One Go binary, as pantryradar: PocketBase used as a library, our routes, the React app embedded.
- The server is the only truth. The living world is in memory; PocketBase keeps a copy of it, the journal and the
  accounts.
- The pages receive the world as server-sent events, ready to show, and send requests. They compute no rule.
- The TypeScript types of the pages are generated from the Go ones, and a test refuses a file out of date.
- Three.js draws the 3D, React the panels and the admin.
- Our routes only use the standard library: PocketBase is their host, in one package.

## Consequences
- One container, one folder to back up, one server at a time on a world.
- The rules, the routes and the pace are tested without PocketBase, in milliseconds.
- A change that reaches the screen touches two languages.
- PocketBase is still in 0.x: updating it is a change of its own.
- Rejected: Node (one language, but another way of working than pantryradar, and SQLite still experimental there);
  WebSocket (the pages have little to say, and requests do it); living the absence again when the page opens (nothing
  to observe meanwhile); Godot (scene files are hard for agents); Phaser (2D).
