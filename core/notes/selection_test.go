package notes

import "testing"

func TestSliceUTF16(t *testing.T) {
	got, err := SliceUTF16("a😀b", 1, 3)
	if err != nil || got != "😀" {
		t.Fatalf("SliceUTF16() = %q, %v", got, err)
	}
	if _, err := SliceUTF16("a😀b", 1, 2); err == nil {
		t.Fatal("expected a range splitting a surrogate pair to fail")
	}
}
