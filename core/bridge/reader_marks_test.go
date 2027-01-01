package bridge

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/wire"
)

func TestReaderMergeMarks(t *testing.T) {
	mac, phone := t.TempDir(), t.TempDir()
	post := reader.Item{ID: "1", SourceID: "a", Published: time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC)}
	for _, dir := range []string{mac, phone} {
		if _, err := reader.NewStore(dir).Merge("a", []reader.Item{post}); err != nil {
			t.Fatal(err)
		}
	}
	merge := func(dir string, known []wire.ReaderMarks) wire.ReaderMarksMerged {
		t.Helper()
		b, err := json.Marshal(known)
		if err != nil {
			t.Fatal(err)
		}
		var out wire.ReaderMarksMerged
		mustValue(t, ReaderMergeMarks(dir, string(b)), &out)
		return out
	}
	if out := merge(mac, []wire.ReaderMarks{}); out.Changed || out.Send == nil || len(out.Send) != 0 {
		t.Fatalf("nothing is marked: %+v", out)
	}
	if r := ReaderSetRead(mac, "a", `["1"]`, true); r.Code != "" {
		t.Fatal(r.Message)
	}
	if r := ReaderMarkAllRead(mac, "b"); r.Code != "" {
		t.Fatal(r.Message)
	}
	sent := merge(mac, []wire.ReaderMarks{}).Send
	if len(sent) != 2 || len(sent[0].Marks) != 1 || sent[1].UpTo == "" {
		t.Fatalf("sent = %+v", sent)
	}
	if out := merge(phone, sent); !out.Changed || len(out.Send) != 0 {
		t.Fatalf("on the phone: %+v", out)
	}
	if n, err := reader.NewStore(phone).Unread("a"); err != nil || n != 0 {
		t.Fatalf("unread on the phone = %d, %v", n, err)
	}
	if out := merge(mac, sent); out.Changed || len(out.Send) != 0 {
		t.Fatalf("the same again: %+v", out)
	}
	for _, bad := range []string{"", `[{"sourceId":"a","upTo":"yesterday"}]`} {
		if r := ReaderMergeMarks(mac, bad); r.Code != "invalid" {
			t.Errorf("%q: code = %q", bad, r.Code)
		}
	}
}
