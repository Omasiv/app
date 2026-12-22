package schema

import (
	"strings"
	"testing"
	"testing/fstest"
)

const publicBase = `# Site config
version: 1

# Content
collections:
  - name: posts
    path: content/posts
    fields:
      - {name: title, type: string}
`

func publicSite(config string, dirs ...string) fstest.MapFS {
	fsys := fstest.MapFS{"omasiv.yml": {Data: []byte(config)}, "content/posts/a.md": {Data: []byte("---\ntitle: A\n---\n")}}
	for _, d := range dirs {
		fsys[d+"/keep.txt"] = &fstest.MapFile{Data: []byte("x")}
	}
	return fsys
}

func TestLoadInfersThePublicFolder(t *testing.T) {
	cases := []struct {
		name string
		dirs []string
		want string
	}{
		{"static first", []string{"static", "public"}, "static"},
		{"public", []string{"public"}, "public"},
		{"the root", nil, "."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s, err := Load(publicSite(publicBase, tc.dirs...))
			if err != nil {
				t.Fatal(err)
			}
			if s.Public != tc.want || !s.PublicInferred {
				t.Fatalf("public = %q inferred %v, want %q inferred", s.Public, s.PublicInferred, tc.want)
			}
		})
	}
}

func TestLoadReadsTheChosenPublicFolder(t *testing.T) {
	s, err := Load(publicSite("version: 1\npublic: site/www\n"+publicBase[len("# Site config\nversion: 1\n"):], "static", "site/www"))
	if err != nil {
		t.Fatal(err)
	}
	if s.Public != "site/www" || s.PublicInferred {
		t.Fatalf("public = %q inferred %v", s.Public, s.PublicInferred)
	}
	// Media guessed from folders follows it.
	if len(s.Media) != 1 || s.Media[0].Input != "site/www/images" || s.Media[0].Output != "/images" {
		t.Fatalf("media = %+v", s.Media)
	}
}

func TestParseOmasivRefusesAPublicFolderOutsideTheSite(t *testing.T) {
	for _, p := range []string{"/srv/www", "../www", "a/../../b"} {
		if _, err := ParseOmasiv([]byte("version: 1\npublic: " + p + "\n")); err == nil {
			t.Fatalf("%q was accepted", p)
		}
	}
}

func TestWritePublicChangesOnlyItsKey(t *testing.T) {
	set, err := WritePublic([]byte(publicBase), nil, "public")
	if err != nil {
		t.Fatal(err)
	}
	if want := publicBase + "public: public\n"; string(set) != want {
		t.Fatalf("set:\n%s", set)
	}
	changed, err := WritePublic(set, nil, "static")
	if err != nil || string(changed) != publicBase+"public: static\n" {
		t.Fatalf("changed:\n%s\n%v", changed, err)
	}
	same, err := WritePublic(changed, nil, "static")
	if err != nil || string(same) != string(changed) {
		t.Fatalf("unchanged:\n%s\n%v", same, err)
	}
	removed, err := WritePublic(changed, nil, "")
	if err != nil || string(removed) != publicBase {
		t.Fatalf("removed:\n%s\n%v", removed, err)
	}
	if _, err := WritePublic([]byte(publicBase), nil, "../out"); err == nil {
		t.Fatal("a folder outside the site was written")
	}
}

func TestWritePublicStartsAConfigForASiteWithout(t *testing.T) {
	cs := []Collection{{Name: "posts", Path: "content/posts", Fields: []Field{{Name: "title", Type: String}}}}
	out, err := WritePublic(nil, cs, "static")
	if err != nil {
		t.Fatal(err)
	}
	s, err := ParseOmasiv(out)
	if err != nil || s.Public != "static" || len(s.Collections) != 1 || !strings.Contains(string(out), "version: 1") {
		t.Fatalf("new config:\n%s\n%+v %v", out, s, err)
	}
}

func TestGuessedMediaLooksOnlyInThePublicFolder(t *testing.T) {
	s, err := Load(publicSite(publicBase, "assets/images", "images", "static"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Media) != 1 || s.Media[0].Input != "static/images" || s.Media[0].Output != "/images" {
		t.Fatalf("media = %+v", s.Media)
	}
	s, err = Load(publicSite(publicBase, "assets/images", "images"))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Media) != 1 || s.Media[0].Input != "images" {
		t.Fatalf("media at the root = %+v", s.Media)
	}
}
