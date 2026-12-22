package collections

import (
	"errors"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/schema"
)

func noFetch(...string) error { return nil }

func posts() schema.Collection {
	return schema.Collection{Name: "posts", Path: "content/posts", Filename: "{slug}.md",
		Fields: []schema.Field{{Name: "title", Type: schema.String, Required: true}}}
}

func TestCheckAllowsPlainChanges(t *testing.T) {
	old := []schema.Collection{posts()}
	edits := []Edit{
		{From: "posts", Collection: posts()},
		{Collection: schema.Collection{Name: "notes", Path: "content/notes", Filename: "{slug}.md",
			Fields: []schema.Field{{Name: "title", Type: schema.String}}}},
	}
	next, err := Check(old, edits, map[string][]string{}, nil)
	if err != nil || len(next) != 2 {
		t.Fatalf("Check = %d collections, %v", len(next), err)
	}
}

func TestCheckRefusesADuplicateName(t *testing.T) {
	edits := []Edit{{Collection: posts()}, {Collection: posts()}}
	if _, err := Check(nil, edits, nil, nil); err == nil {
		t.Fatal("two collections with one name were accepted")
	}
}

func TestCheckRefusesRenameOrRemovalWhileSettingsNameIt(t *testing.T) {
	users := map[string][]string{"posts": {".omasiv/bluesky.yml"}}
	old := []schema.Collection{posts()}

	renamed := posts()
	renamed.Name = "articles"
	if _, err := Check(old, []Edit{{From: "posts", Collection: renamed}}, users, nil); !errors.Is(err, ErrInUse) {
		t.Fatalf("rename: %v", err)
	}
	if _, err := Check(old, nil, users, nil); !errors.Is(err, ErrInUse) {
		t.Fatalf("removal: %v", err)
	}
}

func TestCheckAllowsRenameWithoutSettings(t *testing.T) {
	renamed := posts()
	renamed.Name = "articles"
	if _, err := Check([]schema.Collection{posts()}, []Edit{{From: "posts", Collection: renamed}}, map[string][]string{}, nil); err != nil {
		t.Fatalf("rename with no settings: %v", err)
	}
}

func TestUsersFindsNamesAndRefusesAFileItCannotRead(t *testing.T) {
	site := fstest.MapFS{
		".omasiv/bluesky.yml": {Data: []byte("did: did:plc:abc\nurl: https://example.com/\nkey: id\ncollections:\n  posts:\n    post: auto\n")},
	}
	users, err := Users(site, noFetch)
	if err != nil || len(users["posts"]) != 1 {
		t.Fatalf("users = %v, %v", users, err)
	}

	bad := fstest.MapFS{".omasiv/devto.yml": {Data: []byte("collections: [unclosed\n")}}
	if _, err := Users(bad, noFetch); err == nil {
		t.Fatal("an unreadable settings file was accepted")
	}
}

func TestCheckKnowsTheSitesMediaTargets(t *testing.T) {
	c := posts()
	c.Fields = append(c.Fields, schema.Field{Name: "cover", Type: schema.Image, Media: "images"})
	edits := []Edit{{From: "posts", Collection: c}}
	media := []schema.Media{{Name: "images", Input: "public/images", Output: "/images", Storage: schema.StorageRepo}}
	if _, err := Check([]schema.Collection{posts()}, edits, nil, media); err != nil {
		t.Fatalf("a field naming the site's media target: %v", err)
	}
	if _, err := Check([]schema.Collection{posts()}, edits, nil, nil); err == nil {
		t.Fatal("a field naming a media target the site does not have should be refused")
	}
}

func TestCheckDropsAnEmptyListView(t *testing.T) {
	c := posts()
	c.View = &schema.ListView{}
	next, err := Check([]schema.Collection{posts()}, []Edit{{From: "posts", Collection: c}}, nil, nil)
	if err != nil || next[0].View != nil {
		t.Fatalf("view = %+v, %v; want none", next[0].View, err)
	}
}
