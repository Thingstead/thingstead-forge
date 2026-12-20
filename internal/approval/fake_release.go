package approval

import (
	"bytes"
	"strings"
)

// The fake service assigns stable resource IDs scoped to an operation.
// Its mutation log is independent of the state used for readback.
type fakeRelease struct {
	ReleaseID, Owner, Target, TagName, TagTarget string
	Notes                                        []byte
	Assets                                       map[string]fakeAsset
	Visible                                      bool
	writes                                       []string
}

type fakeAsset struct {
	ID       string
	Data     []byte
	Complete bool
}

func (r *fakeRelease) apply(op operation, q *review, effect string, starter bool) {
	id := op.receipt.OperationID
	switch effect {
	case "draft":
		r.ReleaseID = "release/" + id
		r.Owner = id
		r.Target = op.journal.commit
		r.TagName = op.version.tag
		r.Notes = bytes.Clone(q.objects.Notes)
		r.Assets = make(map[string]fakeAsset)
	case "tag":
		r.TagTarget = op.journal.commit
	case "publish":
		r.Visible = true
	default:
		asset := fakeAsset{ID: "asset/" + id + "/" + effect, Complete: !starter}
		if !starter {
			asset.Data = bytes.Clone(q.objects.Files[effect])
		}
		r.Assets[effect] = asset
	}
	r.writes = append(r.writes, effect)
}

// Compare actual state to the immutable claim and original object bytes.
// Never infer success from the send result or the fake service's event log.
func (j *journal) matches(op operation, q *review, n int) bool {
	r := &j.remote
	id := op.receipt.OperationID
	if n == 0 {
		return r.ReleaseID == "" && r.Owner == "" && r.Target == "" && r.TagName == "" && r.TagTarget == "" && len(r.Notes) == 0 && len(r.Assets) == 0 && !r.Visible
	}
	if r.ReleaseID != "release/"+id || r.Owner != id || r.Target != j.commit || r.TagName != op.version.tag || !bytes.Equal(r.Notes, q.objects.Notes) {
		return false
	}
	count := 0
	target := ""
	for _, effect := range j.steps[:n] {
		if effect == "tag" {
			target = j.commit
		}
		if strings.HasPrefix(effect, "assets/") {
			asset := r.Assets[effect]
			if !asset.Complete || asset.ID != "asset/"+id+"/"+effect || !bytes.Equal(asset.Data, q.objects.Files[effect]) {
				return false
			}
			count++
		}
	}
	return len(r.Assets) == count && r.TagTarget == target && r.Visible == (n == len(j.steps))
}
