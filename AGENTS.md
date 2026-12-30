# Rules

This file is the single source of rules for every coding agent (Claude Code, opencode,
Copilot...). CLAUDE.md only imports it.

## Before coding
- Read the docs/specs/ files of the domain concerned and the current file in docs/changes/.
- If a request contradicts a spec or an ADR, say so and wait for my answer.
- Ask your questions before implementing if an acceptance criterion is ambiguous.
- docs/vision.md tells where the game goes. It is not a request: never build ahead from it.

## While coding
- Only do what the current change asks for, nothing more.
- Every acceptance criterion gives at least one test.
- Tests, quick while coding, complete at the end:
  - after each edit, only those of the code touched: `go test -run 'TestName' ./internal/domain`;
  - after each step, the domain without its long simulations: `go test -skip 'AYear|AnyTarget' ./internal/domain`;
  - a rule changed that a long simulation checks: run that one, once, with `GOGC=800` and `-run`.
- A new long simulation has `AYear` or `AnyTarget` in its name, so that `-skip` leaves it out, and calls `t.Parallel()`.
- Never remove, lighten or skip a test in the code to save time.

## After coding
- Update docs/specs/ to reflect the actual behaviour, together with the code, so both
  land in the same commit.
- Specs describe what the game does, not its history nor its future.
- New technical decision -> new ADR in docs/decisions/.
- Version (ADR 0006): `VERSION` holds MAJOR.MINOR, the patch counts the commits by itself. Judge
  the impact of the change, edit `VERSION` in the same commit if needed, and tell me the choice
  and why. The highest that applies:
  - major: the saved world can no longer be read, or a feature is removed (from 1.0 on; before, minor);
  - minor: the player can do or see something new;
  - otherwise leave `VERSION` alone.
- Run `make check` whole, once all is done. If it fails, fix, run the failed test alone, then `make check` again.
  Do not hand work back until it passes.
- A change on screen: tell me what to look at and how to get there. Tests do not see an ugly game.

## Git
- Never commit, push, create or switch branches, open a PR, or rewrite history: I do
  it. Leave changes in the working tree and tell me what is ready to commit.
- When you tell me what is ready to commit, always add a proposed commit message in a
  code block, ready to paste:
  - Conventional Commits with a gitmoji: `<type>(<scope>): :<gitmoji>: <summary>`
    (e.g. `feat(crew): :sparkles: ...`, `fix(render): :bug: ...`,
    `docs(specs): :memo: ...`); summary in English, imperative, lowercase, no period.
  - Body: one line naming the change (`Change 0002.`) and what it brings, then one
    bullet per notable point (domain, application, infrastructure, web, ADR, specs, tests).
  - End with the attribution trailer the agent is configured to add, if any.
  - Remind me to delete the file in docs/changes/ before committing.
- Read-only git commands (status, diff, log) are fine.

## Game rules
- Code, identifiers, comments and docs are in English. Texts on screen are in French, all of
  them in web/src/i18n.ts, but for those of `config/technologies.yaml` (ADR 0036) and `config/systems.yaml` (ADR 0038).
- What the ark can make and learn is only in `config/technologies.yaml`: a material, a recipe, a technology, a duration or a name is
  changed there, never in the code. An id never changes: saved worlds use it. A number that technologies may change is a rule: it is in `domain` (lore.go).
- Where it can go is only in `config/systems.yaml` (ADR 0038): a star, a planet, what is gathered there or how it looks is changed there, never in the code. After a new
  system, or a change of `sky` or of `star.parsecs`: `node assets/sky/make.mjs`, or `make check` fails.
- `version`, in both files, is their shape, not their content: raise it only when a field changes its meaning or goes away.
- The world is the only truth, and it lives on the server, watched or not (ADR 0001). The page shows
  it and computes no rule, not even "to go faster": what it needs, the server sends ready to show.
- While `World.Vigil.Guards` is true, nobody dies nor is hurt, and nothing aboard is broken or lost for good
  (ADR 0010). Every rule that harms asks it first, and has a test for it.
- What happens leaves an event in the journal, with its cause (ADR 0012). A rule without event is a rule
  nobody can understand afterwards. A move or a slow change is not an event: a decision is.
- An admin observes without being present, and intervenes only through an `Order`, signed, in the journal.
  An order goes through the rules like the rest: it never writes in the world directly.
- About twelve humans with a name, and robots without (ADR 0007).
- Imperika has its own names, ships, enemies and story. Never take those of a series, a film or
  another game, even as a placeholder.
- The game calls no AI and no model API.

## Stack and conventions
- One Go binary: PocketBase used as a library (storage, accounts, admin UI), our routes under /api/imperika,
  the built React app embedded, the world in memory.
