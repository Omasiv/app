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

const youtubeFixture = `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns:yt="http://www.youtube.com/xml/schemas/2015" xmlns:media="http://search.yahoo.com/mrss/" xmlns="http://www.w3.org/2005/Atom">
<title>Apple</title><link rel="alternate" href="https://www.youtube.com/channel/UC1"/>
<entry><id>yt:video:abc</id><yt:videoId>abc</yt:videoId><title>The making of the film</title>
<link rel="alternate" href="https://www.youtube.com/watch?v=abc"/><author><name>Apple</name></author>
<published>2026-11-19T15:00:00+00:00</published>
<media:group><media:title>The making of the film</media:title><media:thumbnail url="https://i.ytimg.com/vi/abc/hqdefault.jpg" width="480" height="360"/>
<media:description>Behind the scenes.
More at apple.com</media:description></media:group></entry>
</feed>`

func TestParseAtomVideoFeed(t *testing.T) {
	f, err := ParseFeed(
		[]byte(youtubeFixture),
		"https://www.youtube.com/feeds/videos.xml?channel_id=UC1",
	)
	if err != nil || len(f.Items) != 1 {
		t.Fatalf("feed = %+v, err = %v", f, err)
	}
	it := f.Items[0]
	for _, want := range []string{
		"[![The making of the film](https://i.ytimg.com/vi/abc/hqdefault.jpg)](https://www.youtube.com/watch?v=abc)",
		"Behind the scenes.\n\nMore at apple.com",
		"[Watch on youtube.com](https://www.youtube.com/watch?v=abc)",
	} {
		if !strings.Contains(it.Content, want) {
			t.Errorf("content missing %q in %q", want, it.Content)
		}
	}
	if it.Summary != "Behind the scenes. More at apple.com" {
		t.Errorf("summary = %q", it.Summary)
	}
}

const podcastFixture = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:itunes="http://www.itunes.com/dtds/podcast-1.0.dtd" xmlns:podcast="https://podcastindex.org/namespace/1.0">
<channel><title>The Show</title><link>https://show.example/</link>
<image><url>https://show.example/cover.jpg</url><title>The Show</title></image>
<itunes:image href="https://show.example/cover-3000.jpg"/>
<item><title>Episode 7</title><link>https://show.example/7</link><guid>ep7</guid>
<description>Show notes for seven.</description>
<enclosure url="https://cdn.example/ep7.mp3?x=1" length="48211200" type="audio/mpeg"/>
<itunes:duration>01:02:03</itunes:duration>
<podcast:chapters url="/chapters/7.json" type="application/json+chapters"/>
<itunes:image href="https://show.example/ep7.jpg"/></item>
<item><title>Episode 6</title><link>https://show.example/6</link><guid>ep6</guid>
<description>Older.</description>
<enclosure url="/ep6.m4a" length="0" type=""/><itunes:duration>1830</itunes:duration></item>
<item><title>A PDF</title><link>https://show.example/pdf</link><guid>pdf</guid>
<enclosure url="https://show.example/a.pdf" length="10" type="application/pdf"/></item>
</channel></rss>`

func TestParsePodcastEnclosures(t *testing.T) {
	f, err := ParseFeed([]byte(podcastFixture), "https://show.example/feed.xml")
	if err != nil || len(f.Items) != 3 {
		t.Fatalf("feed = %+v, err = %v", f, err)
	}
	a := f.Items[0].Enclosure
	if a == nil || a.URL != "https://cdn.example/ep7.mp3?x=1" || a.Type != "audio/mpeg" ||
		a.Bytes != 48211200 || a.Seconds != 3723 || a.Image != "https://show.example/ep7.jpg" ||
		a.Chapters != "https://show.example/chapters/7.json" {
		t.Errorf("episode 7 = %+v", a)
	}
	b := f.Items[1].Enclosure
	if b == nil || b.URL != "https://show.example/ep6.m4a" || b.Type != "audio/mp4" ||
		b.Seconds != 1830 || b.Image != "https://show.example/cover-3000.jpg" || b.Chapters != "" {
		t.Errorf("episode 6 = %+v", b)
	}
	if f.Items[2].Enclosure != nil {
		t.Errorf("a PDF is not playable: %+v", f.Items[2].Enclosure)
	}
}

func TestParseAtomAndJSONEnclosures(t *testing.T) {
	atom := `<feed xmlns="http://www.w3.org/2005/Atom"><title>T</title><entry><id>1</id><title>V</title>
