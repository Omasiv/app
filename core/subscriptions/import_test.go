package subscriptions

import (
	"context"
	"errors"
	"testing"

	"github.com/Omasiv/app/core/reader"
)

// opmlFile is an OPML subscriptions file with the given feed addresses, as another reader writes them.
func opmlFile(urls ...string) []byte {
	s := `<?xml version="1.0" encoding="UTF-8"?>
<opml version="2.0"><head><title>Old</title></head><body>`
	for _, u := range urls {
		s += `<outline type="rss" text="` + u + `" xmlUrl="` + u + `"/>`
	}
	return []byte(s + `</body></opml>`)
}

func TestImportIsOneCommitAndASecondImportAddsNothing(t *testing.T) {
	_, r := newReaderRepo(t)
	before := tip(t, r)
	got, err := Import(context.Background(), r, opmlFile("https://a.example/feed.xml", "https://b.example/feed.xml"), t0)
	if err != nil || got.Added != 2 || got.Skipped != 0 {
		t.Fatalf("import = %+v, %v; want 2 added", got, err)
	}
	if tip(t, r) == before {
		t.Fatal("the import made no commit")
	}
	mid := tip(t, r)
	again, err := Import(context.Background(), r, opmlFile("https://a.example/feed.xml", "https://b.example/feed.xml"), t0)
	if err != nil || again.Added != 0 || again.Skipped != 2 {
		t.Fatalf("second import = %+v, %v; want 2 skipped", again, err)
	}
	if tip(t, r) != mid {
		t.Fatal("a second import with nothing new made a commit")
	}
	list, err := Load(context.Background(), r)
	if err != nil || len(list) != 2 {
		t.Fatalf("loaded = %+v, %v", list, err)
	}
}

func TestImportRefusesBadInputAndWritesNothing(t *testing.T) {
	_, r := newReaderRepo(t)
	before := tip(t, r)
	if _, err := Import(context.Background(), r, []byte("<feed></feed>"), t0); !errors.Is(err, reader.ErrOPML) {
		t.Fatalf("not OPML: err = %v, want ErrOPML", err)
	}
	if _, err := Import(context.Background(), r, nil, t0); !errors.Is(err, reader.ErrOPML) {
		t.Fatalf("empty: err = %v, want ErrOPML", err)
	}
	if _, err := Import(context.Background(), r, opmlFile("https://a.example/feed.xml", "ftp://b.example/feed.xml"), t0); !errors.Is(err, reader.ErrAddress) {
		t.Fatalf("bad address: err = %v, want ErrAddress", err)
	}
	if tip(t, r) != before {
		t.Fatal("a refused import wrote to the repository")
	}
}
