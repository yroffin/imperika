# Spec: Access

- Nothing of the world is told to someone who is not signed in.
- Signing in goes through the OpenID provider. `ADMIN_EMAILS` observe, intervene and play; `PLAYER_EMAILS` play. Any other
  account is refused, and leaves no trace.
- The lists are checked on each request. A change applies at the next start of the server.
- A session lasts 30 days, renewed when a page opens.
- With `DEMO=1`, there is one account, an admin, with a password told at the start of the server and kept in
  `demo-password.txt` in the data folder.
