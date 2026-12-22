package bridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// MediaDraft is the draft that changes a site's media targets (ADR 0202).
const MediaDraft = "site-files/media"

// MediaSettings is the Media settings page's start (ADR 0202): the schema's source and the site's media targets, the
// ones guessed from its folders included. Nothing is written.
func MediaSettings(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	media := st.sch.Media
	if media == nil {
		media = []schema.Media{}
	}
	return &Reply{Value: encode(wire.MediaSchema{
		Source: string(st.sch.Source), Media: encode(media), DefaultMaxWidth: schema.DefaultMaxWidth,
	})}
}

// SaveMediaSettings writes the site's media targets to omasiv.yml in the site-files/media draft. opened is the targets
// the page opened with (as MediaSettings gave them), and must still match the site or the save is stale. media is the
// new list; the first is the default for new pictures. Only the media key of omasiv.yml changes. Nothing is written
// when the targets are unchanged.
func SaveMediaSettings(dir, branch, prefix, username, token, opened, media, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	var was, next []schema.Media
	if err := json.Unmarshal([]byte(opened), &was); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	if !sameJSON(was, st.sch.Media) {
		return failureReply(&repo.Error{Code: repo.CodeStale, Err: errors.New("the site's media changed since it was opened")})
	}
	if err := json.Unmarshal([]byte(media), &next); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	var existing []byte
	if st.sch.Source == schema.SourceOmasiv {
		if err := st.snap.Ensure(omasivConfig); err != nil {
			return failureReply(err)
		}
		if existing, err = fs.ReadFile(st.snap.Main, omasivConfig); err != nil {
			return failureReply(err)
		}
	}
	out, err := schema.WriteMedia(existing, st.sch.Collections, next)
	if err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	if existing != nil && bytes.Equal(out, existing) {
		return &Reply{}
	}
	hash, err := st.s.Save(MediaDraft, []repo.Change{{Path: omasivConfig, Content: out}}, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Draft: MediaDraft, Value: hash.String()}
}

// sameJSON compares two values by their JSON, as the page sees them; null and an empty list are the same.
func sameJSON[T any](a, b []T) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	x, err1 := json.Marshal(a)
	y, err2 := json.Marshal(b)
	return err1 == nil && err2 == nil && bytes.Equal(x, y)
}
