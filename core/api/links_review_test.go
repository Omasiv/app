package api

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"
)

func scanOne(t *testing.T, body string, extra map[string]*fstest.MapFile) linkScan {
	t.Helper()
	files := map[string]*fstest.MapFile{
		"content/posts/hello.md": entryFile("Hello", "", body),
		"content/posts/other.md": entryFile("Other", "", "## Setup"),
	}
	for k, v := range extra {
		files[k] = v
	}
	return scanTestSite(files, "/posts/{slug}/")
}

func byURL(ls []Link) map[string]Link {
	m := map[string]Link{}
	for _, l := range ls {
		m[l.URL] = l
	}
	return m
}

// Review finding 1: Zola's @/ links point at content files.
func TestScanLinksZolaInternal(t *testing.T) {
	got := scanOne(
		t,
		"[a](@/posts/other.md)\n[b](@/posts/other.md#nope)\n[c](@/posts/missing.md)\n[d](@/posts/other.md#setup)",
		nil,
	)
	m := byURL(got.Internal)
	if _, ok := m["@/posts/other.md"]; ok {
		t.Errorf("an existing @/ link is reported: %+v", m["@/posts/other.md"])
	}
	if l := m["@/posts/other.md#nope"]; l.Status != "anchor" {
		t.Errorf("missing heading: %+v", l)
	}
	if l := m["@/posts/missing.md"]; l.Status != "broken" {
		t.Errorf("missing entry: %+v", l)
	}
	if _, ok := m["@/posts/other.md#setup"]; ok {
		t.Error("an existing heading is reported")
	}
}

// Review findings 2-4: things that look like links and are not.
func TestExtractLinksNotLinks(t *testing.T) {
	for name, body := range map[string]string{
		"footnote":       "text[^1]\n\n[^1]: Node.js is great",
		"double ticks":   "`` [dbl](/posts/missing-dbl/) ``",
		"double ticks 2": "a ``x ` [dbl](/posts/m/) y`` b",
	} {
		if got := extractLinks(body); len(got) != 0 {
			t.Errorf("%s: %+v", name, got)
		}
	}
	for body, want := range map[string]string{
		"see **https://e.test/bold** now": "https://e.test/bold",
		"see _https://e.test/it_ now":     "https://e.test/it",
		"see ~~https://e.test/s~~.":       "https://e.test/s",
	} {
		if got := extractLinks(body); len(got) != 1 || got[0].URL != want {
			t.Errorf("%q: %+v, want %s", body, got, want)
		}
	}
	if got := extractLinks("[ref]: /defs/d/ \"Title\""); len(got) != 1 || got[0].URL != "/defs/d/" {
		t.Errorf("definition: %+v", got)
	}
}

// Review finding 5: files and pages the site build makes are not broken links.
func TestScanLinksGeneratedAndBundleFiles(t *testing.T) {
	got := scanOne(t, strings.Join([]string{
		"[a](/posts/index.xml)", "[b](/posts/page/2/)", "[c](/sitemap.xml)", "[d](/index.xml)", "[e](/robots.txt)",
		"[f](/posts/bundle/diagram.pdf)", "[g](/posts/bundle/missing.pdf)",
	}, "\n"), map[string]*fstest.MapFile{
		"content/posts/bundle/index.md":    entryFile("Bundle", "", "x"),
		"content/posts/bundle/diagram.pdf": {Data: []byte("pdf")},
	})
	m := byURL(got.Internal)
	for _, u := range []string{"/posts/index.xml", "/posts/page/2/", "/sitemap.xml", "/index.xml", "/robots.txt", "/posts/bundle/diagram.pdf"} {
		if l, ok := m[u]; ok {
			t.Errorf("%s is reported: %+v", u, l)
		}
	}
	if l := m["/posts/bundle/missing.pdf"]; l.Status != "broken" {
		t.Errorf("a missing bundle file is still broken: %+v", l)
	}
}

// Review finding 6: ignoring and rechecking while a pass saves must not lose updates.
func TestLinkStoreSharedPerSite(t *testing.T) {
	s := newService(t, t.TempDir())
	if s.linkStoreFor("a") != s.linkStoreFor("a") || s.linkStoreFor("a") == s.linkStoreFor("b") {
		t.Fatal("one store per site expected")
	}
	st := s.linkStoreFor("a")
	var wg sync.WaitGroup
	for i := 0; i < 40; i++ {
		wg.Add(2)
		go func() { defer wg.Done(); _ = st.SetIgnored(fmt.Sprintf("https://i%d.test/", i), true) }()
		go func() {
			defer wg.Done()
			_ = s.linkStoreFor("a").
				PutAll(map[string]linkResult{fmt.Sprintf("https://r%d.test/", i): {Status: "ok", Checked: time.Now()}})
		}()
	}
	wg.Wait()
	res, ign, err := st.Results()
	if err != nil || len(res) != 40 || len(ign) != 40 {
		t.Fatalf("results %d, ignored %d, %v", len(res), len(ign), err)
	}
}

