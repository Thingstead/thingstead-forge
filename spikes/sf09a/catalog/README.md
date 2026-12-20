# SF-09A · Disposable catalog probe

Use only private scratch directories, fresh synthetic databases and the two fixed [release payloads](../../../docs/bootstrap/sf-09/README.md). The harness is for trusted test inputs. It has no general-purpose database import, migration or sandbox. The observation is the known [SF-04 relationship](../../../docs/bootstrap/sf-04/matched.json), gated on matching formula bytes. CLI and MCP perform their own queries in the [outer runner](../run.py).

Use the outer runner for separate candidate builds, artifact measurements, notices and B03. To retest connection policy and fault handling from this directory with reviewed modules cached, Go 1.26.12, the native C compiler and Python 3.11+ with sqlite3:

```sh
export GOWORK=off GOTOOLCHAIN=local GOPROXY=off GONOPROXY=none
out=$(mktemp -d)
CGO_ENABLED=0 go test -mod=readonly -tags modernc -count=1 .
CGO_ENABLED=0 go build -mod=readonly -tags modernc -o "$out/catalog-go" .
CGO_ENABLED=1 go test -mod=readonly -tags mattn,sqlite_omit_load_extension -count=1 .
CGO_ENABLED=1 go build -mod=readonly -tags mattn,sqlite_omit_load_extension -o "$out/catalog-c" .
python3 probe.py "$out/catalog-go"
python3 probe.py "$out/catalog-c"
```

Discard the temporary binaries after recording results. The Python probe cleans its own scratch data. It starts children with an empty search path and no parent credentials. Apply network restrictions outside the probe.

- `put DB FORMULA ARCHIVE` commits one generation and returns the row, schema, integrity check, SQLite source ID and compile options as JSON. The process binds fixed SQL to a single connection. Attachments are limited to zero. The connection test checks rejection of both attachment and extension loading.
- `read DB` reopens an existing catalog. It permits journal recovery. A newer schema fails before mutation. Version and row checks share a transaction.
- `hold DB FORMULA ARCHIVE` emits `ready` after the update but before commit and waits on an open stdin pipe. B05 kills the writer at this point. Input or EOF instead causes rollback. This tests process death, with no claim of simulated power loss.

B01–B02 check the committed row against Python SQLite and independent SHA-256 calculations. B04–B07 exercise replacement, interrupted update, a second writer and a newer schema copy. B06 allows 10 ms of scheduling tolerance below the configured 250 ms timeout and requires a busy response before two seconds.

B08 reports ten fresh pairs of writer and reader processes. Durations include process start, output and exit, with 0.5 ms polling on macOS and Linux. The first and median of the remaining nine sum both durations per pair. The OS filesystem cache remains warm. Peak resident bytes are per child from wait4 on macOS and Linux. A null peak on other systems leaves that measurement pending. Include the outer runner's packaging and linking evidence before evaluating B08.
