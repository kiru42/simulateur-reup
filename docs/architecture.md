# Architecture

One process, one binary, one SQLite file. The code is in layers whose
dependencies point inwards, checked by `internal/architecture_test.go`:

```
main.go ──> adapters (web, sqlite, auth, backup) ──> app ──> domain
```

The domain says what is valid, `app` says what users can do, and the adapters
connect both to HTTP and to the disk. `app` names what it needs as interfaces
in `ports.go`; `main.go` gives it the real ones, the tests may give others.

## A request

1. `web/server.go` runs the middlewares: log, panic recovery, security
   headers, CSRF, session.
2. The route's guard (`requireUser`, `guestOnly`, `limit`) lets it through.
3. The handler calls a use case with the signed-in user's id.
4. The use case checks the input with the domain and calls a store.
5. The handler renders the page, or only the part htmx asked for.

## Choices

- **SQLite, in WAL mode.** Nothing to run beside the app. Readers don't block
  the writer; writes queue for up to 10 s. It suits one server: to run
  several, write another adapter behind the same ports.
- **sqlc, not an ORM.** Queries are SQL, checked at generation, typed in Go.
- **Migrations are append-only**, run at start, each in a transaction, and
  counted by `PRAGMA user_version`. A database newer than the program is
  refused.
- **Sessions are a signed cookie**, with the user's session version in it.
  Bumping the version signs out every device. Signing out forgets the cookie
  on one device without revoking it.
- **CSRF is a double-submit cookie**, so it survives restarts.
- **Sign-in is limited** to ten attempts a minute per client, counted in
  memory. Behind a proxy set `TRUST_PROXY=true`, or every client shares the
  proxy's address and its limit.
- **Generated files are committed**, so `go build` needs Go alone. Node only
  builds the CSS.
- **Static files are in the binary**, their URLs versioned by a hash.
- **Backups** use `VACUUM INTO` once a day, in `DATA_DIR/backups`. They are on
  the same disk: copy them elsewhere too.

## Not included

Password reset and email checks (they need a mail provider), roles, file
uploads, translations, a job queue. Add them when the product needs them.

## In production

Serve it over HTTPS behind a reverse proxy, with `COOKIE_SECURE=true` and
`TRUST_PROXY=true`. Keep `SESSION_SECRET` between deployments: a new one signs
everybody out. Keep `DATA_DIR` on a persistent disk. `GET /healthz` answers
200 when the database does.