// Review finding 7: a host is local by the address it resolves to, not by its name.
func TestRejectLocalDial(t *testing.T) {
	for addr, local := range map[string]bool{
		"127.0.0.1:80": true, "10.1.2.3:443": true, "192.168.0.9:80": true, "169.254.1.1:80": true, "[::1]:80": true, "0.0.0.0:80": true,
		"93.184.216.34:80": false, "[2606:4700::1]:443": false,
	} {
		err := rejectLocalDial("tcp", addr, nil)
		if (err != nil) != local || (err != nil && !errors.Is(err, errLocalAddress)) {
			t.Errorf("%s: err = %v, want local %v", addr, err, local)
		}
	}
}

func TestCheckURLSkipsNamesThatResolveLocally(t *testing.T) {
	// A public-looking name whose connection goes to a loopback server.
	srv := newLocalServer(t)
	defer srv.Close()
	c := newLinkClient(false)
	tr := c.Transport.(*http.Transport).Clone()
	real := tr.DialContext
	tr.DialContext = func(ctx context.Context, network, _ string) (net.Conn, error) {
		return real(ctx, network, srv.Listener.Addr().String())
	}
	c.Transport = tr
	r := checkURL(context.Background(), c, "http://public.example.test/x", false)
	if r.Status != "unknown" || r.Detail != "Skipped: local address" {
		t.Errorf("%+v", r)
	}
	if srv.hits() != 0 {
		t.Errorf("the local server got %d requests", srv.hits())
	}
}

// Review finding 8: fixes must survive a draft that moved the link.
func TestFixLinkFindsLinkMovedInDraft(t *testing.T) {
	body := "\n" + fixLine + "\n"
	s, site := fixSite(t, body)
	e := open(t, s, site.ID, "posts", helloPath)
	// The draft adds a line above and changes the first link, leaving "/old/" once.
	save(
		t,
		s,
		site.ID,
		EntryEdit{
			Ref:  e.Ref,
			Base: e.Base,
			Body: strp("\nadded above\n[a](/else/) and [b](/old/)\n"),
		},
	)
	if _, err := s.FixLink(context.Background(), site.ID, LinkFix{Ref: e.Ref, BodyLine: 2, Col: strings.LastIndex(fixLine, "/old/"), Old: "/old/", New: "/new/"}); err != nil {
		t.Fatalf("FixLink: %v", err)
	}
	if got := open(t, s, site.ID, "posts", helloPath).Body; got != "\nadded above\n[a](/else/) and [b](/new/)\n" {
		t.Errorf("body = %q", got)
	}
}

func TestFixLinkSecondLinkOnALineAfterTheFirstChanged(t *testing.T) {
	s, site := fixSite(t, "\n"+fixLine+"\n")
	e := open(t, s, site.ID, "posts", helloPath)
	if _, err := s.FixLink(context.Background(), site.ID, LinkFix{Ref: e.Ref, BodyLine: 2, Col: 4, Old: "/old/", New: "/a-much-longer-address/"}); err != nil {
		t.Fatal(err)
	}
	// The second link is now at a different column; its old text is only there once.
	if _, err := s.FixLink(context.Background(), site.ID, LinkFix{Ref: e.Ref, BodyLine: 2, Col: strings.LastIndex(fixLine, "/old/"), Old: "/old/", New: "/new/"}); err != nil {
		t.Fatalf("second fix: %v", err)
	}
	if got := open(t, s, site.ID, "posts", helloPath).Body; got != "\n[a](/a-much-longer-address/) and [b](/new/)\n" {
		t.Errorf("body = %q", got)
	}
}

func TestFixLinkAmbiguousInDraftIsAConflictThatSaysWhat(t *testing.T) {
	s, site := fixSite(t, "\n"+fixLine+"\n")
	e := open(t, s, site.ID, "posts", helloPath)
	save(
		t,
		s,
		site.ID,
		EntryEdit{Ref: e.Ref, Base: e.Base, Body: strp("\nmore\n" + fixLine + "\n")},
	)
	_, err := s.FixLink(
		context.Background(),
		site.ID,
		LinkFix{Ref: e.Ref, BodyLine: 2, Col: 4, Old: "/old/", New: "/new/"},
	)
	var ce *ConflictError
	if !errors.As(err, &ce) || !strings.Contains(ce.Msg, "Edit it in the entry") {
		t.Fatalf("err = %v", err)
	}
}

type localServer struct {
	*httptest.Server
	n atomic.Int32
}

func (l *localServer) hits() int { return int(l.n.Load()) }

func newLocalServer(t *testing.T) *localServer {
	t.Helper()
	l := &localServer{}
	l.Server = httptest.NewServer(
		http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { l.n.Add(1) }),
	)
	return l
}
