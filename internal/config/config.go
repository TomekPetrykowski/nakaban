// Package config reads the server settings from environment variables.
package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Config holds the server settings.
type Config struct {
	// Addr is the listen address, e.g. ":8080". NAKABAN_ADDR.
	Addr string
	// DataDir holds nakaban.db and attachments/. NAKABAN_DATA_DIR.
	DataDir string
	// PublicURL is how users reach the server, used for absolute links (exports, MCP
	// snippets). Empty means "derive from the request". NAKABAN_PUBLIC_URL.
	PublicURL string
	// MaxUploadBytes limits one image upload. NAKABAN_MAX_UPLOAD_MB.
	MaxUploadBytes int64
	// DevProxy, when set, sends non-API requests to the Vite dev server instead of the
	// embedded build. NAKABAN_DEV_PROXY, e.g. http://localhost:5173.
	DevProxy string
}

// Load reads the environment.
func Load() (*Config, error) {
	c := &Config{
		Addr:      env("NAKABAN_ADDR", ":8080"),
		DataDir:   env("NAKABAN_DATA_DIR", "data"),
		PublicURL: strings.TrimRight(env("NAKABAN_PUBLIC_URL", ""), "/"),
		DevProxy:  env("NAKABAN_DEV_PROXY", ""),
	}
	mb, err := strconv.Atoi(env("NAKABAN_MAX_UPLOAD_MB", "10"))
	if err != nil || mb <= 0 {
		return nil, fmt.Errorf("NAKABAN_MAX_UPLOAD_MB must be a positive number")
	}
	c.MaxUploadBytes = int64(mb) << 20
	return c, nil
}

// DBPath is the SQLite database file.
func (c *Config) DBPath() string { return filepath.Join(c.DataDir, "nakaban.db") }

// oldNames are earlier names of the project, newest first. Their env vars and database
// files keep working.
var oldNames = []string{"nabakan", "akanban"}

// MigrateDB renames the database of an old name (nabakan.db or akanban.db, with its -wal and
// -shm files) to nakaban.db when nakaban.db does not exist yet. It reports whether it renamed
// anything.
func (c *Config) MigrateDB() (bool, error) {
	if _, err := os.Stat(c.DBPath()); err == nil {
		return false, nil
	}
	old := c.ExistingDBPath()
	if old == "" {
		return false, nil
	}
	for _, suffix := range []string{"-wal", "-shm", ""} {
		if err := os.Rename(old+suffix, c.DBPath()+suffix); err != nil && !os.IsNotExist(err) {
			return false, err
		}
	}
	return true, nil
}

// ExistingDBPath is the database file that exists: nakaban.db, or else the newest one of an
// old name. It is empty when there is none.
func (c *Config) ExistingDBPath() string {
	for _, p := range append([]string{c.DBPath()}, c.oldDBPaths()...) {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

func (c *Config) oldDBPaths() []string {
	var ps []string
	for _, name := range oldNames {
		ps = append(ps, filepath.Join(c.DataDir, name+".db"))
	}
	return ps
}

// env reads NAKABAN_<name>, falling back to the old NABAKAN_<name> and AKANBAN_<name>.
func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	for _, name := range oldNames {
		if v := os.Getenv(strings.ToUpper(name) + "_" + strings.TrimPrefix(key, "NAKABAN_")); v != "" {
			return v
		}
	}
	return def
}
