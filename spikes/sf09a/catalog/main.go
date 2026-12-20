// Command catalog is a disposable SF-09A experiment for fixed synthetic inputs.
package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
)

var ctx = context.Background()

// The experiment persists one known SF-04 observation. It must never claim
// this relationship for arbitrary formula bytes.
const formula = `class GitShelf < Formula
  url "https://github.com/Thingstead/git-shelf/releases/download/v1.0.0/git-shelf.tar.gz"
end
`

const relationship = `{"from":"homebrew-tap","to":"git-shelf","kind":"distributes","evidence":[{
    "repository":"homebrew-tap","path":"Formula/git-shelf.rb","line":2,"sha256":"%s",
    "source":"Thingstead/git-shelf","tag":"v1.0.0","archive":"git-shelf.tar.gz"}]}`

type report struct {
	Generation     int             `json:"generation"`
	Formula        string          `json:"formulaSHA256"`
	Payload        string          `json:"payloadSHA256"`
	Relationship   json.RawMessage `json:"relationship"`
	Schema         int             `json:"schema"`
	Integrity      string          `json:"integrity"`
	SourceID       string          `json:"sourceID"`
	CompileOptions []string        `json:"compileOptions"`
}

func fixtureDigest(path string, allowed ...string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1024))
	if err != nil {
		return "", err
	}
	for _, s := range allowed {
		if bytes.Equal(data, []byte(s)) {
			return fmt.Sprintf("%x", sha256.Sum256(data)), nil
		}
	}
	return "", errors.New("unexpected fixture")
}

func configure(c *sql.Conn) error {
	if err := disableAttach(c); err != nil {
		return err
	}
	for _, statement := range []string{
		"PRAGMA busy_timeout=250", "PRAGMA trusted_schema=OFF", "PRAGMA synchronous=FULL",
	} {
		if _, err := c.ExecContext(ctx, statement); err != nil {
			return err
		}
	}
	var mode string
	if err := c.QueryRowContext(ctx, "PRAGMA journal_mode").Scan(&mode); err != nil {
		return err
	}
	if mode != "delete" {
		return errors.New("expected rollback journal")
	}
	return nil
}

func store(c *sql.Conn, schema int, formulaHash, payloadHash string, hold bool) error {
	if schema == 0 {
		if _, err := c.ExecContext(ctx, `CREATE TABLE catalog(
            id INTEGER PRIMARY KEY CHECK(id=1), generation INTEGER NOT NULL,
            formula TEXT NOT NULL, payload TEXT NOT NULL, relationship TEXT NOT NULL
        ) STRICT`); err != nil {
			return err
		}
		if _, err := c.ExecContext(ctx, "PRAGMA user_version=1"); err != nil {
			return err
		}
	}
	_, err := c.ExecContext(ctx, `INSERT INTO catalog VALUES(1,1,?,?,?)
        ON CONFLICT(id) DO UPDATE SET generation=generation+1,
        formula=excluded.formula, payload=excluded.payload, relationship=excluded.relationship`,
		formulaHash, payloadHash, fmt.Sprintf(relationship, formulaHash))
	if err != nil {
		return err
	}
	if hold {
		fmt.Println("ready")
		// The harness kills this process while the input pipe is open.
		// EOF or any unexpected input abandons the transaction.
		var b [1]byte
		_, _ = os.Stdin.Read(b[:])
		return errors.New("hold interrupted")
	}
	return nil
}

func inspect(c *sql.Conn, r *report) error {
	var raw string
	if err := c.QueryRowContext(ctx, `SELECT generation, formula, payload, relationship, sqlite_source_id()
        FROM catalog WHERE id=1`).Scan(&r.Generation, &r.Formula, &r.Payload, &raw, &r.SourceID); err != nil {
		return err
	}
	r.Relationship = json.RawMessage(raw)
	if err := c.QueryRowContext(ctx, "PRAGMA user_version").Scan(&r.Schema); err != nil {
		return err
	}
	if err := c.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&r.Integrity); err != nil {
		return err
	}
	rows, err := c.QueryContext(ctx, "PRAGMA compile_options")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var option string
		if err := rows.Scan(&option); err != nil {
			return err
		}
		r.CompileOptions = append(r.CompileOptions, option)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	return nil
}

func run(args []string) error {
	read := len(args) == 2 && args[0] == "read"
	write := len(args) == 4 && (args[0] == "put" || args[0] == "hold")
	if !read && !write {
		return errors.New("usage: catalog read DB | catalog put|hold DB FORMULA ARCHIVE")
	}
	var fh, ph string
	var err error
	mode := "rw" // Allow rollback recovery but never create on read.
	if write {
		fh, err = fixtureDigest(args[2], formula)
		if err != nil {
			return err
		}
		ph, err = fixtureDigest(args[3], "git-shelf v1.0.0\n", "git-shelf v1.0.1\n")
		if err != nil {
			return err
		}
		mode = "rwc"
	}
	path, err := filepath.Abs(args[1])
	if err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		path = "/" + filepath.ToSlash(path)
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: "mode=" + mode}
	db, err := sql.Open(driverName, uri.String())
	if err != nil {
		return err
	}
	defer db.Close()
	// SQLite limits and pragmas belong to one physical connection.
	c, err := db.Conn(ctx)
	if err != nil {
		return err
	}
	defer c.Close()
	if err := configure(c); err != nil {
		return err
	}
	// Acquire the writer slot before inspecting the schema. Another writer
	// may have upgraded it while this connection waited for the lock.
	begin := "BEGIN"
	if write {
		begin = "BEGIN IMMEDIATE"
	}
	if _, err := c.ExecContext(ctx, begin); err != nil {
		return err
	}
	committed := false
	defer func() {
		if !committed {
			_, _ = c.ExecContext(ctx, "ROLLBACK")
		}
	}()
	var schema int
	if err := c.QueryRowContext(ctx, "PRAGMA user_version").Scan(&schema); err != nil {
		return err
	}
	if schema != 1 && !(schema == 0 && write) {
		return errors.New("unsupported schema")
	}
	if write {
		if err := store(c, schema, fh, ph, args[0] == "hold"); err != nil {
			return err
		}
	}
	var r report
	if err := inspect(c, &r); err != nil {
		return err
	}
	if _, err := c.ExecContext(ctx, "COMMIT"); err != nil {
		return err
	}
	committed = true
	return json.NewEncoder(os.Stdout).Encode(r)
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		if busy(err) {
			err = errors.New("busy")
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
