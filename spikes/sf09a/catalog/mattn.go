//go:build mattn && !modernc && cgo && sqlite_omit_load_extension && !libsqlite3

package main

import (
	"database/sql"
	"errors"

	"github.com/mattn/go-sqlite3"
)

const driverName = "sqlite3"

func disableAttach(c *sql.Conn) error {
	return c.Raw(func(raw any) error {
		db := raw.(*sqlite3.SQLiteConn)
		db.SetLimit(sqlite3.SQLITE_LIMIT_ATTACHED, 0)
		if db.GetLimit(sqlite3.SQLITE_LIMIT_ATTACHED) != 0 {
			return errors.New("cannot disable attachments")
		}
		return nil
	})
}

func busy(err error) bool {
	var e sqlite3.Error
	return errors.As(err, &e) && e.Code == sqlite3.ErrBusy
}
