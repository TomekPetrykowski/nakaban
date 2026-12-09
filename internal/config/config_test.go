package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateDB(t *testing.T) {
	for _, old := range oldNames {
		t.Run(old, func(t *testing.T) {
			dir := t.TempDir()
			c := &Config{DataDir: dir}
			for _, f := range []string{old + ".db", old + ".db-wal"} {
				os.WriteFile(filepath.Join(dir, f), []byte(f), 0o644)
			}
			if moved, err := c.MigrateDB(); err != nil || !moved {
				t.Fatalf("moved=%v err=%v", moved, err)
			}
			for _, f := range []string{"nakaban.db", "nakaban.db-wal"} {
				if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
					t.Fatal(err)
				}
			}
			// A second start changes nothing, even if an old file reappears.
			os.WriteFile(filepath.Join(dir, old+".db"), []byte("x"), 0o644)
			if moved, _ := c.MigrateDB(); moved {
				t.Fatal("renamed over an existing nakaban.db")
			}
		})
	}
}

func TestMigrateDBPrefersNewestOldName(t *testing.T) {
	dir := t.TempDir()
	c := &Config{DataDir: dir}
	os.WriteFile(filepath.Join(dir, "nabakan.db"), []byte("nabakan"), 0o644)
	os.WriteFile(filepath.Join(dir, "akanban.db"), []byte("akanban"), 0o644)
	if _, err := c.MigrateDB(); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(c.DBPath()); string(b) != "nabakan" {
		t.Fatalf("migrated the wrong database: %q", b)
	}
}

func TestEnvFallback(t *testing.T) {
	t.Setenv("AKANBAN_ADDR", ":9000")
	if got := env("NAKABAN_ADDR", ":8080"); got != ":9000" {
		t.Fatalf("oldest variable ignored: %q", got)
	}
	t.Setenv("NABAKAN_ADDR", ":9050")
	if got := env("NAKABAN_ADDR", ":8080"); got != ":9050" {
		t.Fatalf("NABAKAN_ should win over AKANBAN_: %q", got)
	}
	t.Setenv("NAKABAN_ADDR", ":9100")
	if got := env("NAKABAN_ADDR", ":8080"); got != ":9100" {
		t.Fatalf("new variable should win: %q", got)
	}
}
