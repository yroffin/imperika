# Change 0026: The tree of technologies

Goal: all that the ark can make and learn is described in one YAML file, as one graph, and learned little by little: some of it found on the forgotten worlds, the rest studied aboard with the cubes the printers make.
Specs: production.md, simulation.md, crew.md, display.md, access.md, admin.md. New ADR: the file of the technologies, what gives them and what they change; it amends ADR 0008 (the colours of the cubes come from the file) and the rule of AGENTS.md on texts (those of the file are not in i18n.ts), and completes ADR 0029 (a wanted state, for knowledge too), ADR 0032 (a printer that gives no cube) and the ADR of change 0025.
Written on top of change 0025, to be delivered first: its software are the found technologies of this graph, with the same ids, and what it does stays as it is, but for where its data are. Two parts, in this order, may be two commits: the graph and the study (1 to 10), then the panel (11 to 15).

A **technology** is known or not, by the whole ark, for good. A **link** goes from a technology to one that builds on it: the first is a **need** of the second.

Acceptance criteria:

The graph:
1. All of it is in one file, `config/technologies.yaml`, given with this change: copy it as it is. It has four parts: `materials`, `recipes`, `technologies`, each with its French name and description, and `graph`, which tells for each technology what it builds on. Changing a name, a duration, a number of
   trials, a link, or adding a recipe or a technology is only a change of this file: no code, no page. A test adds a material, a recipe and a technology to a copy of it, and makes, studies and sees them.
2. The file is in the binary: `.dockerignore`, which leaves out all it does not name, lets `config/` in. `TECHNOLOGIES_FILE`, when set, names another one to read instead, such as one of a ConfigMap. It is read once, when the server starts: a change applies at the next start. `infrastructure` reads it, with `gopkg.in/yaml.v3`, which PocketBase already brings; `domain` gets plain values, in the order of the file, and
   knows nothing of YAML. The recipes, the materials and the words of change 0025 move from the code, i18n.ts and theme.css to the file: the types of the pages no longer list the materials nor the recipes. What each planet holds stays in the code. The sandbox lives by the same file.
3. A file with a mistake stops the start, and says which, with the line. Refused: an unknown field; a colour that is not one; an id twice, or that is not known; a loop in the graph, with the technologies in it; a recipe or a study with no input or more than four; a time or a number under 1, or more than 60 for `capsule_way_minutes`; a recipe that no technology gives, or that two do; a technology whose study needs a material that cannot be made or gathered
   once its needs are known, and theirs; a world that is not there, or with two software; a material that a planet holds and that is not in the file. So is a file without an id that the saved world still uses, wherever it is. The journal shows the id of what the file no longer names.
   Trials already made that reach a number made smaller are enough: the technology is known at the next tick of its study. A cube being made when the server stops is ended by the recipe of the new file.
4. What a technology may change is a list closed in the code, since a rule reads each: `wall_make_minutes`, `wall_away_minutes`, `capsule_cubes`, `capsule_way_minutes`, `recipe_speed_percent`, `jump_rest_hours`. The file gives their values. When several known ones change the same, the last of the file wins. A time that does not fall on a whole minute goes up to the next. The first file has five recipes and eleven technologies: steel,
   known from the start, the four software of change 0025, and six to study:

| Technology | Needs | One trial takes | Trials | Changes |
|---|---|---|---|---|
| Tools | steel | steel, coal | 16 | a wall, a door or a cell of a thing: made in 20 min aboard instead of 30, taken away in 10 instead of 15 |
| Large hold | tools | steel, copper ore | 16 | a capsule brings 24 cubes instead of 16, loaded in the same 2 hours |
| Fast printing | plastic, electric motor | plastic, electric motor | 24 | recipes last a third less: 20, 30 and 40 min instead of 30, 45 and 60 |
| Electric capsules | large hold, lithium battery | lithium battery, steel | 24 | a capsule goes in 30 min and comes back in 30, instead of 1 h each |
| Quick recharge | electric motor, lithium battery | lithium battery, electric motor | 24 | the engines rest 6 h after a jump instead of 12 |
| Power works | tools, cordless drill | cordless drill, steel | 16 | the works of the tools again: made in 10 min, taken away in 5 |

