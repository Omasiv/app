package bridge

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/wire"
	"github.com/go-git/go-git/v5/plumbing"
)

var (
	// errMarkDraft: the entry has a draft, which would carry the old frontmatter back on publish.
	errMarkDraft = errors.New("the post has unpublished changes; publish or discard them first")
	// errMarkReadOnly: the entry's frontmatter can't take the change (JSON frontmatter, for one).
	errMarkReadOnly = errors.New("this post's frontmatter can't be changed here")
)

// CrossPostMark changes how one published entry stands with one cross-post destination (ADR 0204), straight on the
// publish branch as posting does, and pushes it. change is:
//   - skip: `crosspost: {dest: false}`, so the entry is not posted there automatically (ADR 0056);
//   - unskip: removes that, and the crosspost key when nothing is left in it;
//   - unlink: removes the link to the entry's post there, so it can be posted again. The post itself is not touched.
//
// Only those keys change. A change that is already so writes nothing. An entry with a draft is refused (draftPending).
func CrossPostMark(dir, branch, prefix, username, token, collection, path, dest, change, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	key, err := linkKey(st.sch, dest)
	if err != nil {
		return failureReply(err)
	}
	col, err := content.CollectionNamed(st.sch.Collections, collection)
	if err != nil {
		return failureReply(err)
	}
	cp, err := content.CheckPath(col, path)
	if err != nil {
		return failureReply(err)
	}
	if st.snap.Touched(cp) {
		return &Reply{Code: wire.CodeDraftPending, Message: errMarkDraft.Error()}
	}
	if err := st.snap.Ensure(cp); err != nil {
		return failureReply(err)
	}
	b, err := fs.ReadFile(st.snap.Main, cp)
	if err != nil {
		return failureReply(&repo.Error{Code: repo.CodeNotFound, Err: err})
	}
	doc, err := frontmatter.Parse(b)
	if err != nil {
		return failureReply(err)
	}
	fields := doc.Fields()
	var msg string
	switch change {
	case "unlink":
		if _, ok := fields[key]; !ok {
			return &Reply{}
		}
		err, msg = doc.Delete(key), fmt.Sprintf("Remove the entry's link to its %s post", dest)
	case "skip", "unskip":
		skips := map[string]any{}
		if m, ok := fields[schema.CrosspostKey].(map[string]any); ok {
			for k, v := range m {
				skips[k] = v
			}
		}
		_, had := skips[dest]
		if change == "skip" {
			if v, ok := skips[dest].(bool); ok && !v {
				return &Reply{}
			}
			skips[dest] = false
			msg = fmt.Sprintf("Don't post the entry to %s", dest)
		} else {
			if !had {
				return &Reply{}
			}
			delete(skips, dest)
			msg = fmt.Sprintf("Let the entry be posted to %s", dest)
		}
		if len(skips) == 0 {
			err = doc.Delete(schema.CrosspostKey)
		} else {
			err = doc.SetPreservingComments(schema.CrosspostKey, skips)
		}
	default:
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("no change %q (skip, unskip or unlink)", change)})
	}
	if err != nil {
		return &Reply{Code: wire.CodeReadOnly, Message: fmt.Sprintf("%s: %v", errMarkReadOnly, err)}
	}
	hash, err := st.s.CommitPublished(context.Background(), plumbing.NewHash(st.snap.Rev),
		[]repo.Change{{Path: cp, Content: doc.Bytes()}}, msg, signature(name, email))
	if errors.Is(err, site.ErrPublishMoved) {
		return &Reply{Code: wire.CodeStale, Message: "the site changed since the post was read; read it again"}
	}
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Path: cp, Value: hash.String()}
}

// linkKey is the frontmatter key that holds an entry's link to its post at dest.
func linkKey(sc schema.Schema, dest string) (string, error) {
	var key string
	switch dest {
	case "bluesky":
		if sc.Bluesky != nil {
			key = sc.Bluesky.Key
		}
	case "fediverse":
		if sc.Fediverse != nil {
			key = sc.Fediverse.Key
		}
	case "micropub":
		if sc.Micropub != nil {
			key = sc.Micropub.Key
		}
	case "devto":
		if sc.Devto != nil {
			key = sc.Devto.Key
		}
	}
	if key == "" {
		return "", &repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("the site does not post to %q", dest)}
	}
	return key, nil
}