<link rel="alternate" href="https://pt.example/w/1"/>
<link rel="enclosure" type="video/mp4" href="https://pt.example/1.mp4" length="99"/></entry></feed>`
	f, err := ParseFeed([]byte(atom), "https://pt.example/feed")
	if err != nil || len(f.Items) != 1 || f.Items[0].Enclosure == nil ||
		f.Items[0].Enclosure.Type != "video/mp4" || f.Items[0].URL != "https://pt.example/w/1" {
		t.Fatalf("atom = %+v, %v", f, err)
	}
	j := `{"version":"https://jsonfeed.org/version/1.1","title":"P","items":[{"id":"1","title":"E",
"url":"https://p.example/1","attachments":[{"url":"https://p.example/1.mp3","mime_type":"audio/mpeg","duration_in_seconds":90}]}]}`
	g, err := ParseFeed([]byte(j), "https://p.example/feed.json")
	if err != nil || len(g.Items) != 1 || g.Items[0].Enclosure == nil ||
		g.Items[0].Enclosure.Seconds != 90 {
		t.Fatalf("json = %+v, %v", g, err)
	}
}

func TestTidyCaptionsAndShortPosts(t *testing.T) {
	feed := `<rss version="2.0"><channel><title>x</title>
<item><title>Pi Equals</title><link>https://x.example/1</link><guid>1</guid>
<description>&lt;img src="https://imgs.example/c.png" title="Hover joke here" alt="Pi Equals"&gt;</description></item>
<item><title>Just a short post about…</title><link>https://m.example/@a/2</link><guid>2</guid>
<author>a@m.example (Ann)</author>
<description>&lt;p&gt;Just a short post about cats and other things. #cats&lt;/p&gt;</description></item>
<item><title>A real title</title><link>https://m.example/3</link><guid>3</guid>
<description>&lt;p&gt;Body that says something else.&lt;/p&gt;</description></item>
</channel></rss>`
	f, err := ParseFeed([]byte(feed), "https://x.example/feed")
	if err != nil || len(f.Items) != 3 {
		t.Fatalf("feed = %+v, %v", f, err)
	}
	if f.Items[0].Summary != "" || f.Items[0].Title != "Pi Equals" ||
		f.Items[0].Image != "https://imgs.example/c.png" {
		t.Errorf("comic = %+v", f.Items[0])
	}
	if f.Items[1].Title != "" || f.Items[1].Author != "Ann" {
		t.Errorf("short post = title %q, author %q", f.Items[1].Title, f.Items[1].Author)
	}
	if f.Items[2].Title != "A real title" {
		t.Errorf("a real title was dropped: %q", f.Items[2].Title)
	}
	for in, want := range map[string]string{"Ann <a@b.c>": "Ann", "a@b.c": "a@b.c", "": ""} {
		if got := authorName(in); got != want {
			t.Errorf("authorName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestParseRSSMediaImages(t *testing.T) {
	feed := `<rss version="2.0" xmlns:media="http://search.yahoo.com/mrss/"><channel><title>Eugen</title>
<item><guid>1</guid><link>https://m.example/@a/1</link>
<description>&lt;p&gt;Cute. #film&lt;/p&gt;</description>
<media:content url="https://files.example/a.jpg" type="image/jpeg" medium="image">
<media:description type="plain">A cat on a wall</media:description></media:content></item>
<item><guid>2</guid><link>https://m.example/@a/2</link>
<description>&lt;p&gt;Only a picture&lt;/p&gt;</description>
<media:content url="https://files.example/v.mp4" type="video/mp4" medium="video"/></item></channel></rss>`
	f, err := ParseFeed([]byte(feed), "https://m.example/feed")
	if err != nil || len(f.Items) != 2 {
		t.Fatalf("feed = %+v, %v", f, err)
	}
	a := f.Items[0]
	if !strings.Contains(
		a.Content,
		`![A cat on a wall](https://files.example/a.jpg "A cat on a wall")`,
	) ||
		a.Image != "https://files.example/a.jpg" {
		t.Errorf("picture post = %+v", a)
	}
	if e := f.Items[1].Enclosure; e == nil || e.Type != "video/mp4" {
		t.Errorf("video attachment = %+v", f.Items[1].Enclosure)
	}
}

