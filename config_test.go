package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadConfig(t *testing.T) {
	read := func(vars map[string]string) (config, error) {
		return readConfig(func(key string) string { return vars[key] })
	}
	c, err := read(nil)
	if err != nil || c.Addr != "127.0.0.1:8080" || c.CookieSecure || c.BackupKeep != 7 {
		t.Errorf("defaults: %+v, %v", c, err)
	}
	c, err = read(map[string]string{"COOKIE_SECURE": "true", "BACKUP_KEEP": "0"})
	if err != nil || !c.CookieSecure || c.BackupKeep != 0 {
		t.Errorf("set: %+v, %v", c, err)
	}
	for key, value := range map[string]string{"COOKIE_SECURE": "yes", "TRUST_PROXY": "on", "BACKUP_KEEP": "-1"} {
		if _, err := read(map[string]string{key: value}); err == nil {
			t.Errorf("%s=%s was accepted", key, value)
		}
	}
}

func TestLoadEnvFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".env.local")
	if err := loadEnvFile(path); err != nil {
		t.Errorf("a missing file: %v", err)
	}
	t.Setenv("STARTER_SET", "kept")
	t.Setenv("STARTER_NEW", "") // restored after the test
	os.Unsetenv("STARTER_NEW")
	if err := os.WriteFile(path, []byte("# comment\n\nSTARTER_SET=lost\nSTARTER_NEW = \"a=b\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := loadEnvFile(path); err != nil {
		t.Fatal(err)
	}
	if set, added := os.Getenv("STARTER_SET"), os.Getenv("STARTER_NEW"); set != "kept" || added != "a=b" {
		t.Errorf("got %q, %q", set, added)
	}
}
