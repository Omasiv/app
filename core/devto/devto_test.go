package devto_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/devto"
	"github.com/webxsid/pressroom/core/internal/fakedevto"
	"github.com/webxsid/pressroom/core/longform"
)

func client(fake *fakedevto.Server, key string) *devto.Client {
	return devto.New(key, fake.Client())
}

var art = longform.Article{
	Title:        "Hello",
	Markdown:     "Some **text**",
	CanonicalURL: "https://blog.example.com/posts/hello/",
	Cover:        "https://blog.example.com/img/c.png",
	Tags:         []string{"Go", "film"},
}

func TestCheckKey(t *testing.T) {
	fake := fakedevto.New()
	ctx := context.Background()
	if err := client(fake, fakedevto.Key).Check(ctx); err != nil {
		t.Fatal(err)
	}
	if err := client(fake, "wrong").Check(ctx); !errors.Is(err, devto.ErrUnauthorized) {
		t.Fatalf("wrong key: %v", err)
	}
}

func TestCreateIsADraftByDefault(t *testing.T) {
	fake := fakedevto.New()
	c, err := client(fake, fakedevto.Key).Create(context.Background(), art, false)
	if err != nil || c.ID != 1 || !strings.HasPrefix(c.URL, "https://dev.to/") {
		t.Fatalf("created = %+v, %v", c, err)
	}
	a := fake.Articles()[0]
	if a.Published || a.Title != "Hello" || a.Body != "Some **text**" ||
		a.Canonical != art.CanonicalURL || a.Cover != art.Cover ||
		strings.Join(a.Tags, ",") != "go,film" {
		t.Fatalf("article = %+v", a)
	}
}

func TestCreatePublished(t *testing.T) {
	fake := fakedevto.New()
	if _, err := client(fake, fakedevto.Key).Create(context.Background(), art, true); err != nil {
		t.Fatal(err)
	}
	if !fake.Articles()[0].Published {
		t.Fatal("publish=true was sent as a draft")
	}
}

func TestCreateErrors(t *testing.T) {
	ctx := context.Background()
	fake := fakedevto.New()
	if _, err := client(fake, "wrong").Create(ctx, art, false); !errors.Is(
		err,
		devto.ErrUnauthorized,
	) {
		t.Errorf("refused key: %v", err)
	}
	blank := art
	blank.Title = " "
	if _, err := client(fake, fakedevto.Key).Create(ctx, blank, false); err == nil ||
		!strings.Contains(err.Error(), "422") {
		t.Errorf("a 422 should say so: %v", err)
	}
	fake.NoURL = true
	if _, err := client(fake, fakedevto.Key).Create(ctx, art, false); !errors.Is(
		err,
		devto.ErrNoURL,
	) {
		t.Errorf("no url: %v", err)
	}
	if len(fake.Articles()) != 1 {
		t.Fatal("the article was created, so the caller must be told it exists")
	}
}

func TestCleanTags(t *testing.T) {
	cases := []struct{ in, want []string }{
		{[]string{"Go", "go", "Film"}, []string{"go", "film"}},
		{[]string{"C#", "web dev", "a-b", "ok1"}, []string{"c", "webdev", "ab", "ok1"}},
		{[]string{"a", "b", "c", "d", "e"}, []string{"a", "b", "c", "d"}},
		{[]string{"", "!!", "x"}, []string{"x"}},
		{nil, nil},
	}
	for _, c := range cases {
		if got := devto.CleanTags(c.in); strings.Join(got, ",") != strings.Join(c.want, ",") {
			t.Errorf("CleanTags(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
