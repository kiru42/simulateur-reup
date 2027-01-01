package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// config is what the environment sets; .env.example lists the variables.
type config struct {
	AppName       string
	Addr          string
	DataDir       string
	SessionSecret string
	CookieSecure  bool
	TrustProxy    bool
	BackupKeep    int
}

// readConfig reads the variables with getenv. A value it can't read is an
// error, never silently the default.
func readConfig(getenv func(string) string) (config, error) {
	var errs []error
	text := func(key, fallback string) string {
		if v := getenv(key); v != "" {
			return v
		}
		return fallback
	}
	boolean := func(key string, fallback bool) bool {
		v, err := strconv.ParseBool(text(key, strconv.FormatBool(fallback)))
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: expected true or false", key))
		}
		return v
	}
	number := func(key string, fallback int) int {
		v, err := strconv.Atoi(text(key, strconv.Itoa(fallback)))
		if err != nil || v < 0 {
			errs = append(errs, fmt.Errorf("%s: expected a number, 0 or more", key))
		}
		return v
	}
	c := config{
		AppName:       text("APP_NAME", "Simulateur Re-Up"),
		Addr:          text("ADDR", "127.0.0.1:8080"),
		DataDir:       text("DATA_DIR", "data"),
		SessionSecret: getenv("SESSION_SECRET"),
		CookieSecure:  boolean("COOKIE_SECURE", false),
		TrustProxy:    boolean("TRUST_PROXY", false),
		BackupKeep:    number("BACKUP_KEEP", 7),
	}
	return c, errors.Join(errs...)
}

// loadEnvFile sets the KEY=VALUE lines of path that the environment doesn't
// already set. A missing file is fine.
func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	for line := 1; scanner.Scan(); line++ {
		text := strings.TrimSpace(scanner.Text())
		if text == "" || strings.HasPrefix(text, "#") {
			continue
		}
		key, value, ok := strings.Cut(text, "=")
		if !ok {
			return fmt.Errorf("%s:%d: expected KEY=VALUE", path, line)
		}
		key, value = strings.TrimSpace(key), strings.Trim(strings.TrimSpace(value), `"'`)
		if _, set := os.LookupEnv(key); !set {
			if err := os.Setenv(key, value); err != nil {
				return fmt.Errorf("%s:%d: %w", path, line, err)
			}
		}
	}
	return scanner.Err()
}
