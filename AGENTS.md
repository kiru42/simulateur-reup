# Instructions for coding agents

A simulator of Altaroc's Re-Up programme (private equity: the same amount
committed to a new vintage every year, paid more and more by the distributions
of the older ones). The pages are in French, the code and its docs in English.
The calculation is `internal/domain/plan.go` and `simulation.go`;
`TestSimulateMatchesAltaroc` holds it to the published figures. In the code and
on the page, keep what Altaroc publishes apart from what this app supposes.

A server-rendered web app in Go: Fiber v3 (HTTP), templ (views), htmx 2
(partial updates), SQLite (data, through sqlc), Tailwind CSS 4. It builds to
one binary with no CGO. `scenarios` is the feature to copy the shape of.

This file is the single source of instructions. `CLAUDE.md`,
`.github/copilot-instructions.md` and `.gemini/settings.json` only point here:
edit this file, not those.

## Commands

| Command | Use |
| --- | --- |
| `make setup` | Once: installs the CSS tools, creates `.env.local` |
| `make dev` | Runs the app on http://127.0.0.1:8080 and restarts it on changes. It doesn't end: run it in the background |
| `make generate` | After any change to a `.templ`, `.sql`, `assets/` or a new Tailwind class |
| `make fmt` | Formats Go and templ |
| `make check` | Format, vet, staticcheck, tests: must pass before you say you're done |
| `go test ./internal/app -run TestScenarios` | One test |

## Where things go

Dependencies point inwards; `internal/architecture_test.go` fails otherwise.

| Path | Holds | May import |
| --- | --- | --- |
| `internal/domain` | Entities, validation, pure rules | standard library |
| `internal/app` | Use cases, and the interfaces they need (`ports.go`) | `domain` |
| `internal/adapters/sqlite` | Migrations, queries, stores | `app`, `domain` |
| `internal/adapters/web` | Handlers, templ views, static files | everything but `main` |
| `internal/adapters/auth`, `backup` | Cookie signing and bcrypt, daily backups | `app`, `domain` |
| `main.go`, `config.go` | Wiring, environment variables | everything |

To add a feature, follow [docs/adding-a-feature.md](docs/adding-a-feature.md).
For the reasons behind the choices, read
[docs/architecture.md](docs/architecture.md).

## Rules

**Generated files.** Never edit `*_templ.go`, `internal/adapters/sqlite/gen/`,
`static/app.css` or `static/htmx.min.js`. Change the source, run
`make generate`, and commit both: the CI compares them.

**Database.**
- Never change a migration that was committed: add the next
  `migrations/NNNN_name.sql`.
- Every query on a user's data filters on `user_id`. Someone else's row is
  `domain.ErrNotFound`, never "forbidden".
- In one query use either `?` or `sqlc.arg(...)`, never both, and put
  `sqlc.slice` last. sqlc binds the wrong values otherwise, silently.
- Times are Unix seconds. The use cases take the time from `now`, not from SQL.

**Web.**
- Handlers read the request, call one use case and render. No rule, no SQL.
- Put `s.requireUser` on every route that isn't public, in `server.go`.
- A form error is a `domain.FieldErrors`, answered with a 422 and the form
  again. Any other error is returned: `handleError` logs it and answers.
- Render a part for `wantsPart(c)` and the page otherwise. Navigate with
  `redirect(c, url)`, which also works for htmx.
- A form with an `action` carries the hidden `_csrf` field. htmx requests send
  the token by themselves.
- The content security policy forbids inline scripts, inline styles, `hx-on`
  and other sites' files. Use Tailwind classes and `static/app.js`.
- Strings read from `fiber.Ctx` are reused after the handler returns: use
  `strings.Clone` before giving one to a goroutine or keeping it.
- Every input has a label, every icon-only or repeated button an `aria-label`.

**Security.** No secret in a versioned file: they go in `.env.local`. Never log
a password, a cookie, a token or a request body. Never use `templ.Raw` on
something a user typed.

**Dependencies.** Prefer the standard library. Ask before adding one, and say
why. No CGO, no JavaScript framework.

**Tests.** Test rules in `domain`, use cases in `app` on a real SQLite file,
and routes in `web/web_test.go`. A new feature tests at least: it works, a
wrong input is refused, another user can't reach it. A bug fix starts with a
test that fails.

**Style.** Small functions, early returns, errors wrapped with `%w`. Comments
say why, not what. No abstraction before its second use.

## Done means

1. `make generate` leaves no unexpected change, and `make check` passes.
2. You ran the page and saw it work, if you changed one.
3. The docs and `.env.example` match the code.
