// Command gopeer is a SteadKit spike peer for the fixed SF-09 inputs only.
package main

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"unicode/utf8"
)

const capability = "release.inspect"
const version = "steadkit/0.1"

var (
	badFrame   = errors.New("protocol")
	identifier = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)
	candidate  = regexp.MustCompile(`^steadkit/[0-9]+(\.[0-9]+)?$`)
	digestLine = regexp.MustCompile(`^[0-9a-f]{64}\n$`)
)

type object = map[string]any

// Request objects contain only strings and one flat params object.
// Check keys before insertion so JSON escapes cannot hide duplicates.
func decode(d *json.Decoder, envelope bool) (object, error) {
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return nil, badFrame
	}
	fields := object{}
	for d.More() {
		tok, err := d.Token()
		key, ok := tok.(string)
		if err != nil || !ok || fields[key] != nil {
			return nil, badFrame
		}
		if envelope && key == "params" {
			p, err := decode(d, false)
			if err != nil {
				return nil, err
			}
			fields[key] = p
		} else {
			value, err := d.Token()
			s, ok := value.(string)
			if err != nil || !ok {
				return nil, badFrame
			}
			fields[key] = s
		}
	}
	if tok, err := d.Token(); err != nil || tok != json.Delim('}') {
		return nil, badFrame
	}
	return fields, nil
}

func field(m object, k string) string {
	s, _ := m[k].(string)
	return s
}

func inspect(root, ref string) (string, error) {
	// The harness stages immutable, regular files under fixed names.
	base, err := os.OpenRoot(root)
	if err != nil {
		return "", err
	}
	defer base.Close()
	for _, path := range []string{"inputs", filepath.Join("inputs", ref)} {
		if info, err := base.Lstat(path); err != nil || !info.IsDir() {
			return "", badFrame
		}
	}
	dir, err := base.OpenRoot(filepath.Join("inputs", ref))
	if err != nil {
		return "", err
	}
	defer dir.Close()
	read := func(name string, max int64) ([]byte, error) {
		if info, err := dir.Lstat(name); err != nil || !info.Mode().IsRegular() {
			return nil, badFrame
		}
		f, err := dir.Open(name)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		b, err := io.ReadAll(io.LimitReader(f, max+1))
		if err != nil || int64(len(b)) > max {
			return nil, badFrame
		}
		return b, nil
	}
	payload, err := read("archive", 65536)
	if err != nil {
		return "", err
	}
	expected, err := read("expected.sha256", 65)
	if err != nil || !digestLine.Match(expected) {
		return "", badFrame
	}
	if string(expected) == fmt.Sprintf("%x\n", sha256.Sum256(payload)) {
		return "match", nil
	}
	return "mismatch", nil
}

func session(in io.Reader, out io.Writer, lookup func(string) (string, error)) error {
	reader := bufio.NewReaderSize(in, 65537)
	write := json.NewEncoder(out)
	reply := func(id, kind string, data object) error {
		return write.Encode(object{"jsonrpc": "2.0", "id": id, kind: data})
	}
	ids, attempts := map[string]bool{}, map[string]bool{}
	initialized := false
	pending := ""
	for {
		line, err := reader.ReadSlice('\n')
		if err != nil || len(line) > 65537 || !utf8.Valid(line) || bytes.ContainsRune(line, '\r') {
			return badFrame
		}
		decoder := json.NewDecoder(bytes.NewReader(line))
		req, err := decode(decoder, true)
		if err != nil || len(req) != 4 || req["jsonrpc"] != "2.0" {
			return badFrame
		}
		if _, err := decoder.Token(); err != io.EOF {
			return badFrame
		}
		id, method := field(req, "id"), field(req, "method")
		p, ok := req["params"].(object)
		if !ok || !identifier.MatchString(id) || ids[id] {
			return badFrame
		}
		ids[id] = true
		if !initialized && method != "initialize" || pending != "" && method != "cancel" {
			return badFrame
		}
		switch method {
		case "initialize":
			if initialized || len(p) != 2 || p["capability"] != capability || !candidate.MatchString(field(p, "protocol")) {
				return badFrame
			}
			if p["protocol"] != version {
				return reply(id, "error", object{"code": -32002, "message": "incompatible"})
			}
			initialized = true
			err = reply(id, "result", p)
		case "invoke":
			ref, a := field(p, "inputRef"), field(p, "attempt")
			if len(p) != 3 || p["capability"] != capability || !identifier.MatchString(ref) || !identifier.MatchString(a) || attempts[a] {
				return badFrame
			}
			attempts[a] = true
			if ref == "input-4" {
				pending = id
				continue
			}
			// Revoked and unbound handles never reach the filesystem.
			checksum := ""
			if ref == "input-2" || ref == "input-3" {
				checksum, err = lookup(ref)
			}
			if err != nil || checksum == "" {
				err = reply(id, "error", object{"code": -32001, "message": "input unavailable"})
			} else {
				err = reply(id, "result", object{"attempt": a, "checksum": checksum, "installation": "unknown", "publication": "unknown"})
			}
		case "cancel":
			if pending == "" || len(p) != 1 || p["requestId"] != pending {
				return badFrame
			}
			if err := reply(pending, "error", object{"code": -32800, "message": "cancelled"}); err != nil {
				return err
			}
			pending = ""
			err = reply(id, "result", object{"cancelled": true})
		case "shutdown":
			if len(p) != 0 {
				return badFrame
			}
			return reply(id, "result", object{"stopped": true})
		default:
			return badFrame
		}
		if err != nil {
			return err
		}
	}
}

func serve(in io.Reader, out io.Writer, root string) error {
	return session(in, out, func(ref string) (string, error) { return inspect(root, ref) })
}

func main() {
	if serve(os.Stdin, os.Stdout, ".") != nil {
		os.Exit(1)
	}
}
