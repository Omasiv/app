package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/conversation"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/myposts"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// My Posts (ADR 0255): the posts of the user's own accounts, with one row for those an entry made. The shell reads the pages and
// each site's links, keeps them while the app runs, and passes them to MyPostsList. file has how many replies were seen.

// MyPostsPage reads one page of an account's own posts, as a wire.MyPostsPage. network is "bluesky" or "fediverse", and account is who
// the shell knows it as: on Bluesky its DID, which is read without a sign-in. The fediverse needs the server's address and
// the token. from is the Next of the page before, "" for the first.
func MyPostsPage(network, account, server, token, from string) *Reply {
	ctx := context.Background()
	now := time.Now()
	var got reader.OwnPage
	var err error
	switch network {
	case myposts.Bluesky:
		if !strings.HasPrefix(account, "did:") {
			return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("not a Bluesky account: " + account)})
		}
		f := readerFetcher(false)
		got, err = reader.BlueskyOwn(ctx, func(ctx context.Context, q url.Values, out any) error {
			return f.AskAppView(ctx, "app.bsky.feed.getAuthorFeed", q, out)
		}, account, from)
	case myposts.Fediverse:
		got, err = fediverseOwn(ctx, fediverseProvider(server, token), from)
	default:
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("no posts to list on " + network)})
	}
	if err != nil {
		return failureReply(err)
	}
	out := wire.MyPostsPage{
		Network: network, Account: account, Posts: make([]wire.MyPost, 0, len(got.Posts)), Next: got.Next,
		// The posts' times have no fraction either, so that the last one is not after the end.
		Oldest: stamp(got.Oldest.Truncate(time.Second)), Read: stamp(now),
	}
	for _, p := range got.Posts {
		p.ID = myposts.PostKey(network, server, p.Ref)
		out.Posts = append(out.Posts, wire.MyPost{
			Item: readerItemWire(reader.ItemView{Item: p.Item}), Replies: p.Answers, Likes: p.Likes, Boosts: p.Boosts,
		})
	}
	return &Reply{Value: encode(out)}
}

// fediverseOwn reads a page of the account's posts. Next also has the account's ID, so that only the first page asks for it.
func fediverseOwn(ctx context.Context, p fediverse.Provider, from string) (reader.OwnPage, error) {
	if p == nil {
		return reader.OwnPage{}, conversation.ErrSignedOut
	}
	id, from, _ := strings.Cut(from, " ")
	if id == "" {
		me, err := p.Verify(ctx)
		if err != nil {
			return reader.OwnPage{}, err
		}
		id = me.ID
	}
	got, err := reader.FediverseOwn(ctx, func(ctx context.Context, q url.Values, out any) error {
		return p.Statuses(ctx, id, q, out)
	}, from)
	if got.Next != "" {
		got.Next = id + " " + got.Next
	}
	return got, err
}

// MyPostsLinks lists the Bluesky and fediverse posts that the site's published entries link to, as []wire.MyPostsLink. It reads every entry
// of the collections that are set up to post there, also when they no longer do, and fetches those this device does not have.
func MyPostsLinks(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	return myPostsLinks(st)
}

// MyPostsLinksHere is MyPostsLinks from what is on this device, without the network, for a look in the background (ADR 0259). An entry
// that is not here is left out.
func MyPostsLinksHere(dir, branch, prefix string) *Reply {
	s, err := openRead(dir, branch, prefix, "", "")
	if err != nil {
		return failureReply(err)
	}
	snap, err := content.Local(s)
	if err != nil {
		return failureReply(err)
	}
	sch, err := schema.Load(snap.Main)
	if err != nil {
		return failureReply(err)
	}
	return myPostsLinks(readState{s, snap, sch})
}

