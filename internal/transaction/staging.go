package transaction

import (
	"crypto/sha256"
	"slices"
)

// The trusted handle adapter checks type and ancestry before opening any
// content. MissingParents counts absent suffix directories beneath W.
type fileState struct {
	Path, Parent, File                            string
	MissingParents                                int
	Absent, Regular, Owned, Supported, UniqueName bool
	Links                                         int
	Mode                                          uint32
}

func safeFiles(r request, files []fileState) bool {
	if len(files) != len(r.Targets) {
		return false
	}
	var missingConfig bool
	for i, f := range files {
		t := r.Targets[i]
		if !f.UniqueName || f.Path != t.Path || f.Parent != t.Parent || f.File != t.File {
			return false
		}
		// Every allowed path shares .tforge. Only the profile has a
		// second parent, which may be missing independently.
		depth := 1
		if t.Path == ".tforge/profiles/engineering.yaml" {
			depth = 2
		}
		missing := f.MissingParents == depth
		if i > 0 && missing != missingConfig {
			return false
		}
		missingConfig = missing
		if t.Action == "create" {
			if !f.Absent || f.MissingParents < 0 || f.MissingParents > depth || f.Regular || f.Owned || f.Links != 0 || f.Mode != 0 {
				return false
			}
		} else if f.Absent || f.MissingParents != 0 || !f.Regular || !f.Owned || !f.Supported || f.Links != 1 || f.Mode&^0o777 != 0 {
			return false
		}
	}
	return true
}

// staged is private intent only. It cannot represent publication or a receipt.
const staged outcome = 9

type image struct {
	State                fileState
	Before, After        string
	OldDigest, NewDigest [sha256.Size]byte
}

type intent struct {
	Operation   uint64
	Predecessor binding
	Roots       []root
	Images      []image
}

// Keep the writer's reviewed images separate from each storage snapshot.
func (j intent) clone() intent {
	j.Roots = slices.Clone(j.Roots)
	j.Images = slices.Clone(j.Images)
	return j
}

// Only the rehearsal implements this interface. ready must be safe during
// concurrent confirmation and cover isolation outside W and the roots,
// compatible volume, capacity, retention and durable flush support.
// Every operation must enforce these guarantees during access.
// consume durably retires the nonce and allocates a unique nonzero ID.
// put and flush affect only this operation's private data. seal atomically
// installs flushed intent. A false seal must leave no published intent or
// report pending when durability is uncertain. discard never prunes intent.
// Failed disposal must quarantine the operation and keep pending true.
type stagingStore interface {
	ready() bool
	pending() bool
	consume(*nonce) uint64
	put(uint64, image) bool
	flush(uint64) bool
	seal(intent) bool
	discard(uint64) bool
}

func abandon(s stagingStore, op uint64) outcome {
	if s.pending() || !s.discard(op) {
		return recoveryRequired
	}
	return unsafe
}

func stage(s stagingStore, id *nonce, r request, files []fileState, publisher publicationStore) outcome {
	if !s.ready() {
		return unsafe
	}
	op := s.consume(id)
	if op == 0 {
		return unsafe
	}
	j := intent{Operation: op, Predecessor: r.binding, Roots: r.Roots}
	for i, t := range r.Targets {
		item := image{State: files[i], Before: t.Before, After: t.After, NewDigest: sha256.Sum256([]byte(t.After))}
		if !item.State.Absent {
			item.OldDigest = sha256.Sum256([]byte(t.Before))
		}
		if !s.put(op, item) {
			return abandon(s, op)
		}
		j.Images = append(j.Images, item)
	}
	if !s.flush(op) || !s.seal(j.clone()) {
		return abandon(s, op)
	}
	if publisher != nil {
		return publish(publisher, j)
	}
	return staged
}
