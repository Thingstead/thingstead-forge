"""One disposable SQLite writer process. Input is fixed spike SQL only."""
import sqlite3
import sys

if __name__ == "__main__":
    db = sqlite3.connect(sys.argv[1], isolation_level=None, timeout=0.1)
    db.execute("PRAGMA foreign_keys=ON")
    db.execute("PRAGMA synchronous=FULL")
    try:
        for line in sys.stdin:
            for statement in line.split(";"):
                if statement.strip():
                    for row in db.execute(statement):
                        print("|".join(map(str, row)), flush=True)
    except sqlite3.Error as exc:
        print(exc.sqlite_errorname, file=sys.stderr)
        sys.exit(1)
    finally:
        db.close()
