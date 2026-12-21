// X2 operates exclusively on the generated rehearsal fixture. No release APIs.
package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"strings"

	a "github.com/Thingstead/thingstead-forge/internal/approval"
)

const fixtureDigest = "e6352f9fefbb248703cdc98c225741d7306fad73a8dc65fdb317b535a735044a"

var invalid = errors.New("invalid X2 state")

type fixture struct {
	Evidence     a.Evidence
	Verification a.Verification
	snapshot     a.Snapshot
	actors       a.Request
}

func digest(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Pin the independent rehearsal generator output. Requests cannot supply pins.
func load(path, mode string) (fixture, error) {
	var f fixture
	b, err := os.ReadFile(path)
	if err != nil || digest(b) != fixtureDigest || json.Unmarshal(b, &f) != nil {
		return f, invalid
	}
	scope := a.Scope{Host: "forge.invalid", Installation: "L", Tenant: "T", Repository: "17"}
	who := func(id string) a.Principal { return a.Principal{Issuer: "fixture", Subject: id} }
	ari, bo, w := who("Ari"), who("Bo"), who("W")
	binding := a.Binding{Generation: 1, Scope: scope, Mode: a.Mode(mode), OwnerID: "Ari", PolicyRevision: "policy1",
		VerifierRevision: strings.Repeat("b", 40), PublisherRevision: strings.Repeat("c", 40),
		Requesters: []string{"Ari"}, Reviewers: []string{"Ari", "Bo"},
		Identities: []a.Identity{{Principal: ari, Role: a.Human, HumanID: "Ari"}, {Principal: bo, Role: a.Human, HumanID: "Bo"},
			{Principal: w, Role: a.Worker}, {Principal: who("P"), Role: a.Publisher}, {Principal: who("V"), Role: a.Verifier}}}
	f.snapshot = a.Snapshot{Scope: scope, Now: 100, Verified: true, Bindings: []a.Binding{binding},
		Delegations: []a.Delegation{{Scope: scope, From: ari, To: w, Audience: a.Audience, IssuedAt: 90, ExpiresAt: 200}}}
	f.actors = a.Request{Scope: scope, Submitter: w, Approver: bo}
	if mode == "individual" {
		f.actors.Approver = ari
	}
	f.Verification.Scope = scope
	return f, nil
}

func (f fixture) objects() map[string][]byte {
	obj := map[string][]byte{"Freeze": f.Evidence.Freeze, "Notes": f.Evidence.Notes, "Observation": f.Evidence.Observation}
	for k, v := range f.Evidence.Files {
		obj[k] = v
	}
	return obj
}

// Install only fully synced bytes. Reusing an immutable version requires
// identical readback including the final newline.
func install(dir, name string, data []byte) error {
	return installWithSync(dir, name, data, (*os.File).Sync)
}

func installWithSync(dir, name string, data []byte, syncFile func(*os.File) error) error {
	tmp, err := os.CreateTemp(dir, ".stage-")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	if err == nil {
		err = syncFile(tmp)
	}
	if e := tmp.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	path := dir + "/" + name
	if err = os.Link(tmp.Name(), path); err != nil && !errors.Is(err, os.ErrExist) {
		return err
	}
	actual, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(actual, data) {
		return invalid
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
