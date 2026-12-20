package maps

import (
	"bytes"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestLayoutJSONIsCamelCase(t *testing.T) {
	b, err := json.Marshal(sampleLayout())
	if err != nil {
		t.Fatal(err)
	}
	out := string(b)
	for _, want := range []string{`"version":1`, `"positions"`, `"view"`, `"zoom"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("json missing %s: %s", want, out)
		}
	}
	for _, bad := range []string{`"Version"`, `"Positions"`, `"View"`, `"Zoom"`} {
		if strings.Contains(out, bad) {
			t.Fatalf("json has PascalCase key %s: %s", bad, out)
		}
	}
}

func sampleLayout() Layout {
	return Layout{
		Version: SupportedVersion,
		Positions: map[string]Position{
			TagKey("go"):                                {X: 10, Y: -4.5},
			EntryKey("blog", "posts/a.md"):              {X: 120, Y: 40},
			PlanKey("0123456789abcdef0123456789abcdef"): {X: -30, Y: 0},
		},
		View: CanvasView{X: 5, Y: 6, Zoom: 1.25},
	}
}

func TestLayoutRoundTrip(t *testing.T) {
	src, err := EncodeLayout(sampleLayout())
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseLayout(src)
	if err != nil {
		t.Fatalf("ParseLayout(EncodeLayout) = %v\n%s", err, src)
	}
	if !reflect.DeepEqual(got, sampleLayout()) {
		t.Fatalf("layout = %#v, want %#v\n%s", got, sampleLayout(), src)
	}
}

func TestEncodeLayoutSortsKeys(t *testing.T) {
	src, err := EncodeLayout(sampleLayout())
	if err != nil {
		t.Fatal(err)
	}
	keys := []string{
		EntryKey("blog", "posts/a.md"),
		PlanKey("0123456789abcdef0123456789abcdef"),
		TagKey("go"),
	}
	last := -1
	for _, k := range keys {
		i := bytes.Index(src, []byte(k))
		if i < 0 {
			t.Fatalf("key %q missing from output:\n%s", k, src)
		}
		if i <= last {
			t.Fatalf("keys not in sorted order:\n%s", src)
		}
		last = i
	}
	again, err := EncodeLayout(sampleLayout())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(src, again) {
		t.Fatalf("repeat encode differs:\n%s\n---\n%s", src, again)
	}
}

func TestEmptyLayoutParses(t *testing.T) {
	for _, src := range [][]byte{nil, {}} {
		got, err := ParseLayout(src)
		if err != nil {
			t.Fatalf("ParseLayout(%q) = %v", src, err)
		}
		if got.Version != SupportedVersion {
			t.Fatalf("version = %d, want %d", got.Version, SupportedVersion)
		}
		if len(got.Positions) != 0 || got.View != (CanvasView{}) {
			t.Fatalf("layout = %#v, want empty", got)
		}
	}
}

func TestParseLayoutUnsupportedVersion(t *testing.T) {
	_, err := ParseLayout([]byte("version: 3\npositions: {}\n"))
	if !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("err = %v, want ErrUnsupportedVersion", err)
	}
}

func TestEncodeLayoutRejectsUnsupportedVersion(t *testing.T) {
	in := sampleLayout()
	in.Version = 0
	_, err := EncodeLayout(in)
	if !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("err = %v, want ErrUnsupportedVersion", err)
	}
}
