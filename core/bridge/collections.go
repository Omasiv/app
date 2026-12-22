package bridge

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"

	"github.com/Omasiv/app/core/collections"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// omasivConfig is the site config the app writes collections to.
const omasivConfig = "omasiv.yml"

// CollectionsDraft is the draft that changes the site's collections (ADR 0090).
const CollectionsDraft = "site-files/collections"

// SaveCollections writes the site's collections as a draft. opened is the collections the editor opened with (JSON, a
// list of schema collections), and must still match the site or the save is stale. edits is the new list (JSON, a list of
// collections.Edit). Nothing is written when the collections are unchanged.
func SaveCollections(dir, branch, prefix, username, token, opened, edits, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	var was []schema.Collection
	if err := json.Unmarshal([]byte(opened), &was); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	if !sameCollections(was, st.sch.Collections) {
		return failureReply(&repo.Error{Code: repo.CodeStale, Err: errors.New("the site's collections changed since they were opened")})
	}
	var es []collections.Edit
	if err := json.Unmarshal([]byte(edits), &es); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	users, err := collections.Users(st.snap.Main, st.snap.Ensure)
	if err != nil {
		return failureReply(err)
	}
	next, err := collections.Check(st.sch.Collections, es, users, st.sch.Media)
	if err != nil {
		return failureReply(err)
	}
	if sameCollections(next, st.sch.Collections) {
		return &Reply{}
	}
	var existing []byte
	if st.sch.Source == schema.SourceOmasiv {
		if err := st.snap.Ensure(omasivConfig); err != nil {
			return failureReply(err)
		}
		existing, err = fs.ReadFile(st.snap.Main, omasivConfig)
		if err != nil {
			return failureReply(err)
		}
	}
	var media []schema.Media
	for _, m := range st.sch.Media {
		if !m.Inferred {
			media = append(media, m)
		}
	}
	out, err := schema.WriteOmasiv(existing, next, media)
	if err != nil {
		return failureReply(err)
	}
	if existing != nil && bytes.Equal(out, existing) {
		return &Reply{}
	}
	hash, err := st.s.Save(CollectionsDraft, []repo.Change{{Path: omasivConfig, Content: out}}, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Draft: CollectionsDraft, Value: hash.String()}
}

// sameCollections compares two lists by their JSON, which is how the editor sees them.
func sameCollections(a, b []schema.Collection) bool {
	x, err1 := json.Marshal(a)
	y, err2 := json.Marshal(b)
	return err1 == nil && err2 == nil && bytes.Equal(x, y)
}

// CollectionDefinitions returns the site's collections with their fields, as JSON: the shape SaveCollections takes as
// opened (ADR 0094). Nothing is written. An empty site returns [].
func CollectionDefinitions(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	cs := st.sch.Collections
	if cs == nil {
		cs = []schema.Collection{}
	}
	return &Reply{Value: encode(cs)}
}

// CollectionSchema is the collections editor's start (ADR 0201): the schema's source, the collections as
// CollectionDefinitions gives them, and the site's media folder names. Nothing is written.
func CollectionSchema(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	cs := st.sch.Collections
	if cs == nil {
		cs = []schema.Collection{}
	}
	out := wire.CollectionSchema{Source: string(st.sch.Source), Collections: encode(cs), Media: []string{},
		Icons: append([]string(nil), schema.Icons...)}
	for _, m := range st.sch.Media {
		out.Media = append(out.Media, m.Name)
	}
	return &Reply{Value: encode(out)}
}
