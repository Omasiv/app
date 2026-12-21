package library

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/repo"
)

var pngBytes = []byte("\x89PNG\r\n\x1a\n-a-small-picture")

func TestAddAndReadAPicture(t *testing.T) {
	_, r := newLibrary(t)
	ctx := context.Background()
	link, err := AddPicture(r, pngBytes, t0)
	if err != nil {
		t.Fatal(err)
	}
	if !pictureLink.MatchString(link) || link[len(link)-4:] != ".png" {
		t.Fatalf("link %q", link)
	}
	tip, _ := r.Refs(ref)
	again, err := AddPicture(r, pngBytes, t0)
	if err != nil || again != link {
		t.Fatalf("again %q, %v", again, err)
	}
	if tip[ref].IsZero() {
		t.Fatal("no tip to compare")
	}
	if now, _ := r.Refs(ref); now[ref] != tip[ref] {
		t.Error("the same picture twice made a second commit")
	}
	got, err := ReadPicture(ctx, r, link)
	if err != nil || !bytes.Equal(got, pngBytes) {
		t.Fatalf("read %q, %v", got, err)
	}
	list, err := ListNotes(ctx, r)
	if err != nil || len(list.Diagnostics) != 0 {
		t.Errorf("the pictures folder is not a note: %+v, %v", list.Diagnostics, err)
	}
}

