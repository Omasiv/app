// Package myposts makes one list of the posts of the user's own accounts on Bluesky and the fediverse, with one row for the
// posts that an entry of a site made (ADR 0255). It asks no network: the caller reads the pages and the entries' links. Only how
// many replies were seen is kept, by Store.
package myposts

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/Omasiv/app/core/bluesky"
)

// The networks, as the bridge names them.
const (
	Bluesky   = "bluesky"
	Fediverse = "fediverse"
)

// From chooses posts by where they were made.
type From string

const (
	Anywhere  From = ""
	Omasiv    From = "omasiv"    // an entry on this device links to it
	Elsewhere From = "elsewhere" // no entry does
)

// Post is one of the user's posts as its network gave it. Key is unique over all networks and servers.
type Post struct {
	Key, URL               string
	At                     time.Time
	Replies, Likes, Boosts int
}

// Page is one page of an account's posts. Read is when it was read, Oldest the time of its last entry, and More says that the
// account has older ones.
type Page struct {
	Account Account
	Posts   []Post
	Read    time.Time
	Oldest  time.Time
	More    bool
}

// Account is a network and who the account is there.
type Account struct{ Network, ID string }

// Link is a post that an entry of a site links to. Keys are all the names it may go by.
type Link struct {
	Site, Collection, Path, Title string
	Keys                          []string
}

// Filter chooses the rows. No accounts is all of them; a Site takes only the posts its entries made.
type Filter struct {
	Accounts []Account
	From     From
	Site     string
}

// Row is an entry's posts, or one post from elsewhere, whose Site is "". Posts are the keys of those that were read, newest first, and
// the counts are theirs together. New is how many replies were not seen yet.
type Row struct {
	Key                           string
	Site, Collection, Path, Title string
	At                            time.Time
	Posts                         []string
	Replies, Likes, Boosts, New   int
}

// List is the rows, newest first. Older posts can still come after Until; it is zero when nothing is missing. New is how many
// of the accounts' posts have new replies, whatever the rest of the filter.
type List struct {
	Rows  []Row
	Until time.Time
	New   int
}

// PostKey is the Key of a post: its at:// address on Bluesky, or its server and its ID there on the fediverse. "" without an ID.
func PostKey(network, server, id string) string {
	switch {
	case id == "":
		return ""
	case network == Bluesky:
		return id
	}
	return strings.ToLower(strings.TrimRight(server, "/")) + "|" + id
}

// LinkKeys are the names a link in an entry gives its post: its key, and its web address for an entry that has no more.
func LinkKeys(network, server, id, address string) []string {
	var out []string
	for _, k := range []string{PostKey(network, server, id), webKey(address)} {
		if k != "" {
			out = append(out, k)
		}
	}
	return out
}

func webKey(address string) string {
	if address == "" {
		return ""
	}
	return "web|" + strings.TrimRight(address, "/")
}

// names are what a link may call the post.
func (p Post) names() []string {
	// A Bluesky address may have the handle or the DID in it.
	return []string{p.Key, webKey(p.URL), webKey(bluesky.PostAddress(p.Key))}
}

// Make joins the pages with the links. An account's pages are in the order they were read. fresh says how many of a post's
// replies are new.
func Make(pages []Page, links []Link, f Filter, fresh func(Account, Post, time.Time) int) List {
	if len(f.Accounts) > 0 {
		pages = slices.DeleteFunc(slices.Clone(pages), func(p Page) bool { return !slices.Contains(f.Accounts, p.Account) })
	}
	entries := map[string]*Link{}
	links = slices.Clone(links)
	slices.SortStableFunc(links, func(a, b Link) int { return cmp.Or(cmp.Compare(a.Site, b.Site), cmp.Compare(a.Path, b.Path)) })
	for i := range links {
		for _, k := range links[i].Keys {
			if entries[k] == nil {
				entries[k] = &links[i]
			}
		}
	}

	type found struct {
		Post
		fresh int
	}
	posts := map[string]found{}
	last := map[Account]Page{}
	for _, page := range pages {
		last[page.Account] = page
		for _, p := range page.Posts {
			posts[p.Key] = found{p, fresh(page.Account, p, page.Read)}
		}
	}
	// A busy account's pages reach less far back. Before the end of any of them, a post of it could be missing.
	var out List
	for _, page := range last {
		if page.More && page.Oldest.After(out.Until) {
			out.Until = page.Oldest
		}
	}

	newest := make([]found, 0, len(posts))
	for _, p := range posts {
		newest = append(newest, p)
	}
	slices.SortFunc(newest, func(a, b found) int { return cmp.Or(b.At.Compare(a.At), cmp.Compare(a.Key, b.Key)) })
	at := map[string]int{}
	var rows []Row
	for _, p := range newest {
		row := Row{Key: p.Key, At: p.At}
		for _, name := range p.names() {
			if e := entries[name]; name != "" && e != nil {
				row = Row{Key: "entry|" + e.Site + "|" + e.Path, Site: e.Site, Collection: e.Collection, Path: e.Path, Title: e.Title, At: p.At}
				break
			}
		}
		i, ok := at[row.Key]
		if !ok {
			i = len(rows)
			at[row.Key], rows = i, append(rows, row)
		}
		r := &rows[i]
		r.Posts = append(r.Posts, p.Key)
		r.Replies, r.Likes, r.Boosts, r.New = r.Replies+p.Replies, r.Likes+p.Likes, r.Boosts+p.Boosts, r.New+p.fresh
	}
	for _, r := range rows {
		if r.At.Before(out.Until) {
			continue
		}
		if r.New > 0 {
			out.New++
		}
		if (f.From == Omasiv && r.Site == "") || (f.From == Elsewhere && r.Site != "") || (f.Site != "" && r.Site != f.Site) {
			continue
		}
		out.Rows = append(out.Rows, r)
	}
	return out
}
