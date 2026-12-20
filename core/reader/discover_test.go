package reader

import (
	"context"
	"errors"
	"testing"
)

func TestDiscover(t *testing.T) {
	srv, _ := site(t)
	f := &Fetcher{Client: srv.Client()}
	ctx := context.Background()

	got, err := f.Discover(ctx, srv.URL+"/feed.xml")
	if err != nil || len(got) != 1 || got[0].Title != "Field & Notes" {
		t.Errorf("a feed address = %+v, %v", got, err)
	}
	got, err = f.Discover(ctx, srv.URL+"/blog")
	if err != nil || len(got) != 2 || got[0].URL != srv.URL+"/atom.xml" || got[0].Title != "Posts" {
		t.Errorf("a page that names feeds = %+v, %v", got, err)
	}
	got, err = f.Discover(ctx, srv.URL+"/plain")
	if err != nil || len(got) != 1 || got[0].URL != srv.URL+"/feed.xml" {
		t.Errorf("a page with a feed at a common path = %+v, %v", got, err)
	}
	if _, err := f.Discover(ctx, ""); !errors.Is(err, ErrNoFeed) {
		t.Errorf("empty input: %v", err)
	}
}
