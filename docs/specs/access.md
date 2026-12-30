# Spec: Access

- Nothing of the world is told to someone who is not signed in.
- Signing in goes through the OpenID provider. `ADMIN_EMAILS` observe, intervene and play; `PLAYER_EMAILS` play. Any other
  account is refused, and leaves no trace.
- Playing is also setting the course: choosing the next planet, taking it back, leaving at once, changing the speed, preparing a jump or calling it off. It is also ordering works on the deck, choosing the recipe of a printer or having it study, choosing the goal of the study or taking it back, stopping a capsule or letting it go, and having one search a forgotten world. Those orders have a route of their
  own, which takes nothing else. The one of the admins does not take them: an admin sets the course from the game.
- Trying a draft is for those who play. It is neither an order nor a presence: it wakes nobody, and leaves no trace.
- The address of a player who set the course or the speed, asked for a jump, ordered works, chose a recipe, the study or its goal, stopped a capsule or let it go, or had a world searched, is only told to admins, in the journal. The players see what was found, not who asked.
- Of the technologies still to be found, the pages are only told the place in the graph, how many there are, and on which planets to search: neither their names, nor their ids, nor what they give. A material that players cannot know of yet, neither raw, nor aboard, nor taken or given by a recipe known, is not named either.
- The lists are checked on each request. A change applies at the next start of the server.
- A session lasts 30 days, renewed when a page opens.
- With `DEMO=1`, there is one account, an admin, with a password told at the start of the server and kept in
  `demo-password.txt` in the data folder.
- The admin UI of PocketBase (`/_/`) has accounts of its own, its superusers, which do not play. `make dev` makes one at each start, or gives it its password back: always the same, written in the `Makefile`. It is only
  in `dev_data/`, behind a server that only answers the machine it runs on.