func TestPicturesThatAreRefused(t *testing.T) {
	_, r := newLibrary(t)
	for name, data := range map[string][]byte{
		"text": []byte("hello"),
		"svg":  []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script/></svg>`),
		"big":  append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 20<<20)...),
	} {
		if _, err := AddPicture(r, data, t0); repo.CodeOf(err) != repo.CodeInvalid {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, link := range []string{
		"../README.md", "pictures/../../README.md", "pictures/abc.png", "notes/pictures/0123456789abcdef0123456789abcdef.png",
		"pictures/0123456789abcdef0123456789abcdef.png",
	} {
		if _, err := ReadPicture(context.Background(), r, link); repo.CodeOf(err) != repo.CodeNotFound {
			t.Errorf("%s: %v", link, err)
		}
	}
}

func TestListAndDeletePictures(t *testing.T) {
	_, r := newLibrary(t)
	ctx := context.Background()
	used, err := AddPicture(r, pngBytes, t0)
	if err != nil {
		t.Fatal(err)
	}
	unused, err := AddPicture(r, []byte("GIF89a-another"), t0.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	n, err := CreateNote(r, NoteCreate{Title: "Trip", Body: "![](" + used + ")\n\n![](" + used + ")\n"}, t0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveScratchpad(ctx, r, "", "See ![](notes/"+used+")\n", t0); err != nil {
		t.Fatal(err)
	}

	list, err := ListPictures(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].Link != unused || list[1].Link != used {
		t.Fatalf("list = %+v", list)
	}
	if len(list[0].UsedBy) != 0 || len(list[1].UsedBy) != 2 || list[1].UsedBy[0] != (PictureUse{ID: n.ID, Title: "Trip"}) ||
		list[1].UsedBy[1].ID != "" {
		t.Fatalf("usage = %+v", list[1].UsedBy)
	}

	if err := DeletePictures(ctx, r, []string{unused, used}, false, t0); !errors.Is(err, ErrPictureInUse) {
		t.Fatalf("delete in use: %v", err)
	}
	if list, _ := ListPictures(ctx, r); len(list) != 2 {
		t.Fatalf("a refused delete removed something: %+v", list)
	}
	if err := DeletePictures(ctx, r, []string{unused}, false, t0); err != nil {
		t.Fatal(err)
	}
	if err := DeletePictures(ctx, r, []string{used}, true, t0); err != nil {
		t.Fatal(err)
	}
	if list, _ := ListPictures(ctx, r); len(list) != 0 {
		t.Fatalf("after delete = %+v", list)
	}
	note, err := GetNote(ctx, r, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if note.Body != "" {
		t.Fatalf("note body after unlink = %q", note.Body)
	}
	if pad, _ := r.FetchFile(ctx, ref, scratchpadPath); !bytes.Contains(pad, []byte("See \n")) {
		t.Fatalf("scratchpad after unlink = %q", pad)
	}
	if err := DeletePictures(ctx, r, []string{used}, true, t0); repo.CodeOf(err) != repo.CodeNotFound {
		t.Fatalf("delete again: %v", err)
	}
	if err := DeletePictures(ctx, r, nil, true, t0); repo.CodeOf(err) != repo.CodeNotFound {
		t.Fatalf("delete nothing: %v", err)
	}
}

func TestUnlinkingAPictureChangesOnlyItsLines(t *testing.T) {
	a := "0123456789abcdef0123456789abcdef.png"
	b := "fedcba9876543210fedcba9876543210.jpg"
	names := map[string]bool{a: true}
	for _, tc := range []struct{ name, in, want string }{
		{"a paragraph of its own", "One\n\n![](pictures/" + a + ")\n\nTwo\n", "One\n\nTwo\n"},
		{"inline, with alt and title", "See ![cat](pictures/" + a + " \"t\") here\n", "See  here\n"},
		{"the scratchpad's link", "![](notes/pictures/" + a + ")\nrest\n", "rest\n"},
		{"another picture stays", "![](pictures/" + a + ")![](pictures/" + b + ")\n", "![](pictures/" + b + ")\n"},
		{"Windows line ends kept", "x\r\n![](pictures/" + a + ")\r\ny\r\n", "x\r\ny\r\n"},
		{"the last paragraph", "x\n\n![](pictures/" + a + ")", "x\n"},
		{"the last paragraph with a break", "x\n\n![](pictures/" + a + ")\n", "x\n"},
		{"a plain link keeps its words", "See [the plan](pictures/" + a + ") now\n", "See the plan now\n"},
		{"a plain link to another stays", "[b](pictures/" + b + ")\n", "[b](pictures/" + b + ")\n"},
		{"an HTML picture", "x <img src=\"pictures/" + a + "\" width=\"200\"> y\n", "x  y\n"},
		{"an HTML picture alone", "x\n\n<img alt='' src='notes/pictures/" + a + "'/>\n\ny\n", "x\n\ny\n"},
	} {
		got, changed := unlinkPictures([]byte(tc.in), names)
		if string(got) != tc.want || changed != (tc.in != tc.want) {
			t.Errorf("%s: got %q (changed %v), want %q", tc.name, got, changed, tc.want)
		}
	}
}

func TestDeletingSeveralPicturesIsOneCommit(t *testing.T) {
	_, r := newLibrary(t)
	ctx := context.Background()
	a, _ := AddPicture(r, pngBytes, t0)
	b, _ := AddPicture(r, []byte("GIF89a-b"), t0)
	if err := DeletePictures(ctx, r, []string{a, b, a}, false, t0); err != nil {
		t.Fatal(err)
	}
	msg, err := r.Message(ref)
	if err != nil {
		t.Fatal(err)
	}
	if list, _ := ListPictures(ctx, r); strings.TrimSpace(msg) != "Delete 2 pictures" || len(list) != 0 {
		t.Fatalf("last commit = %q, left = %+v", msg, list)
	}
}

func TestAPictureIsDatedByTheCommitThatAddedIt(t *testing.T) {
	_, r := newLibrary(t)
	ctx := context.Background()
	a, _ := AddPicture(r, pngBytes, t0)
	b, _ := AddPicture(r, []byte("GIF89a-b"), t0.Add(time.Minute))
	if _, err := CreateNote(r, NoteCreate{Title: "Other work"}, t0.Add(2*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if err := DeletePictures(ctx, r, []string{a}, true, t0.Add(3*time.Minute)); err != nil {
		t.Fatal(err)
	}
	if _, err := AddPicture(r, pngBytes, t0.Add(4*time.Minute)); err != nil {
		t.Fatal(err)
	}
	list, err := ListPictures(ctx, r)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]time.Time{}
	for _, p := range list {
		got[p.Link] = p.Added
	}
	if !got[a].Equal(t0) || !got[b].Equal(t0.Add(time.Minute)) {
		t.Fatalf("added = %v", got)
	}
}

// BenchmarkListPictures lists 100 pictures, each added in its own commit, used by 300 notes.
func BenchmarkListPictures(b *testing.B) {
	_, r := newLibrary(b)
	links := make([]string, 100)
	for i := range links {
		link, err := AddPicture(r, append([]byte("GIF89a-"), byte(i), byte(i>>8)), t0.Add(time.Duration(i)*time.Minute))
		if err != nil {
			b.Fatal(err)
		}
		links[i] = link
	}
	for i := 0; i < 300; i++ {
		body := "Text.\n\n![](" + links[i%len(links)] + ")\n"
		if _, err := CreateNote(r, NoteCreate{Title: "Note", Body: body}, t0.Add(time.Duration(200+i)*time.Minute)); err != nil {
			b.Fatal(err)
		}
	}
	ctx := context.Background()
	b.ResetTimer()
	for b.Loop() {
		if list, err := ListPictures(ctx, r); err != nil || len(list) != 100 {
			b.Fatal(len(list), err)
		}
	}
}
