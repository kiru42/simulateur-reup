package sqlite

import (
	"path/filepath"
	"testing"
)

// Opening again applies nothing twice; a database from a newer version of
// the program is refused rather than damaged.
func TestMigrate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	for range 2 {
		conn, err := Open(t.Context(), path)
		if err != nil {
			t.Fatal(err)
		}
		conn.Close()
	}
	conn, err := Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.Exec("PRAGMA user_version = 9999"); err != nil {
		t.Fatal(err)
	}
	conn.Close()
	if conn, err := Open(t.Context(), path); err == nil {
		conn.Close()
		t.Fatal("a newer database was opened")
	}
}
