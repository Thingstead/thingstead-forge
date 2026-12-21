CREATE TABLE IF NOT EXISTS state (
 id INTEGER PRIMARY KEY CHECK(id=1), policy INTEGER NOT NULL,
 run_id TEXT NOT NULL, tenant TEXT NOT NULL, mode TEXT NOT NULL, schema_version INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS proposals (
 id TEXT PRIMARY KEY, presentation TEXT NOT NULL, digest TEXT NOT NULL,
 status TEXT NOT NULL, challenge TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS objects (
 name TEXT NOT NULL, version TEXT NOT NULL, digest TEXT NOT NULL,
 proposal TEXT NOT NULL REFERENCES proposals(id), PRIMARY KEY(name,proposal)
);
CREATE TABLE IF NOT EXISTS decisions (
 decision TEXT PRIMARY KEY, proposal TEXT UNIQUE NOT NULL REFERENCES proposals(id),
 reviewer TEXT NOT NULL, issued INTEGER NOT NULL, expires INTEGER NOT NULL, digest TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS revocations (
 decision TEXT PRIMARY KEY REFERENCES decisions(decision), reason TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS reservations (
 version TEXT PRIMARY KEY, operation TEXT UNIQUE NOT NULL, receipt TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS consumptions (
 decision TEXT PRIMARY KEY REFERENCES decisions(decision),
 operation TEXT UNIQUE NOT NULL REFERENCES reservations(operation)
);
CREATE TABLE IF NOT EXISTS journal (
 operation TEXT PRIMARY KEY REFERENCES reservations(operation), kind TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS outbox (
 operation TEXT PRIMARY KEY REFERENCES reservations(operation), acked INTEGER NOT NULL CHECK(acked IN (0,1))
);
CREATE TABLE IF NOT EXISTS receipts (
 operation TEXT PRIMARY KEY, payload TEXT NOT NULL, result TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS effects (
 seq INTEGER PRIMARY KEY CHECK(seq BETWEEN 1 AND 8),
 operation TEXT NOT NULL REFERENCES reservations(operation),
 action TEXT UNIQUE NOT NULL, digest TEXT NOT NULL,
 status TEXT NOT NULL CHECK(status IN ('intent','confirmed')),
 remote TEXT NOT NULL, epoch INTEGER NOT NULL
);
CREATE TABLE IF NOT EXISTS replay_changes (kind TEXT PRIMARY KEY, target TEXT NOT NULL);