5. For a found one, the needs only tell what it builds on: its software is known as soon as it is aboard, whatever else is. A studied one is only studied once all its needs are known, and theirs, down to the foot of the graph: a drill whose software came first, without the one for motors, cannot be made, and nothing is to wait for it.
6. What is under way when a technology becomes known ends as it began: a cube being made, a work, a trip of a capsule, for cubes or for a software, which keeps its hold and the time of its way, a rest of the engines. The next ones follow the new number. A capsule called back is still back in 1 hour at most.

The study:
7. Players choose a **goal**, by an `Order`: any studied technology not known yet, even far in the graph. The ark works towards it by itself: of the goal and all that is missing below it, it studies the first of the file that may be studied, until the goal is known. There is one goal for all, or none; the last order wins, and it stays when the players leave.
   An order for a found, a known or an unknown technology does nothing. The ark never chooses a goal alone. Once the goal is known, there is none.
8. A printer can study instead of following a recipe: it is one more choice in its panel, "Étude", with an order like a recipe. It makes trials of what is being studied. A trial takes one cube of each material, brought by the robots as for a recipe, lasts 30 minutes aboard, 30 seconds of real time, always, and gives no
   cube: those it took are used up. Several printers may study at once: each trial counts for the one same study, and none begins beyond the number needed.
9. The trials made are kept for each technology: with another goal, or none, nothing is lost, and the study goes on later from there. A trial counts for the technology it was begun for. When what is studied changes, what is at the inputs and no longer wanted goes back to the stock, as for another recipe.
   A printer that studies waits without a goal, or when all that is left waits for a software still to be found, and says which of the two. It goes on by itself once it can.
10. Only a recipe, a capsule that comes back and now a trial change how many cubes there are: the test that counts them over a year has studies too. It goes on under the Vigil, on the way, during a jump and in the ticks caught up. Events: a goal chosen or taken back, with the player; a technology studied, once known. The ones of the printers
   (begins, stopped) also tell a study, and stopped its new reason, a software to be found. A new migration.

On the screen:
11. "Technologies", in the panel at the top, or the letter G, opens a panel, in place of any other, with the technologies by columns: none is left of one of its needs. Its place comes from the graph alone. It is simple on purpose: change 0027 adds the screen in 3D, and this one stays for small screens, the keyboard and who cannot see the 3D.
12. The rows tell apart, not by the colour alone: known, being studied, within reach (to study, and it may be now, as in 5), not yet. One begun shows its trials out of those needed, also when it waits. A found one that is not known is there as "Logiciel inconnu", with "À trouver sur un monde oublié", and without what it gives.
13. Choosing one tells its description, what it changes, with the numbers before and after, its recipe with its role, its needs, what a trial takes and how many are left ("matière inconnue" for one that is neither raw, nor taken or given by a recipe known), and "En faire l’objectif" or "Abandonner l’objectif". When a software is missing on the way to the goal, a line says so:
    "Il manque un logiciel, à trouver sur un monde oublié". When no printer studies, another says so.
14. The server sends the names, the descriptions, the colours, the graph and the state of each technology, what is studied, the trials, and why it waits: the page computes none of it. Of what is not found, only its place in the graph is sent: neither its name nor its id. The names go in the welcome, then in the news only when something is learned. The number of cubes of a capsule, a constant of the pages today, is sent with each capsule. The page of the observer shows the same, without the choice.
15. When a technology is studied, all the players there see a message: its name and what it changes. The found ones keep the message of change 0025. The panel of a printer shows "Étude", what it is trying and the trials; those of a printer, of a capsule and of the course show the new times.

An older world knows the technologies whose software it has, and has no goal (format 14). Its stock is now kept by the id of each material, not by its rank: the order of the file may change. The journal notes when a server starts with another file than the one before: the same seed, presences, orders and files give the same world. Without a goal, a world lives exactly as before: the digest of a year does not change. A tick stays under 0.1 ms with 10 printers, 5 of them studying, and 10 capsules of 24 cubes: it is close to that
limit (ADR 0034), so measure it first. No name is looked for in a tick: ids become ranks when the file is read. The time per image does not grow.

Out of scope: the screen in 3D (change 0027), reading the file again without a new start, editing it from the game, what planets hold in the file, a room or a machine only for the study, a trade of the humans who study, a study that fails, more than one goal or a queue of them, choosing between two technologies that exclude each other, losing one, drones, several floors, the air aboard: each may bring its own technologies to the graph, in its own change.
