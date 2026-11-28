package api

import (
	"errors"
	"io/fs"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/maps"
)

// exportFixture is a map over two notes, one of them placed on the canvas.
func exportFixture(t *testing.T) (*Service, MapView, string, string) {
	t.Helper()
	s, _ := noteService(t)
	a, err := s.CreateNote(NoteCreate{Title: "Alpha", Body: "body"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateNote(NoteCreate{Title: "Beta", Body: "see [[Alpha]]"}); err != nil {
		t.Fatal(err)
	}
	created, err := s.CreateMap(
		MapCreate{Title: "Exports", Scope: maps.Scope{Library: maps.LibraryScope{Notes: true}}},
	)
	if err != nil {
		t.Fatal(err)
	}
	view, err := s.SaveMapLayout(created.ID, created.Revision, maps.Layout{
		Version:   maps.SupportedVersion,
		Positions: map[string]maps.Position{maps.NoteKey(a.ID): {X: 10, Y: 20}},
	})
	if err != nil {
		t.Fatal(err)
	}
	return s, view, "maps/" + view.ID + "/renders/map.svg", "maps/" + view.ID + "/renders/map.mmd"
}

func TestExportMapWritesBothRendersInOneCommit(t *testing.T) {
	s, view, svgPath, mmdPath := exportFixture(t)
	before := mainRevOf(t, s)

	got, err := s.ExportMap(view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.Changed || len(got.Files) != 2 || got.Files[0] != svgPath || got.Files[1] != mmdPath ||
		got.Warnings == nil {
		t.Fatalf("ExportMap = %+v", got)
	}
	if !strings.HasPrefix(got.Svg, "<svg ") || !strings.Contains(got.Mermaid, "flowchart LR") {
		t.Fatalf("renders: %q / %q", got.Svg, got.Mermaid)
	}
	if string(readLibraryPath(t, s, svgPath)) != got.Svg ||
		string(readLibraryPath(t, s, mmdPath)) != got.Mermaid {
		t.Fatal("stored renders differ from the returned ones")
	}
	if !strings.Contains(got.Svg, "Alpha") || !strings.Contains(got.Svg, "Beta") {
		t.Fatalf("SVG lacks the notes: %s", got.Svg)
	}
	// Both files arrive in one commit: a second one would make a different main.
	after := mainRevOf(t, s)
	if after == before {
		t.Fatal("main did not move")
	}
	if again, err := s.ExportMap(view.ID); err != nil || again.Changed || mainRevOf(t, s) != after {
		t.Fatalf("one export left work for another: %+v, %v", again, err)
	}
}

func TestExportMapSecondRunIsANoopAndSourcesAreUntouched(t *testing.T) {
	s, view, _, _ := exportFixture(t)
	sources := []string{"map.yml", "layout.yml", "discovered.yml", "index.md"}
	read := func() map[string]string {
		m := map[string]string{}
		for _, f := range sources {
			m[f] = string(readLibraryPath(t, s, "maps/"+view.ID+"/"+f))
		}
		return m
	}
	was := read()
	first, err := s.ExportMap(view.ID)
	if err != nil {
		t.Fatal(err)
	}
	afterFirst := mainRevOf(t, s)

	second, err := s.ExportMap(view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if second.Changed || second.Svg != first.Svg || second.Mermaid != first.Mermaid ||
		len(second.Files) != 2 {
		t.Fatalf("second export = %+v", second)
	}
	if mainRevOf(t, s) != afterFirst {
		t.Fatal("an unchanged export made a commit")
	}
	now := read()
	for _, f := range sources {
		if now[f] != was[f] {
			t.Fatalf("%s changed by export", f)
		}
	}
	got, err := s.GetMap(view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Revision != view.Revision {
		t.Fatalf("revision moved: %s -> %s", view.Revision, got.Revision)
	}
}

func TestExportMapFollowsTheMap(t *testing.T) {
	s, view, _, _ := exportFixture(t)
	first, err := s.ExportMap(view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateNote(NoteCreate{Title: "Gamma", Body: "later"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.RefreshMap(view.ID); err != nil {
		t.Fatal(err)
	}
	second, err := s.ExportMap(view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !second.Changed || !strings.Contains(second.Svg, "Gamma") ||
		strings.Contains(first.Svg, "Gamma") {
		t.Fatalf("export did not follow the map: %+v", second)
	}
	if len(second.Warnings) == 0 || len(second.SvgWarnings) != 1 || second.MermaidWarnings == nil ||
		len(second.MermaidWarnings) != 0 {
		t.Fatalf(
			"warnings: all %v, svg %v, mermaid %v",
			second.Warnings,
			second.SvgWarnings,
			second.MermaidWarnings,
		)
	}
}

func TestRenderMapMatchesExportAndWritesNothing(t *testing.T) {
	s, view, _, _ := exportFixture(t)
	before := mainRevOf(t, s)
	got, err := s.RenderMap(view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if mainRevOf(t, s) != before || got.Changed || got.Files == nil || len(got.Files) != 0 ||
		got.Warnings == nil {
		t.Fatalf("RenderMap = %+v", got)
	}
	exported, err := s.ExportMap(view.ID)
	if err != nil {
		t.Fatal(err)
	}
	if exported.Svg != got.Svg || exported.Mermaid != got.Mermaid {
		t.Fatal("RenderMap differs from ExportMap")
	}
	if _, err := s.RenderMap("../x"); !errors.Is(err, ErrMapNotFound) {
		t.Fatalf("RenderMap traversal = %v", err)
	}
}

func TestExportMapRefusesUnreadableMaps(t *testing.T) {
	s, _ := noteService(t)
	const future = "0123456789abcdef0123456789abcdef"
	futureYML := []byte("version: 2\nid: " + future + "\ntitle: Future\n")
	writeLibraryFiles(t, s, map[string][]byte{"maps/" + future + "/map.yml": futureYML})
	if _, err := s.ExportMap(future); !errors.Is(err, ErrMapReadOnly) {
		t.Fatalf("ExportMap future = %v", err)
	}

	const broken = "fedcba9876543210fedcba9876543210"
	writeLibraryFiles(
		t,
		s,
		map[string][]byte{"maps/" + broken + "/map.yml": []byte("{{{ not yaml")},
	)
	before := mainRevOf(t, s)
	if _, err := s.ExportMap(broken); err == nil {
		t.Fatal("a malformed map was exported")
	}
	if _, err := s.ExportMap("0000000000000000000000000000dead"); !errors.Is(err, ErrMapNotFound) {
		t.Fatalf("ExportMap missing = %v", err)
	}
	if _, err := s.ExportMap("../x"); !errors.Is(err, ErrMapNotFound) {
		t.Fatalf("ExportMap traversal = %v", err)
	}
	if mainRevOf(t, s) != before {
		t.Fatal("a refused export committed")
	}
	if got := string(readLibraryPath(t, s, "maps/"+broken+"/map.yml")); got != "{{{ not yaml" {
		t.Fatalf("malformed map.yml changed: %q", got)
	}
	err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		root, err := lib.repo.FS(rev)
		if err != nil {
			return err
		}
		for _, id := range []string{future, broken} {
			if _, err := fs.Stat(root, "maps/"+id+"/renders"); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("renders exist for %s: %v", id, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDeleteMapRemovesRenders(t *testing.T) {
	s, view, svgPath, mmdPath := exportFixture(t)
	if _, err := s.ExportMap(view.ID); err != nil {
		t.Fatal(err)
	}
	if err := s.DeleteMap(view.ID, view.Revision); err != nil {
		t.Fatal(err)
	}
	err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		root, err := lib.repo.FS(rev)
		if err != nil {
			return err
		}
		for _, p := range []string{svgPath, mmdPath} {
			if _, err := fs.Stat(root, p); !errors.Is(err, fs.ErrNotExist) {
				t.Fatalf("%s survived DeleteMap: %v", p, err)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
