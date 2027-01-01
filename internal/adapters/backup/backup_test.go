package backup

import (
	"database/sql"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

func TestMakeAndPrune(t *testing.T) {
	dir := t.TempDir()
	conn, err := sql.Open("sqlite", filepath.Join(dir, "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Exec("CREATE TABLE t (v TEXT); INSERT INTO t VALUES ('kept')"); err != nil {
		t.Fatal(err)
	}
	b := &Backups{DB: conn, Folder: filepath.Join(dir, "backups"), Keep: 2, Log: slog.New(slog.NewTextHandler(io.Discard, nil))}
	// Two older backups already there; the new one makes three, one too many.
	os.MkdirAll(b.Folder, 0o700)
	for _, ts := range []string{"20200101-000000", "20200102-000000"} {
		os.WriteFile(filepath.Join(b.Folder, prefix+ts+suffix), nil, 0o600)
	}
	f, err := b.Make(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	files, err := b.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 2 || files[0].Name != f.Name || files[1].Name != prefix+"20200102-000000"+suffix {
		t.Fatalf("got %+v", files)
	}
	copy, err := sql.Open("sqlite", filepath.Join(b.Folder, f.Name))
	if err != nil {
		t.Fatal(err)
	}
	defer copy.Close()
	var v string
	if err := copy.QueryRow("SELECT v FROM t").Scan(&v); err != nil || v != "kept" {
		t.Fatalf("backup content: %q %v", v, err)
	}
	if err := b.makeIfDue(t.Context()); err != nil {
		t.Fatal(err)
	}
	if again, _ := b.List(); len(again) != 2 || again[0].Name != f.Name || time.Since(again[0].Time) > time.Minute {
		t.Fatalf("a fresh backup must not be redone: %+v", again)
	}
}
