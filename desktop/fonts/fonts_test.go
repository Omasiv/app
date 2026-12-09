package fonts

import (
	"reflect"
	"testing"
)

func TestParseSystemProfilerKeepsEnabledFamiliesOnce(t *testing.T) {
	data := []byte(`{"SPFontsDataType": [
	  {"typefaces": [
	    {"family": "Avenir Next", "enabled": "yes", "valid": "yes"},
	    {"family": "Avenir Next", "enabled": "yes", "valid": "yes"}
	  ]},
	  {"typefaces": [
	    {"family": "Charter", "enabled": "no", "valid": "yes"},
	    {"family": ".SFNS", "enabled": "yes", "valid": "yes"},
	    {"family": "", "enabled": "yes", "valid": "yes"},
	    {"family": "Baskerville", "valid": "no"},
	    {"family": "academy engraved", "enabled": "yes", "valid": "yes"}
	  ]}
	]}`)
	got, err := parseSystemProfiler(data)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"academy engraved", "Avenir Next"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("families = %v, want %v", got, want)
	}
}

func TestParseSystemProfilerRejectsBadJSON(t *testing.T) {
	if _, err := parseSystemProfiler([]byte("not json")); err == nil {
		t.Fatal("want an error")
	}
}

func TestParseFcListTakesTheFirstNameOfEachLine(t *testing.T) {
	data := []byte("DejaVu Sans,DejaVu Sans Condensed\nCharter\n.Hidden\n\nCharter\n")
	got := parseFcList(data)
	want := []string{"Charter", "DejaVu Sans"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("families = %v, want %v", got, want)
	}
}

func TestFamiliesReturnsACopy(t *testing.T) {
	l := &Lister{families: []string{"Charter"}}
	l.once.Do(func() {}) // the read is done: the stored list is what Families returns
	got, _ := l.Families()
	got[0] = "changed"
	again, _ := l.Families()
	if again[0] != "Charter" {
		t.Fatalf("stored list changed through a returned slice: %v", again)
	}
}
