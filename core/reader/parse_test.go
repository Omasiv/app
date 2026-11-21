package reader

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const rssFixture = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/" xmlns:dc="http://purl.org/dc/elements/1.1/">
<channel><title>Field &amp; Notes</title><link>https://fn.example/</link>
<item><title>Owning your words</title><link>/posts/owning</link><guid>g-1</guid>
<pubDate>Wed, 19 Nov 2026 10:30:00 +0000</pubDate><dc:creator>Maya</dc:creator>
<description>Short &lt;b&gt;teaser&lt;/b&gt;</description>
<content:encoded><![CDATA[<p>For a decade I posted <a href="/about">where the people were</a>.</p><img src="/i.png">]]></content:encoded></item>
<item><title>No guid</title><link>https://fn.example/posts/b</link><pubDate>Tue, 18 Nov 2026 08:00:00 GMT</pubDate><description>Plain text only</description></item>
</channel></rss>`

func TestParseRSS(t *testing.T) {
	f, err := ParseFeed([]byte(rssFixture), "https://fn.example/feed.xml")
	if err != nil {
		t.Fatal(err)
	}
	if f.Title != "Field & Notes" || f.SiteURL != "https://fn.example/" || len(f.Items) != 2 {
		t.Fatalf("feed = %+v", f)
	}
	a := f.Items[0]
	if a.Title != "Owning your words" || a.URL != "https://fn.example/posts/owning" ||
		a.Author != "Maya" ||
		a.ID != "g-1" {
		t.Errorf("item 0 = %+v", a)
	}
	if !a.Published.Equal(time.Date(2026, 11, 19, 10, 30, 0, 0, time.UTC)) {
		t.Errorf("published = %v", a.Published)
	}
	if !strings.Contains(a.Content, "[where the people were](https://fn.example/about)") {
		t.Errorf("content was not converted to Markdown with absolute links: %q", a.Content)
	}
	if a.Summary != "Short teaser" {
		t.Errorf("summary = %q", a.Summary)
	}
	if b := f.Items[1]; b.Content != "Plain text only" || b.ID != "" {
		t.Errorf("item 1 = %+v", b)
	}
}

const atomFixture = `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom"><title>Static Weekly</title>
<link rel="self" href="https://sw.example/atom.xml"/><link rel="alternate" href="https://sw.example/"/>
<entry><id>tag:sw,2026:212</id><title type="html">Issue &lt;em&gt;212&lt;/em&gt;</title>
<link rel="alternate" href="https://sw.example/212"/><published>2026-11-19T09:00:00Z</published>
<author><name>Editor</name></author>
<content type="html">&lt;p&gt;Render hooks &amp;amp; image pipelines.&lt;/p&gt;</content></entry>
<entry><id>tag:sw,2026:211</id><title>Issue 211</title><link href="https://sw.example/211"/><updated>2026-11-12T09:00:00Z</updated><summary>Last week</summary></entry>
</feed>`

func TestParseAtom(t *testing.T) {
	f, err := ParseFeed([]byte(atomFixture), "https://sw.example/atom.xml")
	if err != nil {
		t.Fatal(err)
	}
	if f.Title != "Static Weekly" || f.SiteURL != "https://sw.example/" || len(f.Items) != 2 {
		t.Fatalf("feed = %+v", f)
	}
	a := f.Items[0]
	if a.Title != "Issue 212" || a.URL != "https://sw.example/212" || a.Author != "Editor" ||
		a.ID != "tag:sw,2026:212" {
		t.Errorf("entry 0 = %+v", a)
	}
	if !strings.Contains(a.Content, "Render hooks & image pipelines.") {
		t.Errorf("content = %q", a.Content)
	}
	if b := f.Items[1]; b.Published.IsZero() || b.Summary != "Last week" ||
		b.URL != "https://sw.example/211" {
		t.Errorf("entry 1 = %+v", b)
	}
}

func TestParseJSONFeed(t *testing.T) {
	body := `{"version":"https://jsonfeed.org/version/1.1","title":"Plain Text Pub","home_page_url":"https://pt.example/",
	"items":[{"id":"1","url":"/one","title":"One","content_html":"<p>Hello <b>there</b></p>","date_published":"2026-11-19T07:00:00Z","authors":[{"name":"Pat"}]},
	{"id":"2","url":"https://pt.example/two","title":"Two","content_text":"Just text","summary":"A summary"}]}`
	f, err := ParseFeed([]byte(body), "https://pt.example/feed.json")
	if err != nil {
		t.Fatal(err)
	}
	if f.Title != "Plain Text Pub" || len(f.Items) != 2 ||
		f.Items[0].URL != "https://pt.example/one" ||
		f.Items[0].Author != "Pat" {
		t.Fatalf("feed = %+v", f)
	}
	if !strings.Contains(f.Items[0].Content, "Hello **there**") ||
		f.Items[1].Content != "Just text" ||
		f.Items[1].Summary != "A summary" {
		t.Errorf("items = %+v", f.Items)
	}
}

func TestParseFeedRejectsOtherDocuments(t *testing.T) {
	for _, body := range []string{"", "<html><body>hi</body></html>", "not a feed", `{"hello":"world"}`} {
		if _, err := ParseFeed([]byte(body), ""); !errors.Is(err, ErrNotAFeed) {
			t.Errorf("ParseFeed(%q) err = %v, want ErrNotAFeed", body, err)
		}
	}
}
