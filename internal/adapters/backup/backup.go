// Package backup copies the SQLite database, consistently and without
// stopping the app, with VACUUM INTO: once a day, keeping the latest ones.
package backup

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

const (
	prefix = "app-"
	suffix = ".db"
	// Every is how often a backup is made; Run checks hourly whether it's due.
	Every = 24 * time.Hour
)

type Backups struct {
	DB     *sql.DB
	Folder string
	Keep   int // backups kept, the oldest deleted first; at least 1
	Log    *slog.Logger

	mu sync.Mutex
}

// File is one backup.
type File struct {
	Name string
	Size int64
	Time time.Time
}

// Run makes a backup when the latest is older than Every, until ctx ends.
func (b *Backups) Run(ctx context.Context) {
	tick := time.NewTicker(time.Hour)
	defer tick.Stop()
	for {
		if err := b.makeIfDue(ctx); err != nil && ctx.Err() == nil {
			b.Log.Error("backup", "err", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

func (b *Backups) makeIfDue(ctx context.Context) error {
	files, err := b.List()
	if err != nil {
		return err
	}
	if len(files) > 0 && time.Since(files[0].Time) < Every {
		return nil
	}
	_, err = b.Make(ctx)
	return err
}

// Make backs the database up now, then deletes the backups beyond Keep.
func (b *Backups) Make(ctx context.Context) (File, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := os.MkdirAll(b.Folder, 0o700); err != nil {
		return File{}, err
	}
	now := time.Now()
	name := prefix + now.Format("20060102-150405") + suffix
	part := filepath.Join(b.Folder, name+".part")
	os.Remove(part) // a previous attempt cut short
	// VACUUM INTO writes a compact, consistent copy while others keep
	// reading and writing; renamed only once complete.
	if _, err := b.DB.ExecContext(ctx, "VACUUM INTO ?", part); err != nil {
		os.Remove(part)
		return File{}, fmt.Errorf("vacuum into: %w", err)
	}
	// It holds the password hashes: readable by the app's user alone.
	if err := os.Chmod(part, 0o600); err != nil {
		os.Remove(part)
		return File{}, err
	}
	final := filepath.Join(b.Folder, name)
	if err := os.Rename(part, final); err != nil {
		return File{}, err
	}
	info, err := os.Stat(final)
	if err != nil {
		return File{}, err
	}
	b.Log.Info("backup made", "file", final, "bytes", info.Size())
	return File{Name: name, Size: info.Size(), Time: now}, b.prune()
}

// List returns the backups, newest first.
func (b *Backups) List() ([]File, error) {
	entries, err := os.ReadDir(b.Folder)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var files []File
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
			continue
		}
		t, err := time.ParseInLocation("20060102-150405", strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix), time.Local)
		if err != nil {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, File{Name: name, Size: info.Size(), Time: t})
	}
	slices.SortFunc(files, func(a, b File) int { return b.Time.Compare(a.Time) })
	return files, nil
}

func (b *Backups) prune() error {
	files, err := b.List()
	if err != nil {
		return err
	}
	for _, f := range files[min(max(b.Keep, 1), len(files)):] {
		if err := os.Remove(filepath.Join(b.Folder, f.Name)); err != nil {
			return err
		}
		b.Log.Info("backup deleted", "file", f.Name)
	}
	return nil
}