func TestParseLinkPostsKeepDiscussionAndTags(t *testing.T) {
	feed := `<rss version="2.0"><channel><title>Lobsters</title>
<item><title>Abolish Lock Poisoning</title><link>https://lucumr.example/poisoning/</link>
<guid>https://lobste.rs/s/sj2pkv</guid><author>lucumr.example via fanf</author>
<comments>https://lobste.rs/s/sj2pkv/abolish_lock_poisoning</comments>
<description>&lt;p&gt;&lt;a href="https://lobste.rs/s/sj2pkv/abolish_lock_poisoning"&gt;Comments&lt;/a&gt;&lt;/p&gt;</description>
<category>rust</category><category>Rust</category><category>concurrency</category></item>
<item><title>HN thing</title><link>https://x.example/a</link><guid>hn1</guid>
<comments>https://news.ycombinator.com/item?id=1</comments>
<description>&lt;p&gt;&lt;a href="https://news.ycombinator.com/item?id=1"&gt;Comments&lt;/a&gt;&lt;/p&gt;</description></item></channel></rss>`
	f, err := ParseFeed([]byte(feed), "https://lobste.rs/rss")
	if err != nil || len(f.Items) != 2 {
		t.Fatalf("feed = %+v, %v", f, err)
	}
	a := f.Items[0]
	if a.Comments != "https://lobste.rs/s/sj2pkv/abolish_lock_poisoning" ||
		strings.Join(a.Tags, ",") != "rust,concurrency" || a.Content != "" || a.Summary != "" {
		t.Errorf("link post = %+v", a)
	}
	if f.Items[1].Content == "" {
		t.Errorf("a Hacker News body must stay: %+v", f.Items[1])
	}
}

func TestParseTildesPosts(t *testing.T) {
	feed := `<rss version="2.0"><channel><title>~comp</title>
<item><title>A link</title><link>https://gh.example/x</link>
<description><![CDATA[<p>Link URL: <a href="https://gh.example/x">https://gh.example/x</a></p>
<p>Comments URL: <a href="https://tildes.example/~comp/1/a">https://tildes.example/~comp/1/a</a></p>
<p>Votes: 23</p><p>Comments: 9</p>]]></description>
<comments>https://tildes.example/~comp/1/a</comments></item>
<item><title>A question</title><link>https://tildes.example/~comp/2/b</link>
<description><![CDATA[<p>What do you think?</p><hr/>
<p>Comments URL: <a href="https://tildes.example/~comp/2/b">https://tildes.example/~comp/2/b</a></p>
<p>Votes: 41</p><p>Comments: 77</p>]]></description>
<comments>https://tildes.example/~comp/2/b</comments></item></channel></rss>`
	f, err := ParseFeed([]byte(feed), "https://tildes.example/~comp/topics.rss")
	if err != nil || len(f.Items) != 2 {
		t.Fatalf("feed = %+v, %v", f, err)
	}
	a, b := f.Items[0], f.Items[1]
	if a.Content != "" || a.Votes != 23 || a.Replies != 9 {
		t.Errorf("link = %+v", a)
	}
	if b.Content != "What do you think?" || b.Votes != 41 || b.Replies != 77 ||
		b.Summary != "What do you think?" {
		t.Errorf("question = %+v", b)
	}
}

func TestParseAtomRepliesLink(t *testing.T) {
	atom := `<feed xmlns="http://www.w3.org/2005/Atom"><title>T</title><entry><id>1</id><title>P</title>
<link rel="alternate" href="https://x.example/p"/><link rel="replies" href="https://x.example/p/comments"/>
<content type="html">&lt;p&gt;Hi there&lt;/p&gt;</content></entry></feed>`
	f, err := ParseFeed([]byte(atom), "https://x.example/feed")
	if err != nil || len(f.Items) != 1 || f.Items[0].Comments != "https://x.example/p/comments" {
		t.Fatalf("atom = %+v, %v", f, err)
	}
}
