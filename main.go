// The server. It reads the configuration and wires the layers together: the
// adapters (SQLite, auth, backups, Fiber) to the app's use cases, which work
// on the domain.
package main

import (
	"context"
	"errors"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"sync"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/kiru42/simulateur-reup/internal/adapters/auth"
	"github.com/kiru42/simulateur-reup/internal/adapters/backup"
	"github.com/kiru42/simulateur-reup/internal/adapters/sqlite"
	"github.com/kiru42/simulateur-reup/internal/adapters/web"
	"github.com/kiru42/simulateur-reup/internal/app"
)

func main() {
	log := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(log); err != nil {
		log.Error("fatal", "err", err)
		os.Exit(1)
	}
}

func run(log *slog.Logger) error {
	if err := loadEnvFile(".env.local"); err != nil {
		return err
	}
	cfg, err := readConfig(os.Getenv)
	if err != nil {
		return err
	}
	signer, err := auth.NewSigner(cfg.SessionSecret)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(cfg.DataDir, 0o700); err != nil {
		return err
	}
	conn, err := sqlite.Open(ctx, filepath.Join(cfg.DataDir, "app.db"))
	if err != nil {
		return err
	}
	defer conn.Close()

	server := &web.Server{
		App: app.New(app.Deps{
			Users: &sqlite.Users{DB: conn}, Scenarios: &sqlite.Scenarios{DB: conn}, Passwords: auth.Bcrypt{},
		}),
		Signer: signer, Log: log, AppName: cfg.AppName,
		Secure: cfg.CookieSecure, TrustProxy: cfg.TrustProxy, Ready: conn.PingContext,
	}

	// Background work: each loop ends with ctx, and is waited for below.
	var wg sync.WaitGroup
	if cfg.BackupKeep > 0 {
		backups := &backup.Backups{DB: conn, Folder: filepath.Join(cfg.DataDir, "backups"), Keep: cfg.BackupKeep, Log: log}
		wg.Go(func() { backups.Run(ctx) })
	}

	log.Info("listening", "url", "http://"+cfg.Addr)
	err = server.Fiber().Listen(cfg.Addr, fiber.ListenConfig{
		DisableStartupMessage: true,
		GracefulContext:       ctx,
		ShutdownTimeout:       10 * time.Second,
	})
	stop() // the server is down: stop the background work too
	wg.Wait()
	if err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}
