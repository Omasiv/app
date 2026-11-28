package api

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

// writeLibraryFiles commits raw files to the local Library, for tests that
// need a damaged or future-format map on disk.
func writeLibraryFiles(t *testing.T, s *Service, files map[string][]byte) {
	t.Helper()
	err := s.libraryWrite(
		context.Background(),
		func(fs.FS, func(string) string) (map[string][]byte, string, error) {
			return files, "Test fixture", nil
		},
	)
	if err != nil {
		t.Fatal(err)
	}
}

func TestCreateMapWritesFiles(t *testing.T) {
	s, _ := noteService(t)
	view, err := s.CreateMap(MapCreate{Title: "Spring series", Purpose: "Plan it"})
	if err != nil {
		t.Fatal(err)
	}
	if len(view.ID) != 32 || view.Title != "Spring series" || view.Purpose != "Plan it" ||
		view.Revision == "" {
		t.Fatalf("CreateMap = %+v", view)
	}
	if view.Diagnostics == nil || view.Graph.Nodes == nil || view.Scope.Sites == nil {
		t.Fatalf("view has nil slices: %+v", view)
	}
	err = s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		root, err := lib.repo.FS(rev)
		if err != nil {
			return err
		}
		for _, name := range []string{"index.md", "map.yml", "layout.yml", "discovered.yml"} {
			if _, err := fs.Stat(root, "maps/"+view.ID+"/"+name); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		index, err := fs.ReadFile(root, "maps/"+view.ID+"/index.md")
		if err != nil || !strings.HasPrefix(string(index), "# Spring series\n") {
			t.Fatalf("index.md = %q, %v", index, err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestGetMapNotFound(t *testing.T) {
	s, _ := noteService(t)
	if _, err := s.GetMap("0123456789abcdef0123456789abcdef"); !errors.Is(err, ErrMapNotFound) {
		t.Fatalf("GetMap unknown = %v", err)
	}
	if _, err := s.GetMap("../notes"); !errors.Is(err, ErrMapNotFound) {
		t.Fatalf("GetMap traversal = %v", err)
	}
}

func TestListMapsDiagnosesMalformed(t *testing.T) {
	s, _ := noteService(t)
	good, err := s.CreateMap(MapCreate{Title: "Good"})
	if err != nil {
		t.Fatal(err)
	}
	bad, err := s.CreateMap(MapCreate{Title: "Bad"})
	if err != nil {
		t.Fatal(err)
	}
	writeLibraryFiles(
		t,
		s,
		map[string][]byte{"maps/" + bad.ID + "/map.yml": []byte("version: [\n")},
	)

	list, err := s.ListMaps()
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Maps) != 1 || list.Maps[0].ID != good.ID || list.Maps[0].Title != "Good" {
		t.Fatalf("Maps = %+v", list.Maps)
	}
	if len(list.Diagnostics) != 1 || list.Diagnostics[0].Path != "maps/"+bad.ID+"/map.yml" ||
		list.Diagnostics[0].Message == "" {
		t.Fatalf("Diagnostics = %+v", list.Diagnostics)
	}
}

func TestListMapsDiagnosesMalformedDiscovered(t *testing.T) {
	s, _ := noteService(t)
	view, err := s.CreateMap(MapCreate{Title: "Has discovery"})
	if err != nil {
		t.Fatal(err)
	}
	writeLibraryFiles(
		t,
		s,
		map[string][]byte{"maps/" + view.ID + "/discovered.yml": []byte("version: [\n")},
	)

	list, err := s.ListMaps()
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Maps) != 1 || list.Maps[0].ID != view.ID {
		t.Fatalf("Maps = %+v", list.Maps)
	}
	if len(list.Diagnostics) != 1 || list.Diagnostics[0].Path != "maps/"+view.ID+"/discovered.yml" {
		t.Fatalf("Diagnostics = %+v", list.Diagnostics)
	}
}

// readLibraryPath reads one file of the local Library at its main tip.
func readLibraryPath(t *testing.T, s *Service, p string) []byte {
	t.Helper()
	var out []byte
	err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		out, err = lib.repo.ReadFile(rev, p)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestListMapsUnsupportedVersionReadOnly(t *testing.T) {
	s, _ := noteService(t)
	future := []byte("version: 2\nid: 0123456789abcdef0123456789abcdef\ntitle: Future\n")
	const id = "0123456789abcdef0123456789abcdef"
	writeLibraryFiles(t, s, map[string][]byte{"maps/" + id + "/map.yml": future})

	list, err := s.ListMaps()
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Maps) != 0 || list.Maps == nil {
		t.Fatalf("Maps = %+v", list.Maps)
	}
	if len(list.Diagnostics) != 1 || !strings.Contains(list.Diagnostics[0].Message, "read-only") {
		t.Fatalf("Diagnostics = %+v", list.Diagnostics)
	}
	if _, err := s.GetMap(id); !errors.Is(err, ErrMapReadOnly) {
		t.Fatalf("GetMap future = %v", err)
	}
	// A map this build cannot read may still be deleted by its revision.
	if err := s.DeleteMap(id, mapRevision(future, nil)); err != nil {
		t.Fatalf("DeleteMap future = %v", err)
	}
}

func TestDeleteMapLeavesNotes(t *testing.T) {
	s, _ := noteService(t)
	note, err := s.CreateNote(NoteCreate{Title: "Keep me", Body: "body"})
	if err != nil {
		t.Fatal(err)
	}
	view, err := s.CreateMap(MapCreate{Title: "Doomed"})
	if err != nil {
		t.Fatal(err)
	}
	writeLibraryFiles(t, s, map[string][]byte{
		"maps/" + view.ID + "/renders/x.png": []byte("png"),
		"maps/" + view.ID + "/extra.txt":     []byte("stray"),
	})
	noteBytes := readLibraryPath(t, s, "notes/"+note.ID+".md")
	if err := s.DeleteMap(view.ID, view.Revision); err != nil {
		t.Fatal(err)
	}
	if got, err := s.GetNote(note.ID); err != nil || got.Title != "Keep me" {
		t.Fatalf("note after DeleteMap = %+v, %v", got, err)
	}
	if after := readLibraryPath(t, s, "notes/"+note.ID+".md"); string(after) != string(noteBytes) {
		t.Fatal("DeleteMap changed the note file")
	}
	err = s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		root, err := lib.repo.FS(rev)
		if err != nil {
			return err
		}
		if _, err := fs.Stat(root, "maps/"+view.ID); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("maps/%s after delete: %v", view.ID, err)
		}
		if _, err := fs.Stat(root, "maps/"+view.ID+"/renders/x.png"); !errors.Is(
			err,
			fs.ErrNotExist,
		) {
			t.Fatalf("nested stray file survived: %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.GetMap(view.ID); !errors.Is(err, ErrMapNotFound) {
		t.Fatalf("GetMap after delete = %v", err)
	}
}

func TestDeleteMapStaleRevision(t *testing.T) {
	s, _ := noteService(t)
	view, err := s.CreateMap(MapCreate{Title: "Stale"})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteMap(view.ID, "not-the-revision"); !errors.Is(err, ErrMapStale) {
		t.Fatalf("DeleteMap stale = %v", err)
	}
	if err := s.DeleteMap("../notes", view.Revision); !errors.Is(err, ErrMapNotFound) {
		t.Fatalf("DeleteMap traversal = %v", err)
	}
}

func TestMapsNoLibrary(t *testing.T) {
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.ListMaps(); !errors.Is(err, ErrNoLibrary) {
		t.Fatalf("ListMaps without library = %v", err)
	}
	if _, err := s.CreateMap(MapCreate{Title: "x"}); !errors.Is(err, ErrNoLibrary) {
		t.Fatalf("CreateMap without library = %v", err)
	}
}

func TestMapIDRejectsTraversal(t *testing.T) {
	for _, id := range []string{"../notes", "", "0123456789ABCDEF0123456789ABCDEF", "0123", strings.Repeat("z", 32)} {
		if _, err := mapDir(id); !errors.Is(err, ErrMapNotFound) {
			t.Fatalf("mapDir(%q) = %v", id, err)
		}
	}
	if dir, err := mapDir("0123456789abcdef0123456789abcdef"); err != nil ||
		dir != "maps/0123456789abcdef0123456789abcdef" {
		t.Fatalf("mapDir valid = %q, %v", dir, err)
	}
}
