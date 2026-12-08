// Command nabakan is a small kanban board shared by an AI agent (over MCP) and a human (in
// the browser).
//
//	nabakan serve                          run the server (default)
//	nabakan export -board SLUG [-out DIR]  write .nabakan/SLUG/ (markdown + images) into DIR
//	nabakan healthcheck                    exit 0 when the local server answers /healthz (for Docker)
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"nabakan/internal/api"
	"nabakan/internal/config"
	"nabakan/internal/events"
	"nabakan/internal/export"
	"nabakan/internal/mcpserver"
	"nabakan/internal/service"
	"nabakan/internal/store"
	"nabakan/web"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "serve":
		err = serve()
	case "export":
		err = exportBoard(os.Args[2:])
	case "healthcheck":
		err = healthcheck()
	case "-h", "--help", "help":
		fmt.Println("usage: nabakan [serve | export -board SLUG [-out DIR] [-finished=false] | healthcheck]")
		return
	default:
		err = fmt.Errorf("unknown command %q; use serve, export or healthcheck", cmd)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "nabakan:", err)
		os.Exit(1)
	}
}

func serve() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	level := slog.LevelInfo
	if os.Getenv("NABAKAN_DEBUG") != "" || os.Getenv("AKANBAN_DEBUG") != "" {
		level = slog.LevelDebug
	}
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: level}))

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := os.MkdirAll(cfg.DataDir, 0o755); err != nil {
		return fmt.Errorf("create data dir: %w", err)
	}
	if moved, err := cfg.MigrateDB(); err != nil {
		return fmt.Errorf("rename akanban.db to nabakan.db: %w", err)
	} else if moved {
		log.Info("renamed the database from akanban.db to nabakan.db")
	}
	db, err := store.Open(ctx, cfg.DBPath())
	if err != nil {
		return err
	}
	defer db.Close()

	svc := service.New(db, events.NewHub(), filepath.Join(cfg.DataDir, "attachments"))
	mcp := mcpserver.Handler(svc, log, mcpserver.Options{MaxUpload: cfg.MaxUploadBytes, Version: version, PublicURL: cfg.PublicURL})
	handler := api.Handler(svc, log, api.Options{Frontend: web.Dist(), DevProxy: cfg.DevProxy, MaxUpload: cfg.MaxUploadBytes, MCP: mcp})

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           handler,
		ReadHeaderTimeout: 10 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}
	errc := make(chan error, 1)
	go func() {
		log.Info("listening", "addr", cfg.Addr, "data", cfg.DataDir)
		errc <- srv.ListenAndServe()
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	log.Info("shutting down")
	shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}
	return nil
}

func healthcheck() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	host, port, err := net.SplitHostPort(cfg.Addr)
	if err != nil {
		return err
	}
	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "127.0.0.1"
	}
	client := http.Client{Timeout: 3 * time.Second}
	res, err := client.Get("http://" + net.JoinHostPort(host, port) + "/healthz")
	if err != nil {
		return err
	}
	res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("healthz returned %s", res.Status)
	}
	return nil
}

// exportBoard writes a board's snapshot into a directory (by default the current one, i.e. a
// repository root). It reads the database directly, so it works while the server runs.
func exportBoard(args []string) error {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	slug := fs.String("board", "", "board address (slug)")
	out := fs.String("out", ".", "directory to write .nabakan/<board>/ into")
	finished := fs.Bool("finished", true, "include finished cards")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *slug == "" {
		return fmt.Errorf("give the board with -board SLUG")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	dbPath := cfg.DBPath()
	if _, err := os.Stat(dbPath); err != nil {
		// A server not yet restarted after the rename still uses the old file.
		dbPath = filepath.Join(cfg.DataDir, "akanban.db")
		if _, err := os.Stat(dbPath); err != nil {
			return fmt.Errorf("no database at %s; set NABAKAN_DATA_DIR", cfg.DBPath())
		}
	}
	ctx := context.Background()
	db, err := store.Open(ctx, dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	svc := service.New(db, events.NewHub(), filepath.Join(cfg.DataDir, "attachments"))
	snap, err := svc.Snapshot(ctx, *slug)
	if err != nil {
		return err
	}
	files := export.Build(snap, export.Options{IncludeFinished: *finished, Assets: true})
	err = export.WriteDir(*out, files, func(id int64) (io.ReadCloser, error) {
		f, err := svc.OpenFile(ctx, id)
		if err != nil {
			return nil, err
		}
		return os.Open(f.Path)
	})
	if err != nil {
		return err
	}
	fmt.Printf("Wrote %d files to %s\n", len(files), filepath.Join(*out, export.Root, *slug))
	return nil
}
