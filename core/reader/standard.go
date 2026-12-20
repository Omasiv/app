package reader

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/atproto"
)

const (
	pubCollection = "site.standard.publication"
	docCollection = "site.standard.document"
)

// Resolver finds an atproto account's DID and server. atproto.Client is one.
type Resolver interface {
	ResolveHandle(ctx context.Context, handle string) (atproto.Identity, error)
	ResolveDID(ctx context.Context, did string) (atproto.Identity, error)
}

type blobRef struct {
	Ref struct {
		Link string `json:"$link"`
	} `json:"ref"`
}

// address is where the account's server has the file; "" when there is none.
func (b blobRef) address(id atproto.Identity) string {
	if b.Ref.Link == "" {
		return ""
	}
	return id.PDS + "/xrpc/com.atproto.sync.getBlob?" + url.Values{"did": {id.DID}, "cid": {b.Ref.Link}}.Encode()
}

type publication struct {
	Name string  `json:"name"`
	URL  string  `json:"url"`
	Icon blobRef `json:"icon"`
}

func (f *Fetcher) resolve(ctx context.Context, actor string) (atproto.Identity, error) {
	if f.Resolver == nil {
		return atproto.Identity{}, errors.New("no way to look up an atproto account")
	}
	find := f.Resolver.ResolveHandle
	if strings.HasPrefix(actor, "did:") {
		find = f.Resolver.ResolveDID
	}
	id, err := find(ctx, actor)
	if err != nil {
		return atproto.Identity{}, fmt.Errorf("could not look up %s: %w", actor, err)
	}
	id.PDS = strings.TrimRight(id.PDS, "/")
	return id, nil
}

func (f *Fetcher) publication(ctx context.Context, id atproto.Identity, rkey string) (publication, error) {
	var out struct {
		Value publication `json:"value"`
	}
	q := url.Values{"repo": {id.DID}, "collection": {pubCollection}, "rkey": {rkey}}
	err := f.getJSON(ctx, id.PDS+"/xrpc/com.atproto.repo.getRecord?"+q.Encode(), &out)
	return out.Value, err
}

// findPublication is the publication at address, at://<account>/site.standard.publication/<key>.
func (f *Fetcher) findPublication(ctx context.Context, address string) (Candidate, error) {
	actor, rest := atAddress(address)
	rkey, ok := strings.CutPrefix(rest, pubCollection+"/")
	if actor == "" || !ok || rkey == "" {
		return Candidate{}, ErrNoFeed
	}
	id, err := f.resolve(ctx, actor)
	if err != nil {
		return Candidate{}, err
	}
	pub, err := f.publication(ctx, id, rkey)
	if err != nil {
		return Candidate{}, notThere(err)
	}
	return Candidate{
		Kind: KindStandard, URL: atproto.RecordURI(id.DID, pubCollection, rkey), Title: firstNonEmpty(clean(pub.Name), actor),
	}, nil
}

// standard is the newest documents of one publication, or of all of an account's when the address names only the account.
func (f *Fetcher) standard(ctx context.Context, s Source) (Result, error) {
	actor, rest := atAddress(s.URL)
	id, err := f.resolve(ctx, actor)
	if err != nil {
		return Result{}, err
	}
	var res Result
	pubs := map[string]publication{}
	followed := ""
	if rkey, ok := strings.CutPrefix(rest, pubCollection+"/"); ok {
		followed = atproto.RecordURI(id.DID, pubCollection, rkey)
		pub, err := f.publication(ctx, id, rkey)
		if err != nil {
			return Result{}, fmt.Errorf("the publication could not be read: %w", err)
		}
		pubs[followed] = pub
		res.Title, res.SiteURL, res.Icon = clean(pub.Name), webAddress(pub.URL), pub.Icon.address(id)
	}
	var list struct {
		Records []struct {
			URI   string `json:"uri"`
			Value struct {
				Site        string  `json:"site"`
				Title       string  `json:"title"`
				Path        string  `json:"path"`
				Description string  `json:"description"`
				Text        string  `json:"textContent"`
				PublishedAt string  `json:"publishedAt"`
				Cover       blobRef `json:"coverImage"`
			} `json:"value"`
		} `json:"records"`
	}
	// The server gives the newest first. "reverse" would give the oldest.
	q := url.Values{"repo": {id.DID}, "collection": {docCollection}, "limit": {fmt.Sprint(atPage)}}
	if err := f.getJSON(ctx, id.PDS+"/xrpc/com.atproto.repo.listRecords?"+q.Encode(), &list); err != nil {
		return Result{}, err
	}
	for _, r := range list.Records {
		v := r.Value
		if followed != "" && v.Site != followed {
			continue
		}
		pub, known := pubs[v.Site]
		if !known {
			// A document can name its site by a web address, with no publication.
			pub.URL = webAddress(v.Site)
			if did, collection, rkey, err := atproto.ParseRecordURI(v.Site); err == nil && did == id.DID && collection == pubCollection {
				if pub, err = f.publication(ctx, id, rkey); err != nil {
					return Result{}, fmt.Errorf("a publication could not be read: %w", err)
				}
			}
			pubs[v.Site] = pub
		}
		link := webAddress(pub.URL)
		if link != "" && v.Path != "" {
			link = strings.TrimRight(link, "/") + "/" + strings.TrimLeft(v.Path, "/")
		}
		res.Items = append(res.Items, Item{
			ID: r.URI, Title: clean(v.Title), URL: link, Author: clean(pub.Name), Published: parseTime(v.PublishedAt),
			Summary: shorten(firstNonEmpty(v.Description, v.Text), 280),
			Content: plainDocument(firstNonEmpty(v.Text, v.Description)),
			Image:   v.Cover.address(id),
		})
	}
	sort.SliceStable(res.Items, func(i, j int) bool { return res.Items[i].Published.After(res.Items[j].Published) })
	if res.Title == "" {
		res.Title = actor
	}
	return res, nil
}

// plainDocument is a document's plain text, which has a line for each paragraph.
func plainDocument(text string) string {
	return paragraphs(strings.Split(strings.ReplaceAll(escapeLines(escapeMD(text)), "  \n", "\n"), "\n"))
}
