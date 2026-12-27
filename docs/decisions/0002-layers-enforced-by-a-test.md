# ADR 0002: Layers enforced by a test

Status: accepted (2026-12-27)

## Context
Agents write part of the code. A rule in a route, in the drawing loop or in a PocketBase hook can only be tested by
running everything. A rule written only in AGENTS.md gets forgotten.

## Decision
| Package          | Contains                                         | May import                             |
|------------------|--------------------------------------------------|----------------------------------------|
| `domain`         | the world, its rules, ports                      | standard library, without I/O          |
| `application`    | the living world, the sandbox, what pages receive | `domain`, standard library, without I/O |
| `infrastructure` | PocketBase, routes, pace, settings, contract     | the layers above, any library          |
| `main.go`        | composition root                                 | everything                             |

- `internal/architecture` parses the sources and fails on a forbidden import, on real time or lots in the first two
  layers, and on a loop on a map in `domain`. It proves on fake files that it catches them.
- In web/, a test refuses a text outside i18n.ts, a colour outside theme.css, and React in the 3D view.
- The gate is `make check`: gofmt, `go vet`, `go test`, then `tsc` and vitest.
- Weakening a check needs a new ADR.

## Consequences
- Days of game are tested in milliseconds.
- Limit: the tests read code, not intent. Review still watches for rules in routes and in pages.