func myPostsLinks(st readState) *Reply {
	out := []wire.MyPostsLink{}
	for _, c := range st.sch.Collections {
		b, f := st.sch.Bluesky, st.sch.Fediverse
		if b != nil && b.Collections[c.Name].Post == "" {
			b = nil
		}
		if f != nil && f.Collections[c.Name].Post == "" {
			f = nil
		}
		if b == nil && f == nil {
			continue
		}
		entries, err := readableEntries(st, c)
		if err != nil {
			return failureReply(err)
		}
		for _, e := range entries {
			if e.DraftOnly {
				continue
			}
			path, fields, err := entryFields(st.snap, st.sch, c.Name, e.Ref.Path)
			if err != nil {
				continue // an entry that can't be read has no link to follow
			}
			link := func(keys []string) {
				if len(keys) > 0 {
					out = append(out, wire.MyPostsLink{Collection: c.Name, Path: path, Title: content.TitleOf(fields, ""), Keys: keys})
				}
			}
			if b != nil {
				link(myposts.LinkKeys(myposts.Bluesky, "", content.LinkField(fields, b.Key, "uri"), content.LinkField(fields, b.Key, "url")))
			}
			if f != nil {
				server := content.LinkField(fields, f.Key, "instance")
				if server == "" {
					server = f.Instance
				}
				link(myposts.LinkKeys(myposts.Fediverse, server, content.LinkField(fields, f.Key, "id"), content.LinkField(fields, f.Key, "url")))
			}
		}
	}
	return &Reply{Value: encode(out)}
}

// readableEntries lists a collection's entries, newest first, and makes those on the publish branch readable.
func readableEntries(st readState, c schema.Collection) ([]content.Summary, error) {
	// Listing takes titles and dates only from files that are here: fetch what is listed, and list again.
	first, err := content.Entries(st.snap, c, 0)
	if err != nil {
		return nil, err
	}
	var paths []string
	for _, e := range first.Entries {
		if !e.DraftOnly {
			paths = append(paths, e.Ref.Path)
		}
	}
	if err := st.snap.Ensure(paths...); err != nil {
		return nil, err
	}
	list, err := content.Entries(st.snap, c, 0)
	return list.Entries, err
}

// MyPostsList makes the rows of a wire.MyPostsQuery, as a wire.MyPostsList. The list also comes with a code, when how many replies
// were seen could not be kept.
func MyPostsList(file, queryJSON string) *Reply {
	var q wire.MyPostsQuery
	if err := json.Unmarshal([]byte(queryJSON), &q); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	pages, links := myPostsRead(q)
	f := myposts.Filter{From: myposts.From(q.From), Site: q.Site}
	for _, a := range q.Accounts {
		f.Accounts = append(f.Accounts, myposts.Account{Network: a.Network, ID: a.Account})
	}
	got, err := myposts.Store{Path: file}.List(pages, links, f, time.Now())
	out := wire.MyPostsList{Rows: make([]wire.MyPostsRow, 0, len(got.Rows)), Until: stamp(got.Until), New: got.New}
	for _, r := range got.Rows {
		out.Rows = append(out.Rows, myPostsRow(r))
	}
	r := failureReply(err)
	r.Value = encode(out)
	return r
}

func myPostsRow(r myposts.Row) wire.MyPostsRow {
	return wire.MyPostsRow{
		Key: r.Key, Site: r.Site, Collection: r.Collection, Path: r.Path, Title: r.Title, At: r.At.UTC().Format(time.RFC3339),
		Posts: r.Posts, Replies: r.Replies, Likes: r.Likes, Boosts: r.Boosts, New: r.New,
	}
}

// myPostsRead is the pages and the links of a query, as the core has them.
func myPostsRead(q wire.MyPostsQuery) (pages []myposts.Page, links []myposts.Link) {
	for _, p := range q.Pages {
		page := myposts.Page{
			Account: myposts.Account{Network: p.Network, ID: p.Account}, Read: unstamp(p.Read), Oldest: unstamp(p.Oldest), More: p.Next != "",
		}
		for _, v := range p.Posts {
			page.Posts = append(page.Posts, myposts.Post{
				Key: v.Item.ID, URL: v.Item.URL, At: unstamp(v.Item.Published), Replies: v.Replies, Likes: v.Likes, Boosts: v.Boosts,
			})
		}
		pages = append(pages, page)
	}
	for _, s := range q.Sites {
		for _, l := range s.Links {
			links = append(links, myposts.Link{Site: s.Site, Collection: l.Collection, Path: l.Path, Title: l.Title, Keys: l.Keys})
		}
	}
	return pages, links
}