- Layers under internal/ (ADR 0002), checked by internal/architecture:
  - `domain/`: the world, its rules, ports. Standard library only, no I/O, no clock, no lots. Materials, recipes, technologies, systems and planets are ranks
    there (`Lore`): no id is looked for in a tick.
  - `application/`: the living world (pace, catching up, presence), the sandbox, what the pages receive.
    Imports `domain` only. Tested with the in-memory store of living_world_test.go.
  - `infrastructure/`: `heart` (beats and saves), `httpapi` (routes, standard library only), `pocketbase`
    (storage, sign-in, host of the routes), `contract` (TypeScript types), `technologies` and `systems` (each reads its file of `config/`, by `files`), `lock`, `settings`.
  - `main.go`: composition root, the only place that builds adapters.
- Time is in ticks: 1 tick = 1 minute aboard = 1 real second (ADR 0004). No pause, no speed.
- All is on cubes of 50 cm, the `Cell` (ADR 0016): walls, doors, rooms, people, robots, things. A tile, 4 cells or 2 m,
  is only a measure, and the unit of the 3D view. x along the ship, z across. Height only exists in the 3D view.
- `Step` returns a new world: never write in the slices of the one given (`slices.Clone` first).
- Chance is drawn with `Draw`, and its state goes back into the world.
- A `World` that changes shape: raise `format` in pocketbase/store.go and convert the saved one, with a test. Ranks are saved as ids (state.go).
  The world of the players is never thrown away.
- A type sent to the pages changes: `make contract`. contract.ts is never edited by hand.
- News only hold what may have changed; the rest is in the welcome.
- Collections: world (one record, a copy of the memory), journal. Their API rules stay nil.
- A released migration is never edited: a schema change is a new file in migrations/.
- web/: React, TypeScript strict, Three.js in `render/`, which does not know React. No text outside i18n.ts, no
  colour outside theme.css, 3D included (ADR 0008), but for the names and the colours that the server sends from the files of `config/` (ADR 0036, ADR 0038).

### Performance
- A tick stays under 0.1 ms with everyone aboard: after a week stopped, the server lives 604 800 of them before it
  starts, and the sandbox lives a year in 525 600.
- Nothing is allocated per image in `render`. What repeats is an `InstancedMesh`: one mesh per tile, robot or
  person is refused. What leaves the scene is disposed of.
- A material that shines goes through ADR 0017: how each part shines is in its points, with its cost measured.
- Only people are imported models (ADR 0021), made by `assets/crew/`, never by hand. Every work used is in `CREDITS.md`, under CC0 or
  CC-BY. The only exception is the folder `web/src/render/skies/`, made by `assets/sky/`, under CC BY-SA:
  nothing else may be there (ADR 0022, ADR 0038). The time per image is close to its limit of 2 ms: measure it before adding to it.
- A path is computed when its destination or the deck changes, or when someone is in the way, never at each tick.

### Secrets (ADR 0003)
- Never write a password, key, token or connection string with credentials in a
  file, even for a test or an example. The only exception is the superuser of `make dev` (ADR 0030).
- Use an environment variable and add its name to .env.example with the value CHANGE_ME.
- Never bypass the gitleaks pre-commit hook. A false positive goes into the allowlist of
  `.gitleaks.toml`, never a whole file.

## Known pitfalls
- PocketBase left GitHub in October 2026. The module is `ganigeorgiev.com/pocketbase/pocketbase`.
  `github.com/pocketbase/pocketbase` is frozen at v0.40.6: never import it.
- PocketBase is in 0.x: a minor version may break us. Updating it is a change of its own. Check the installed
  API (`go doc ganigeorgiev.com/pocketbase/pocketbase/core App`), do not rely on memory.
- Changing the world in the admin UI (/_/) does nothing while the server runs: the next save writes over it.
- A route of ours names its method (GET, POST): one for any method clashes with the one of the pages.
- Go changes the order of a map at each loop: in the domain, it would give two lives to the same world. The
  architecture test refuses it.
- PocketBase closes an answer after 5 minutes: the live stream renews its deadline at each message.
- `go run` turns PocketBase's dev mode on and prints every SQL query: use `make`.
- web/dist/ must exist for Go to compile: it holds a .gitkeep, and the build puts it back.
- Three.js changes at each release, and your memory mixes many of them. Check the installed version
  (web/node_modules/@types/three). three and @types/three go together.
- The camera follows `Framing` (render/framing.ts), and is only placed by `aim`: moving it elsewhere is undone at the
  next image. Do not use `lookAt`: it fails from straight above.
- After `setMatrixAt` or `setColorAt` on a mesh already shown, set `needsUpdate`, or nothing moves.
  An `InstancedMesh` that moves needs `computeBoundingSphere()`, or it vanishes at the edges.
- One server per world: a second one stops at its start. In Kubernetes, one replica, strategy `Recreate`.
