package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateDB(t *testing.T) {
	dir := t.TempDir()
	c := &Config{DataDir: dir}
	for _, f := range []string{"akanban.db", "akanban.db-wal"} {
		os.WriteFile(filepath.Join(dir, f), []byte(f), 0o644)
	}
	if moved, err := c.MigrateDB(); err != nil || !moved {
		t.Fatalf("moved=%v err=%v", moved, err)
	}
	for _, f := range []string{"nabakan.db", "nabakan.db-wal"} {
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Fatal(err)
		}
	}
	// A second start changes nothing, even if an old file reappears.
	os.WriteFile(filepath.Join(dir, "akanban.db"), []byte("x"), 0o644)
	if moved, _ := c.MigrateDB(); moved {
		t.Fatal("renamed over an existing nabakan.db")
	}
}

func TestEnvFallback(t *testing.T) {
	t.Setenv("AKANBAN_ADDR", ":9000")
	if got := env("NABAKAN_ADDR", ":8080"); got != ":9000" {
		t.Fatalf("old variable ignored: %q", got)
	}
	t.Setenv("NABAKAN_ADDR", ":9100")
	if got := env("NABAKAN_ADDR", ":8080"); got != ":9100" {
		t.Fatalf("new variable should win: %q", got)
	}
}
