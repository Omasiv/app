// Package bridge is the surface the Swift shells call (ADR 0010). It uses only what gomobile can
// bind: strings, numbers, booleans, []byte, struct pointers with basic fields, and interfaces with
// simple methods. Structured data crosses as JSON strings.
//
// Every operation returns a *Reply. A Reply with an empty Code is a success. Shells switch on Code,
// never on Message, which is for logs only.
package bridge

import (
	"encoding/json"
	"errors"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/wire"
)

// Reply is the result of one operation (ADR 0010).
type Reply struct {
	// Code is "" on success, otherwise a stable code: repo codes such as "stale" and "auth", site
	// codes such as "conflict" and "noDraft", or "unknown".
	Code string
	// Message is the error text, for logs. Never parse it.
	Message string
	// Path is the file the error is about, when it is about one file.
	Path string
	// Ref is the git ref the error is about, when it is about one ref.
	Ref string
	// Draft is the draft the error is about, when it is about one draft.
	Draft string
	// DetailJSON carries the fields a list needs, as JSON. For "conflict" it is {"paths":[...]};
	// for "syncConflict" it is {"drafts":[{"draft":"...","paths":[...]}]}.
	DetailJSON string
	// Value is the result of a successful operation: the site directory for Clone.
	Value string
}

// failureReply turns err into a Reply with a stable code and the fields the UI needs. A nil err
// gives a success Reply.
func failureReply(err error) *Reply {
	if err == nil {
		return &Reply{}
	}
	r := &Reply{Code: site.CodeOf(err), Message: err.Error()}

	var re *repo.Error
	if errors.As(err, &re) {
		r.Path = re.Path
		r.Ref = re.Ref
	}
	var ec *content.ConflictError
	if errors.As(err, &ec) {
		r.Code = wire.CodeEntryConflict
		r.Path = ec.Path
		r.DetailJSON = encode(wire.EntryConflictDetail{Kind: ec.Kind})
		return r
	}
	if errors.Is(err, content.ErrReadOnly) {
		r.Code = wire.CodeReadOnly
		return r
	}
	var c *site.Conflict
	var sc *site.SyncConflict
	switch {
	case errors.As(err, &c):
		r.Draft = c.Draft
		r.DetailJSON = encode(wire.ConflictDetail{Paths: pathNames(c.Paths)})
	case errors.As(err, &sc):
		d := wire.SyncDetail{Drafts: []wire.DraftDetail{}}
		for _, dc := range sc.Drafts {
			d.Drafts = append(d.Drafts, wire.DraftDetail{Draft: dc.Draft, Paths: pathNames(dc.Paths)})
		}
		r.DetailJSON = encode(d)
	}
	return r
}

func pathNames(ps []site.PathConflict) []string {
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		out = append(out, p.Path)
	}
	return out
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}
