package bridge

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"github.com/Omasiv/app/core/bluesky"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/devto"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/fediversepost"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/micropub"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/standardsite"
	"github.com/Omasiv/app/core/wire"
)

// CrossPostPreviews is what publishing an entry would send to each destination its collection posts to (ADR 0199), in
// the order Bluesky, the Fediverse, Micropub, dev.to. draft is the draft that holds the entry, read as it will publish;
// "" reads the publish branch. It makes no network call: the Fediverse limit is Mastodon's usual.
func CrossPostPreviews(dir, branch, prefix, username, token, draft, collection, path string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	snap := st.snap
	if draft != "" {
		as, ok := snap.AsPublished(draft)
		if !ok {
			return failureReply(&repo.Error{Code: repo.CodeNotFound, Err: fmt.Errorf("no draft %q", draft)})
		}
		snap = as
	}
	sc, err := schema.Load(snap.Main)
	if err != nil {
		return failureReply(err)
	}
	cp, fields, err := entryFields(snap, sc, collection, path)
	if err != nil {
		return failureReply(err)
	}
	out, err := previewsOf(snap, sc, collection, cp, fields, "", time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(out)}
}

// previewsOf is what each destination of the entry's collection, or only the one named, would be sent.
func previewsOf(snap content.Snapshot, sc schema.Schema, collection, cp string, fields map[string]any, only string, now time.Time) ([]wire.CrossPostPreview, error) {
	out := []wire.CrossPostPreview{}

	if s := sc.Bluesky; s != nil && (only == "" || only == "bluesky") && s.Collections[collection].Post != "" && s.Collections[collection].Post != schema.PostOff {
		p, err := bluesky.Suggest(snap, collection, cp, now)
		if err != nil {
			return nil, err
		}
		var imageProblems []string
		for _, im := range p.Images {
			imageProblems = append(imageProblems, im.Problem)
		}
		out = append(out, wire.CrossPostPreview{
			Dest: "bluesky", Mode: s.Collections[collection].Post, Text: p.Text, Link: p.Link,
			Count: standardsite.Graphemes(p.Text), Limit: p.Limit, Images: len(p.Images), Warnings: problems(imageProblems),
			LinkCard: s.Collections[collection].LinkCard,
			Posted:   cmp.Or(content.LinkField(fields, s.Key, "url"), bluesky.PostAddress(content.LinkField(fields, s.Key, "uri"))),
			PostID:   content.LinkField(fields, s.Key, "uri"),
		})
	}
	if s := sc.Fediverse; s != nil && (only == "" || only == "fediverse") && s.Collections[collection].Post != "" && s.Collections[collection].Post != schema.PostOff {
		p, err := fediversepost.Suggest(context.Background(), nil, snap, collection, cp, now)
		if err != nil {
			return nil, err
		}
		out = append(out, wire.CrossPostPreview{
			Dest: "fediverse", Mode: s.Collections[collection].Post, Text: p.Text, Link: p.Link,
			Count: p.Used, Limit: p.Limit, Images: len(p.Images), Warnings: problems(p.Problems),
			Posted: content.LinkField(fields, s.Key, "url"), PostID: content.LinkField(fields, s.Key, "id"),
			PostElsewhere: elsewhere(content.LinkField(fields, s.Key, "instance"), s.Instance),
		})
	}
	if s := sc.Micropub; s != nil && (only == "" || only == "micropub") && s.Collections[collection].Post != "" && s.Collections[collection].Post != schema.PostOff {
		p, err := micropub.Suggest(snap, collection, cp, now)
		if err != nil {
			return nil, err
		}
		out = append(out, wire.CrossPostPreview{
			Dest: "micropub", Mode: s.Collections[collection].Post, Text: p.Text, Link: p.Link,
			Count: fediverse.CountChars(p.Text, len([]rune(p.Link))), Images: len(p.Images), Warnings: problems(p.Problems),
			Posted: content.LinkField(fields, s.Key, "url"),
		})
	}
	if s := sc.Devto; s != nil && (only == "" || only == "devto") && s.Collections[collection].Post != "" && s.Collections[collection].Post != schema.PostOff {
		p, err := devto.Suggest(snap, collection, cp, now)
		if err != nil {
			return nil, err
		}
		out = append(out, wire.CrossPostPreview{
			Dest: "devto", Mode: s.Collections[collection].Post, Text: p.Title, Link: p.CanonicalURL, Whole: true,
			Draft: !p.Publish, Warnings: problems(p.Warnings), Posted: content.LinkField(fields, s.Key, "url"),
		})
	}
	// Each preview says whether the entry skips its destination.
	skips := schema.CrosspostSkips(fields)
	for i := range out {
		out[i].Skipped = skips[out[i].Dest]
	}
	return out, nil
}

// CrossPostCount counts text edited for one entry as dest counts it: Bluesky in graphemes, the Fediverse with each
// link as 23 characters, Micropub with no limit.
func CrossPostCount(dest, text string) *Reply {
	var c wire.CrossPostCount
	switch dest {
	case "bluesky":
		c = wire.CrossPostCount{Count: standardsite.Graphemes(text), Limit: standardsite.MaxPostGraphemes}
	case "fediverse":
		c = wire.CrossPostCount{Count: fediverse.CountChars(text, fediversepost.DefaultURLChars), Limit: fediversepost.DefaultLimit}
	case "micropub":
		c = wire.CrossPostCount{Count: standardsite.Graphemes(text)}
	default:
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("no text to count for " + dest)})
	}
	return &Reply{Value: encode(c)}
}

// elsewhere is the server a post is on, when it is not the one the settings name; "" otherwise.
func elsewhere(on, settings string) string {
	if on == "" || strings.TrimRight(on, "/") == strings.TrimRight(settings, "/") {
		return ""
	}
	return on
}

// entryFields reads an entry's front matter, at its checked path.
func entryFields(snap content.Snapshot, sc schema.Schema, collection, path string) (string, map[string]any, error) {
	col, err := content.CollectionNamed(sc.Collections, collection)
	if err != nil {
		return "", nil, err
	}
	cp, err := content.CheckPath(col, path)
	if err != nil {
		return "", nil, err
	}
	if err := snap.Ensure(cp); err != nil {
		return "", nil, err
	}
	b, err := fs.ReadFile(snap.Main, cp)
	if err != nil {
		return "", nil, &repo.Error{Code: repo.CodeNotFound, Err: err}
	}
	doc, err := frontmatter.Parse(b)
	if err != nil {
		return "", nil, err
	}
	return cp, doc.Fields(), nil
}

// problems keeps the non-empty warnings, never null.
func problems(in []string) []string {
	out := []string{}
	for _, p := range in {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}
