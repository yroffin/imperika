# ADR 0003: No secrets in versioned files

Status: accepted (2026-12-26)

## Context
Agents tend to hard-code values "to make it work". A committed secret stays in the history for good.

## Decision
- No credential in any tracked file. Secrets come from environment variables, `.env` locally (ignored by Git).
  `.env.example` lists every variable, with `CHANGE_ME` for what must be filled in.
- A missing required variable stops the server at startup with a message naming it.
- gitleaks runs before each commit and in the CI.

## If a secret is committed anyway
1. Revoke it and make a new one. This is the step that matters.
2. Replace the value with a variable.
3. Rewrite the history only if the repository was never shared.

## Consequences
- PocketBase also writes the OIDC secret in its database: the data folder and its backups are as sensitive as `.env`.
- The journal holds the email of the admins who intervened.
