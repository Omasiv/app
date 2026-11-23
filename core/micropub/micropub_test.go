package micropub_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/internal/fakemicropub"
	"github.com/webxsid/pressroom/core/micropub"
)

func newClient(fake *fakemicropub.Server, token string) *micropub.Client {
	return micropub.New(fakemicropub.URL, token, fake.Client())
}

func TestConfigChecksTheToken(t *testing.T) {
	fake := fakemicropub.New()
	ctx := context.Background()
	cfg, err := newClient(fake, fakemicropub.Token).Config(ctx)
	if err != nil || !strings.HasSuffix(cfg.MediaEndpoint, "/media") {
		t.Fatalf("config = %+v, %v", cfg, err)
	}
	if _, err := newClient(fake, "wrong").Config(ctx); !errors.Is(err, micropub.ErrUnauthorized) {
		t.Fatalf("a wrong token: %v", err)
	}
}

func TestCreateSendsAnEntry(t *testing.T) {
	fake := fakemicropub.New()
	c := newClient(fake, fakemicropub.Token)
	loc, err := c.Create(context.Background(), micropub.Entry{
		Content: "Hello & welcome", Name: "Hi", Categories: []string{"go", "film"},
	})
	if err != nil || loc == "" {
		t.Fatalf("create = %q, %v", loc, err)
	}
	p := fake.Posts()
	if len(p) != 1 || p[0].Content != "Hello & welcome" || p[0].Name != "Hi" ||
		len(p[0].Categories) != 2 || p[0].Location != loc {
		t.Fatalf("posts = %+v", p)
	}
}

func TestCreateWithoutNameOrTags(t *testing.T) {
	fake := fakemicropub.New()
	if _, err := newClient(fake, fakemicropub.Token).Create(context.Background(), micropub.Entry{Content: "note"}); err != nil {
		t.Fatal(err)
	}
	if p := fake.Posts()[0]; p.Name != "" || len(p.Categories) != 0 {
		t.Fatalf("post = %+v", p)
	}
}

func TestCreateAccepted(t *testing.T) {
	fake := fakemicropub.New()
	fake.Accepted = true
	if loc, err := newClient(fake, fakemicropub.Token).Create(context.Background(), micropub.Entry{Content: "x"}); err != nil ||
		loc == "" {
		t.Fatalf("202 = %q, %v", loc, err)
	}
}

func TestCreateRefusedAndNoLocation(t *testing.T) {
	fake := fakemicropub.New()
	ctx := context.Background()
	if _, err := newClient(fake, "wrong").Create(ctx, micropub.Entry{Content: "x"}); !errors.Is(
		err,
		micropub.ErrUnauthorized,
	) {
		t.Fatalf("refused: %v", err)
	}
	fake.NoLocation = true
	if _, err := newClient(fake, fakemicropub.Token).Create(ctx, micropub.Entry{Content: "x"}); !errors.Is(
		err,
		micropub.ErrNoLocation,
	) {
		t.Fatalf("no Location: %v", err)
	}
	if len(fake.Posts()) != 1 {
		t.Fatal("the entry was created, so the caller must be told it exists")
	}
}

func TestCreateSendsPhotosByAddress(t *testing.T) {
	fake := fakemicropub.New()
	_, err := newClient(fake, fakemicropub.Token).Create(context.Background(), micropub.Entry{
		Content: "note",
		Photos: []micropub.Photo{
			{URL: "https://cdn.example.com/a.webp", Alt: "A dune"},
			{URL: "https://blog.example.com/images/b.png"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	p := fake.Posts()[0]
	if len(p.Photos) != 2 || p.Photos[0] != "https://cdn.example.com/a.webp" ||
		len(p.PhotoAlts) != 2 || p.PhotoAlts[0] != "A dune" || p.PhotoAlts[1] != "" {
		t.Fatalf("post = %+v", p)
	}
}
