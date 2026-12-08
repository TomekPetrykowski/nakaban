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
	// Addr is the listen address, e.g. ":8080". NABAKAN_ADDR.
	Addr string
	// DataDir holds nabakan.db and attachments/. NABAKAN_DATA_DIR.
	DataDir string
	// PublicURL is how users reach the server, used for absolute links (exports, MCP
	// snippets). Empty means "derive from the request". NABAKAN_PUBLIC_URL.
	PublicURL string
	// MaxUploadBytes limits one image upload. NABAKAN_MAX_UPLOAD_MB.
	MaxUploadBytes int64
	// DevProxy, when set, sends non-API requests to the Vite dev server instead of the
	// embedded build. NABAKAN_DEV_PROXY, e.g. http://localhost:5173.
	DevProxy string
}

// Load reads the environment.
func Load() (*Config, error) {
	c := &Config{
		Addr:      env("NABAKAN_ADDR", ":8080"),
		DataDir:   env("NABAKAN_DATA_DIR", "data"),
		PublicURL: strings.TrimRight(env("NABAKAN_PUBLIC_URL", ""), "/"),
		DevProxy:  env("NABAKAN_DEV_PROXY", ""),
	}
	mb, err := strconv.Atoi(env("NABAKAN_MAX_UPLOAD_MB", "10"))
	if err != nil || mb <= 0 {
		return nil, fmt.Errorf("NABAKAN_MAX_UPLOAD_MB must be a positive number")
	}
	c.MaxUploadBytes = int64(mb) << 20
	return c, nil
}

// DBPath is the SQLite database file.
func (c *Config) DBPath() string { return filepath.Join(c.DataDir, "nabakan.db") }

// MigrateDB renames the database of the old name (akanban.db, with its -wal and -shm files)
// to nabakan.db when only the old one exists. It reports whether it renamed anything.
func (c *Config) MigrateDB() (bool, error) {
	if _, err := os.Stat(c.DBPath()); err == nil {
		return false, nil
	}
	old := filepath.Join(c.DataDir, "akanban.db")
	if _, err := os.Stat(old); err != nil {
		return false, nil
	}
	for _, suffix := range []string{"-wal", "-shm", ""} {
		if err := os.Rename(old+suffix, c.DBPath()+suffix); err != nil && !os.IsNotExist(err) {
			return false, err
		}
	}
	return true, nil
}

// env reads NABAKAN_<name>, falling back to the old AKANBAN_<name>.
func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	if v := os.Getenv("AKANBAN_" + strings.TrimPrefix(key, "NABAKAN_")); v != "" {
		return v
	}
	return def
}
