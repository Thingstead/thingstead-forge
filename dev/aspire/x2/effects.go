package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"strconv"
	"strings"
)

// Only the reviewed fixture may select destinations, names and bytes.
type effect struct {
	Seq    int    `json:"seq"`
	Action string `json:"action"`
	Digest string `json:"digest"`
	Remote string `json:"remote"`
}

func (f fixture) plan() []effect {
	var assets []string
	for name := range f.Evidence.Files {
		if strings.HasPrefix(name, "assets/") {
			assets = append(assets, name)
		}
	}
	sort.Strings(assets)
	var plan []effect
	for i, name := range append(append([]string{"draft"}, assets...), "tag", "visibility") {
		plan = append(plan, effect{i + 1, name, digest(f.body(name)), "remote-" + strconv.Itoa(i+1)})
	}
	return plan
}

func (f fixture) body(action string) []byte {
	switch action {
	case "draft":
		return f.Evidence.Notes
	case "tag":
		return []byte(f.Verification.Commit)
	case "visibility":
		return []byte(f.Verification.Tag)
	default:
		return f.Evidence.Files[action]
	}
}

type witness struct {
	Item  effect
	Claim string
	Epoch int
}

func (c config) intentRequest(action string, item effect, claim string) command {
	b, _ := json.Marshal(witness{item, claim, c.Epoch})
	return c.request(action, "A", string(b))
}

// The caller never supplies SQL, content bytes, or a target URL. One open
// intent fences subsequent operations until exact remote state is observed.
func (s *service) effectTransaction(tx *sql.Tx, q command) (reply, error) {
	deny := reply{Status: "denied"}
	var w witness
	if (!strings.HasPrefix(s.Case, "X3-") && !publicationReplay(s.Case)) || q.Lookup || q.Key != "A" || json.Unmarshal([]byte(q.Witness), &w) != nil ||
		w.Claim == "" || w.Epoch != s.Epoch || w.Item.Seq < 1 || w.Item.Seq > 8 || s.f.plan()[w.Item.Seq-1] != w.Item {
		return deny, nil
	}
	if s.Epoch > 1 && (s.Case == "X5-07" || s.Case == "X5-08") && !s.Fenced {
		return reply{Status: "hold"}, nil
	}
	now := logicalTime(s.config, w.Item)
	main := s.f.Verification.Commit
	if s.Case == "J07" && s.Variant == "main" && w.Item.Seq > 1 {
		main = "moved"
	}
	if main != s.f.Verification.Commit {
		return deny, nil
	}
	var id, display, h string
	err := tx.QueryRow(`SELECT p.id,p.presentation,p.digest FROM proposals p
 JOIN decisions d ON d.proposal=p.id AND d.digest=p.digest
 JOIN consumptions c ON c.decision=d.decision
 JOIN reservations r ON r.operation=c.operation
 WHERE p.status='approved' AND r.operation='A' AND r.receipt=$1
 AND d.issued<=$3 AND d.expires>$3 AND d.reviewer=$2
 AND NOT EXISTS (SELECT 1 FROM revocations v WHERE v.decision=d.decision)`,
		w.Claim, s.f.actors.Approver.Subject, now).Scan(&id, &display, &h)
	if errors.Is(err, sql.ErrNoRows) {
		return deny, nil
	}
	if err != nil {
		return reply{}, err
	}
	if err = s.auditTail(tx, "A"); err != nil {
		return reply{}, err
	}
	if err = s.check(tx, id, display, h); err != nil {
		return reply{}, err
	}
	e := w.Item
	// An open intent from the old owner prevents dispatch after failover,
	// even with a fresh service epoch and a valid reservation.
	var unresolved int
	if err = tx.QueryRow("SELECT COUNT(*) FROM effects WHERE operation='A' AND epoch<>$1 AND status='intent'", s.Epoch).Scan(&unresolved); err != nil {
		return reply{}, err
	}
	if unresolved != 0 {
		return reply{Status: "hold"}, nil
	}
	var count int
	if err = tx.QueryRow("SELECT COUNT(*) FROM effects WHERE seq<$1 AND status='confirmed' AND operation='A' AND epoch=$2", e.Seq, s.Epoch).Scan(&count); err != nil {
		return reply{}, err
	}
	if count != e.Seq-1 {
		return deny, nil
	}
	var status, remote string
	err = tx.QueryRow("SELECT status,remote FROM effects WHERE seq=$1 AND epoch=$2 AND action=$3 AND digest=$4 AND operation='A'", e.Seq, s.Epoch, e.Action, e.Digest).Scan(&status, &remote)
	if errors.Is(err, sql.ErrNoRows) {
		if q.Action != "begin" {
			return deny, nil
		}
		_, err = tx.Exec("INSERT INTO effects VALUES($1,'A',$2,$3,'intent','',$4)", e.Seq, e.Action, e.Digest, s.Epoch)
		return reply{Status: "intent"}, err
	}
	if err != nil {
		return reply{}, err
	}
	if status == "confirmed" && remote == e.Remote && q.Action == "begin" {
		return reply{Status: "confirmed"}, nil
	}
	if status != "intent" || remote != "" {
		return deny, nil
	}
	switch q.Action {
	case "authorize":
		return reply{Status: "authorized"}, nil
	case "confirm":
		_, err = tx.Exec("UPDATE effects SET status='confirmed',remote=$1 WHERE seq=$2", e.Remote, e.Seq)
		return reply{Status: "confirmed"}, err
	}
	return reply{Status: "hold"}, nil
}
