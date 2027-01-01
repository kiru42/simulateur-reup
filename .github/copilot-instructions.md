Read [AGENTS.md](../AGENTS.md) at the root of the repository first: it holds all the instructions of this project (commands, architecture, rules).

The essentials, if you can't open it:

- Go, Fiber v3, templ, htmx 2, SQLite through sqlc, Tailwind CSS 4.
- Dependencies point inwards: `internal/domain` imports the standard library only, `internal/app` imports `domain` only.
- Never edit generated files (`*_templ.go`, `sqlite/gen/`, `static/app.css`): change the source and run `make generate`.
- Never change a committed migration: add a new one.
- Every query on a user's data filters on `user_id`.
- `make check` must pass.
