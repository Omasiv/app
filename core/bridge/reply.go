// Package bridge is the surface the Swift shells call (ADR 0010). It uses only what gomobile can
// bind: strings, numbers, booleans, []byte, struct pointers with basic fields, and interfaces with
// simple methods. Structured data crosses as JSON strings.
//
// Every operation returns a *Reply. A Reply with an empty Code is a success. Shells switch on Code,
// never on Message, which is for logs only.
package bridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"github.com/Omasiv/app/core/account"
	"github.com/Omasiv/app/core/library"
	"github.com/Omasiv/app/core/notes"
	"unicode/utf8"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/atprotosite"
	"github.com/Omasiv/app/core/bluesky"
	"github.com/Omasiv/app/core/clip"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/conversation"
	"github.com/Omasiv/app/core/devto"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/fediversepost"
	"github.com/Omasiv/app/core/maps"
	"github.com/Omasiv/app/core/media"
	"github.com/Omasiv/app/core/micropub"
	"github.com/Omasiv/app/core/publish"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/search"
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
	// DetailJSON carries the fields a list needs, as JSON. For "conflict" it is {"paths":[{path, mine, theirs}]};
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
	if code := productCode(err); code != "" {
		r.Code = code
		return r
	}
	var ec *content.ConflictError
	if errors.As(err, &ec) {
		r.Code = wire.CodeEntryConflict
		r.Path = ec.Path
		r.DetailJSON = encode(wire.EntryConflictDetail{Kind: ec.Kind})
		return r
	}
	if errors.Is(err, site.ErrDraftMoved) {
		r.Code = wire.CodeDraftMoved
		return r
	}
	if errors.Is(err, content.ErrNoDataFile) {
		r.Code = wire.CodeNotFound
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
		r.DetailJSON = encode(wire.ConflictDetail{Paths: pathChoices(c.Paths)})
	case errors.As(err, &sc):
		d := wire.SyncDetail{Drafts: []wire.DraftDetail{}}
		for _, dc := range sc.Drafts {
			d.Drafts = append(d.Drafts, wire.DraftDetail{Draft: dc.Draft, Paths: pathChoices(dc.Paths)})
		}
		r.DetailJSON = encode(d)
	}
	return r
}

// pathChoices turns conflicting paths into what the shell shows: each path with both of its versions.
func pathChoices(ps []site.PathConflict) []wire.PathChoice {
	out := make([]wire.PathChoice, 0, len(ps))
	for _, p := range ps {
		out = append(out, wire.PathChoice{
			Path:   p.Path,
			Mine:   versionOf(p.Mine, p.MineExists),
			Theirs: versionOf(p.Theirs, p.TheirsExists),
			Token:  p.Token,
		})
	}
	return out
}

// maxVersionText is the longest text version the bridge sends; a longer one is cut, and says so.
const maxVersionText = 64 << 10

// versionOf describes one side of a path. Binary content (a NUL byte, or bytes that are not UTF-8) is not sent
// as text.
func versionOf(b []byte, exists bool) wire.PathVersion {
	v := wire.PathVersion{Exists: exists, Size: len(b)}
	if !exists {
		return v
	}
	if bytes.IndexByte(b, 0) >= 0 || !utf8.Valid(b) {
		v.Binary = true
		return v
	}
	if len(b) > maxVersionText {
		cut := maxVersionText
		for cut > 0 && !utf8.Valid(b[:cut]) {
			cut-- // do not split a character
		}
		v.Text, v.Truncated = string(b[:cut]), true
		return v
	}
	v.Text = string(b)
	return v
}

func encode(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	return string(b)
}

