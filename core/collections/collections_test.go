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
	next, err := Check(old, edits, map[string][]string{})
	if err != nil || len(next) != 2 {
		t.Fatalf("Check = %d collections, %v", len(next), err)
	}
}

func TestCheckRefusesADuplicateName(t *testing.T) {
	edits := []Edit{{Collection: posts()}, {Collection: posts()}}
	if _, err := Check(nil, edits, nil); err == nil {
		t.Fatal("two collections with one name were accepted")
	}
}

func TestCheckRefusesRenameOrRemovalWhileSettingsNameIt(t *testing.T) {
	users := map[string][]string{"posts": {".omasiv/bluesky.yml"}}
	old := []schema.Collection{posts()}

	renamed := posts()
	renamed.Name = "articles"
	if _, err := Check(old, []Edit{{From: "posts", Collection: renamed}}, users); !errors.Is(err, ErrInUse) {
		t.Fatalf("rename: %v", err)
	}
	if _, err := Check(old, nil, users); !errors.Is(err, ErrInUse) {
		t.Fatalf("removal: %v", err)
	}
}

func TestCheckAllowsRenameWithoutSettings(t *testing.T) {
	renamed := posts()
	renamed.Name = "articles"
	if _, err := Check([]schema.Collection{posts()}, []Edit{{From: "posts", Collection: renamed}}, map[string][]string{}); err != nil {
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
