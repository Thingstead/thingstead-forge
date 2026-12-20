package main

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConnectionPolicy(t *testing.T) {
	db, err := sql.Open(driverName, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := configure(conn); err != nil {
		t.Fatal(err)
	}
	for statement, reason := range map[string]string{
		"ATTACH DATABASE ':memory:' AS unexpected": "too many attached databases",
		"SELECT load_extension('missing')":         "no such function",
	} {
		_, err := conn.ExecContext(ctx, statement)
		if err == nil || !(strings.Contains(err.Error(), reason) || (strings.Contains(statement, "load_extension") && strings.Contains(err.Error(), "not authorized"))) {
			t.Fatalf("%q was not blocked by policy: %v", statement, err)
		}
	}
	for pragma, want := range map[string]string{"journal_mode": "delete", "synchronous": "2", "busy_timeout": "250", "trusted_schema": "0"} {
		var got string
		if err := conn.QueryRowContext(ctx, "PRAGMA "+pragma).Scan(&got); err != nil || got != want {
			t.Fatalf("PRAGMA %s = %q, want %q (%v)", pragma, got, want, err)
		}
	}
}

func TestRejectUnreviewedInputBeforeCreatingDatabase(t *testing.T) {
	dir := t.TempDir()
	db := filepath.Join(dir, "catalog.db")
	f := filepath.Join(dir, "formula")
	a := filepath.Join(dir, "archive")
	for _, pair := range [][2]string{
		{formula + "# changed", "git-shelf v1.0.0\n"},
		{formula, "unrecognized payload"},
	} {
		for path, data := range map[string]string{f: pair[0], a: pair[1]} {
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if err := run([]string{"put", db, f, a}); err == nil {
			t.Fatal("accepted a different release")
		}
		if _, err := os.Stat(db); !os.IsNotExist(err) {
			t.Fatal("opened a database for rejected input")
		}
	}
}
