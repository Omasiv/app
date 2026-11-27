package notes

import "testing"

func TestTags(t *testing.T) {
	got := NormalizeTags([]string{" Go ", "go", "", "Notes", " notes ", "Writing"})
	want := []string{"Go", "Notes", "Writing"}
	if !equalStrings(got, want) {
		t.Fatalf("NormalizeTags() = %#v, want %#v", got, want)
	}
}
