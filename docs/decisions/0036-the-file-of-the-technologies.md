# ADR 0036: The file of the technologies

Status: accepted (2026-12-29). Amends ADR 0008 (the colours of the cubes come from a file of the server) and ADR 0035 (the tables of materials and recipes leave the code; what is known is a technology, not a recipe). Completes ADR 0029
(a wanted state, for knowledge too) and ADR 0032 (a printer that gives no cube).

## Context
Materials and recipes were tables in the code, their names in the page and their colours in the theme: one more recipe touched all of them. The ark now also studies, along a graph that will grow and be balanced often. That must not need a
developer, nor put at risk a world that is already played.

## Decision
- All of it is in one YAML file, `config/technologies.yaml`, embedded in the binary. `TECHNOLOGIES_FILE` names another one, such as one of a ConfigMap. It is read once, at the start.
- `infrastructure/technologies` reads it, with `gopkg.in/yaml.v3`, and refuses an unknown field. `domain` checks all the rest, since what makes a file right is a rule. It tells where a mistake is by the path that leads to it, and the reader finds the line.
- The domain gets a `Lore`, which never changes while the server runs. There, a material, a recipe and a technology are ranks in the order of the file: no name is looked for in a tick.
- The world is saved with ids, never ranks, and so are the events: the order of the file may change. A file without an id that the saved world uses stops the start, rather than lose a cube. The journal, which is only read, shows the id of what is no longer there.
- The file gives the values, the code the rules. What a technology may change is a list closed in the code, six numbers, since a rule reads each. The number in force is found from what is known, and is not saved.
- What planets hold stays in the code, with the systems. On which of them each software was left is in the file.
- What is under way ends as it began: a cube and a work keep the tick when they end, and a trip its way and its hold, which are saved with it.
- Players give a goal, `World.Goal`, and not a list of studies. What is studied is found again from the goal and from what is known: the first of the file, on the way to the goal, whose needs are all known. It is the principle of ADR 0029, and there is no list to mend.
- The trials made are kept by technology. A trial counts for the one it was begun for, so changing the goal loses nothing.
- A printer that studies is a printer whose inputs want something else. Robots, inputs and emptying follow ADR 0032, unchanged. A trial gives no cube: with a recipe and a capsule that comes back, it is the third thing that changes how many there are.
- `Goal` and `Studies` are only written by orders, but for the goal once it is reached. The ark never chooses.
- The same world needs the same file. The world keeps the first 12 signs of its SHA-256, and the journal notes when the server starts with another one.
- The server sends the names, the colours, the columns, the state of each technology and the numbers before and after. The page only writes the words around them.
- Of a software still to be found, only its place in the graph is sent. A material that players cannot know of yet is sent as null, or the trials that need it would give it away. The words left on the forgotten worlds, which were in the code of the page, are now only sent once found.
- Format 14, with a migration for the journal. An older world knows the technologies whose software it has, and has no goal. Its trips under way keep the numbers there were.

## Consequences
- A material, a recipe or a technology is added without code nor page: a test does it on a copy of the file, and makes, studies and sees them. A new number to change is still a change of the code: a rule, a line in `ChangedNumbers`, and its words in the page.
- An id is for ever once it was played.
- Texts in French and colours are now in a file read by the server, which the tests of `i18n.ts` and `theme.css` do not look at. A material that the page has no finish for has a plain one.
- Without a goal, a world lives as before: the digest of a year does not change.
- A tick with 10 printers on recipes and 10 capsules takes 0.063 to 0.065 ms, for 0.090 to 0.092 written in ADR 0035. With 5 of the printers that study without end, all the other technologies known and capsules of 24 cubes, it takes 0.088 to 0.095 ms, for a limit of 0.1.
  The room came from the paths: the search for the nearest free place stops at the first one, and a step of the spreading is written for grids of our width.
- An image takes as long as before, on a GTX 1060 at 1400 by 850 pixels, with 10 capsules: 0.567 ms with 24 cubes each on their cradles for 0.575 with 16 before, and 0.570 for 0.559 in flight, which is within what two runs differ by. No draw call is added.
- Rejected: reading the file again while the server runs, which would change the rules in the middle of a tick caught up; saving ranks, which a line moved in the file would mix up; skipping what the file no longer has, which would lose cubes in silence; a small language of effects in the file, which would put
  rules where no test sees them; a queue of studies, to be mended each time something is learned; sending the hidden names with a mark, which anybody could read.