// MyPostsUntold lists the rows with replies that were neither seen nor told of, as []wire.MyPostsUntold (ADR 0259). The query's
// filter is not used. After telling of them the shell calls MyPostsTell.
func MyPostsUntold(file, queryJSON string) *Reply {
	var q wire.MyPostsQuery
	if err := json.Unmarshal([]byte(queryJSON), &q); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	pages, links := myPostsRead(q)
	got, err := myposts.Store{Path: file}.Untold(pages, links, time.Now())
	if err != nil {
		return failureReply(err)
	}
	out := make([]wire.MyPostsUntold, 0, len(got))
	for _, u := range got {
		w := wire.MyPostsUntold{Row: myPostsRow(u.Row)}
		for _, p := range u.Posts {
			w.Posts = append(w.Posts, wire.MyPostsFresh{ID: p.Key, New: p.New})
		}
		out = append(out, w)
	}
	return &Reply{Value: encode(out)}
}

// MyPostsTell keeps that replies were told of. toldJSON is a []wire.MyPostsTold.
func MyPostsTell(file, toldJSON string) *Reply {
	var in []wire.MyPostsTold
	if err := json.Unmarshal([]byte(toldJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	told := make([]myposts.Told, 0, len(in))
	for _, t := range in {
		told = append(told, myposts.Told{
			Account: myposts.Account{Network: t.Network, ID: t.Account}, Key: t.ID, At: unstamp(t.Published), Read: unstamp(t.Read),
			Replies: t.Replies, Own: t.Own,
		})
	}
	return failureReply(myposts.Store{Path: file}.Tell(told))
}

// MyPostsOwnReplies says how many of the fresh newest replies to a post are the account's own, as a number. account, server and
// token are those of MyPostsPage, and id is what the network calls the post. Bluesky is asked without a sign-in.
func MyPostsOwnReplies(network, account, server, token, id string, fresh int) *Reply {
	ctx := context.Background()
	var n int
	var err error
	switch network {
	case myposts.Bluesky:
		n, err = conversation.BlueskyOwn(ctx, readerFetcher(false).AskAppView, account, id, fresh)
	case myposts.Fediverse:
		n, err = (&conversation.Fediverse{Provider: fediverseProvider(server, token)}).Own(ctx, id, fresh)
	default:
		err = &repo.Error{Code: repo.CodeInvalid, Err: errors.New("no replies to read on " + network)}
	}
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(n)}
}

// MyPostsSee marks replies as seen. seenJSON is a []wire.MyPostsSeen.
func MyPostsSee(file, seenJSON string) *Reply {
	var in []wire.MyPostsSeen
	if err := json.Unmarshal([]byte(seenJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	seen := make([]myposts.Seen, 0, len(in))
	for _, s := range in {
		seen = append(seen, myposts.Seen{
			Account: myposts.Account{Network: s.Network, ID: s.Account}, Key: myposts.PostKey(s.Network, s.Server, s.ID), At: unstamp(s.Published), Replies: s.Replies,
		})
	}
	return failureReply(myposts.Store{Path: file}.See(seen, time.Now()))
}

// MyPostsForget drops what is kept of an account that was removed.
func MyPostsForget(file, network, account string) *Reply {
	return failureReply(myposts.Store{Path: file}.Forget(myposts.Account{Network: network, ID: account}))
}

// stamp is a time on the wire with its fraction, "" for none.
func stamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339Nano)
}

func unstamp(s string) time.Time {
	t, _ := time.Parse(time.RFC3339Nano, s)
	return t
}
