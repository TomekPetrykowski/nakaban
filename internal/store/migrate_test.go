package store

import (
	"context"
	"database/sql"
	"path/filepath"
	"testing"
)

// TestMigrateQuestionToComment upgrades a database that stopped at 0003 (the schema of v0.3.0)
// and checks that question notifications become comments and new comments can be stored.
func TestMigrateQuestionToComment(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "old.db")

	raw, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := raw.ExecContext(ctx, `CREATE TABLE schema_migrations (name TEXT PRIMARY KEY, applied_at TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"0001_init.sql", "0002_review_author.sql", "0003_question_notifications.sql"} {
		body, err := migrations.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := raw.ExecContext(ctx, string(body)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if _, err := raw.ExecContext(ctx, `INSERT INTO schema_migrations VALUES (?, ?)`, "migrations/"+name, Now()); err != nil {
			t.Fatal(err)
		}
	}
	for _, q := range []string{
		`INSERT INTO boards (id, slug, name, key, created_at) VALUES (1, 'b', 'B', 'BB', '2026-12-01T00:00:00Z')`,
		`INSERT INTO notifications (board_id, kind, text, created_at) VALUES (1, 'question', 'has a question from the agent: Scope?', '2026-12-01T00:00:00Z')`,
		`INSERT INTO notifications (board_id, kind, text, created_at) VALUES (1, 'review', 'is ready for review', '2026-12-01T00:00:00Z')`,
	} {
		if _, err := raw.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	raw.Close()

	db, err := Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	rows, err := db.sql.QueryContext(ctx, `SELECT kind, text FROM notifications ORDER BY id`)
	if err != nil {
		t.Fatal(err)
	}
	var got [][2]string
	for rows.Next() {
		var kind, text string
		if err := rows.Scan(&kind, &text); err != nil {
			t.Fatal(err)
		}
		got = append(got, [2]string{kind, text})
	}
	rows.Close()
	want := [][2]string{
		{"comment", "has a comment from the agent: Scope?"},
		{"review", "is ready for review"},
	}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("notifications after migration = %q, want %q", got, want)
	}

	if _, err := db.sql.ExecContext(ctx, `INSERT INTO notifications (board_id, kind, text, created_at) VALUES (1, 'comment', 'x', '2026-12-02T00:00:00Z')`); err != nil {
		t.Fatalf("insert comment notification: %v", err)
	}
}
