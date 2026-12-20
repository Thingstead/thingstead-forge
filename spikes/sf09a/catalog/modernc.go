//go:build modernc && !mattn && !cgo

package main

import (
	"database/sql"
	"errors"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

const driverName = "sqlite"

func disableAttach(c *sql.Conn) error {
	if _, err := sqlite.Limit(c, sqlite3.SQLITE_LIMIT_ATTACHED, 0); err != nil {
		return err
	}
	n, err := sqlite.Limit(c, sqlite3.SQLITE_LIMIT_ATTACHED, -1)
	if err != nil || n != 0 {
		return errors.New("cannot disable attachments")
	}
	return nil
}

func busy(err error) bool {
	var e *sqlite.Error
	return errors.As(err, &e) && e.Code()&255 == sqlite3.SQLITE_BUSY
}
