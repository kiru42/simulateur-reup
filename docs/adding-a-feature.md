# Adding a feature

The `scenarios` feature shows every step. For a feature called notes, work from
the inside out:

1. **Domain**: `internal/domain/note.go`. The struct, its limits, and a
   function that cleans and checks what users type. Test it.
2. **Migration**: `internal/adapters/sqlite/migrations/0002_notes.sql`, the
   next free number. `STRICT` table, `user_id` with `ON DELETE CASCADE`, an
   index for the list.
3. **Queries**: `internal/adapters/sqlite/queries/notes.sql`, each with
   `user_id` in its `WHERE`. Run `make generate`.
4. **Port**: a `NoteStore` interface in `internal/app/ports.go`.
5. **Store**: `internal/adapters/sqlite/notes.go`, which turns rows into
   domain structs, "no rows" into `domain.ErrNotFound`. Add it to the list of
   `var _ app.… =` in `db.go`.
6. **Use cases**: a `NoteService` in `internal/app/notes.go`, added to `Deps`,
   `App` and `New` in `app.go`, and to `main.go`. Test it in `app_test.go`,
   with a second user who must not reach the first one's notes.
7. **Views**: `internal/adapters/web/notes.templ`. Make a component of each
   part htmx replaces, and build the page from them.
8. **Handlers and routes**: `internal/adapters/web/notes.go`, and the routes in
   `server.go`, each with `s.requireUser`. Add a link in `layout.templ`.
9. **Finish**: `make generate`, `make fmt`, `make check`, then try it in the
   browser.