// productCode maps the sentinel errors of the product layers (Bluesky, sign-in) to their codes, "" for none.
func productCode(err error) string {
	switch {
	case errors.Is(err, conversation.ErrLikes):
		return wire.CodeLikesNotAllowed
	case errors.Is(err, conversation.ErrClosed):
		return wire.CodeRepliesOff
	case errors.Is(err, conversation.ErrGone):
		return wire.CodeNotFound
	case errors.Is(err, conversation.ErrInvalid):
		return wire.CodeInvalid
	case errors.Is(err, conversation.ErrSignedOut):
		return wire.CodeSignedOut
	case errors.Is(err, bluesky.ErrSignedOut), errors.Is(err, atprotosite.ErrSignedOut), errors.Is(err, atproto.ErrSessionRefused):
		return wire.CodeSignedOut
	case errors.Is(err, bluesky.ErrWrongAccount):
		return wire.CodeWrongAccount
	case errors.Is(err, publish.ErrDraft):
		return wire.CodeDraftPending
	case errors.Is(err, publish.ErrOff):
		return wire.CodeFeatureOff
	case errors.Is(err, atprotosite.ErrOff):
		return wire.CodeFeatureOff
	case errors.Is(err, atprotosite.ErrOn):
		return wire.CodeAlreadyExists
	case errors.Is(err, bluesky.ErrDraft):
		return wire.CodeDraftPending
	case errors.Is(err, bluesky.ErrAlreadyPosted):
		return wire.CodeAlreadyPosted
	case errors.Is(err, bluesky.ErrOff):
		return wire.CodeFeatureOff
	case errors.Is(err, bluesky.ErrCollectionOff):
		return wire.CodeCollectionOff
	case errors.Is(err, bluesky.ErrSettings):
		return wire.CodeInvalidSettings
	case errors.Is(err, bluesky.ErrReadOnly):
		return wire.CodeReadOnly
	case errors.Is(err, micropub.ErrSignedOut), errors.Is(err, micropub.ErrUnauthorized):
		return wire.CodeSignedOut
	case errors.Is(err, micropub.ErrWrongEndpoint):
		return wire.CodeWrongEndpoint
	case errors.Is(err, micropub.ErrCollectionOff):
		return wire.CodeCollectionOff
	case errors.Is(err, micropub.ErrAlreadyPosted):
		return wire.CodeAlreadyPosted
	case errors.Is(err, micropub.ErrDraft):
		return wire.CodeDraftPending
	case errors.Is(err, micropub.ErrReadOnly):
		return wire.CodeReadOnly
	case errors.Is(err, micropub.ErrNotLinked):
		return wire.CodeNotLinked
	case errors.Is(err, micropub.ErrOff):
		return wire.CodeFeatureOff
	case errors.Is(err, micropub.ErrSettings):
		return wire.CodeInvalidSettings
	case errors.Is(err, maps.ErrNotFound):
		return wire.CodeNotFound
	case errors.Is(err, maps.ErrReadOnly):
		return wire.CodeReadOnly
	case errors.Is(err, maps.ErrStale):
		return wire.CodeStale
	case errors.Is(err, maps.ErrExists):
		return wire.CodeAlreadyExists
	case errors.Is(err, reader.ErrDuplicate):
		return wire.CodeAlreadyExists
	case errors.Is(err, reader.ErrAddress), errors.Is(err, reader.ErrSignedInOnly):
		return wire.CodeInvalid
	case errors.Is(err, reader.ErrOPML):
		return wire.CodeInvalid
	case errors.Is(err, reader.ErrNoFeed):
		return wire.CodeNotFound
	case errors.Is(err, errNotHNItem):
		return wire.CodeInvalid
	case errors.Is(err, library.ErrNoteNotFound):
		return wire.CodeNotFound
	case errors.Is(err, library.ErrNoteStale):
		return wire.CodeStale
	case errors.Is(err, library.ErrNoteReadOnly), errors.Is(err, notes.ErrUnsupportedVersion):
		return wire.CodeReadOnly
	case errors.Is(err, library.ErrSyncStale):
		return wire.CodeStale
	case errors.Is(err, library.ErrSyncChoice):
		return wire.CodeInvalid
	case errors.Is(err, library.ErrSavedNotFound):
		return wire.CodeNotFound
	case errors.Is(err, library.ErrSavedURL):
		return wire.CodeInvalid
	case errors.Is(err, library.ErrExtractionOperationConflict):
		return wire.CodeConflict
	case errors.Is(err, library.ErrOperationInvalid), errors.Is(err, notes.ErrUnclosedFence), errors.Is(err, notes.ErrInvalidSelection):
		return wire.CodeInvalid
	case errors.Is(err, library.ErrNoteInvalid), errors.Is(err, notes.ErrInvalidDocument), errors.Is(err, notes.ErrInvalidID):
		return wire.CodeInvalid
	case errors.Is(err, account.ErrNotSet), errors.Is(err, account.ErrNoBranch):
		return wire.CodeNotFound
	case errors.Is(err, account.ErrAlreadySet), errors.Is(err, account.ErrOnDisk):
		return wire.CodeAlreadyExists
	case errors.Is(err, account.ErrNoRemote), errors.Is(err, account.ErrDeviceOnly):
		return wire.CodeInvalid
	case errors.Is(err, clip.ErrNoContent):
		return wire.CodeNotFound
	case errors.Is(err, clip.ErrNotHTML), errors.Is(err, clip.ErrTooLarge):
		return wire.CodeInvalid
	case errors.Is(err, reader.ErrNoSource):
		return wire.CodeNotFound
	case errors.Is(err, reader.ErrOptions):
		return wire.CodeInvalid
	case errors.Is(err, search.ErrQuery):
		return wire.CodeInvalid
	case errors.Is(err, maps.ErrInvalid):
		return wire.CodeInvalid
	case errors.Is(err, media.ErrInUse):
		return wire.CodeInUse
	case errors.Is(err, media.ErrUsageUnknown):
		return wire.CodeUsageUnknown
	case errors.Is(err, media.ErrMetadataChanged):
		return wire.CodeStale
	case errors.Is(err, media.ErrLFS):
		return wire.CodeLFSRefused
	case errors.Is(err, media.ErrNoStorage):
		return wire.CodeNoStorage
	case errors.Is(err, devto.ErrSignedOut), errors.Is(err, devto.ErrUnauthorized):
		return wire.CodeSignedOut
	case errors.Is(err, devto.ErrWrongAccount):
		return wire.CodeWrongAccount
	case errors.Is(err, devto.ErrCollectionOff):
		return wire.CodeCollectionOff
	case errors.Is(err, devto.ErrAlreadyPosted):
		return wire.CodeAlreadyPosted
	case errors.Is(err, devto.ErrDraft):
		return wire.CodeDraftPending
	case errors.Is(err, devto.ErrReadOnly):
		return wire.CodeReadOnly
	case errors.Is(err, devto.ErrNotLinked):
		return wire.CodeNotLinked
	case errors.Is(err, devto.ErrOff):
		return wire.CodeFeatureOff
	case errors.Is(err, devto.ErrSettings):
		return wire.CodeInvalidSettings
	case errors.Is(err, fediverse.ErrRedirectRefused):
		return wire.CodeRedirectRefused
	case errors.Is(err, fediverse.ErrUnauthorized):
		return wire.CodeSignedOut
	case errors.Is(err, fediversepost.ErrSignedOut):
		return wire.CodeSignedOut
	case errors.Is(err, fediversepost.ErrWrongAccount):
		return wire.CodeWrongAccount
	case errors.Is(err, fediversepost.ErrDraft):
		return wire.CodeDraftPending
	case errors.Is(err, fediversepost.ErrAlreadyPosted):
		return wire.CodeAlreadyPosted
	case errors.Is(err, fediversepost.ErrOff), errors.Is(err, fediversepost.ErrSettingsOff):
		return wire.CodeFeatureOff
	case errors.Is(err, fediversepost.ErrCollectionOff):
		return wire.CodeCollectionOff
	case errors.Is(err, fediversepost.ErrReadOnly):
		return wire.CodeReadOnly
	case errors.Is(err, fediversepost.ErrSettings):
		return wire.CodeInvalidSettings
	}
	return ""
}
