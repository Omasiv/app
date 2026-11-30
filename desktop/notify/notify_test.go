package notify

import (
	"errors"
	"testing"
)

type fakeSender struct {
	allowed   bool
	requested int
	granted   bool
	sent      []string
	sendErr   error
}

func (f *fakeSender) Check() (bool, error) { return f.allowed, nil }

func (f *fakeSender) Request() (bool, error) {
	f.requested++
	f.allowed = f.granted
	return f.granted, nil
}

func (f *fakeSender) Send(id string, m Message) error {
	if f.sendErr != nil {
		return f.sendErr
	}
	f.sent = append(f.sent, id)
	return nil
}

var anyMessage = Message{Title: "t", Body: "b", Target: "about"}

func TestNotifiesWhenEveryGatePasses(t *testing.T) {
	f := &fakeSender{allowed: true}
	n := New(f, t.TempDir(), nil)
	ok, err := n.Notify(KindUpdate, anyMessage)
	if err != nil || !ok || len(f.sent) != 1 {
		t.Fatalf("ok=%v err=%v sent=%v, want one notification", ok, err, f.sent)
	}
}

func TestNeverNotifiesWhileTheWindowIsInFront(t *testing.T) {
	f := &fakeSender{allowed: true}
	n := New(f, t.TempDir(), func() bool { return true })
	if ok, _ := n.Notify(KindUpdate, anyMessage); ok || len(f.sent) != 0 {
		t.Fatalf("sent %v while the window was in front", f.sent)
	}
}

func TestAKindSwitchedOffStaysQuiet(t *testing.T) {
	dir := t.TempDir()
	if err := SavePrefs(dir, Prefs{Update: false, Crosspost: true, Sync: true}); err != nil {
		t.Fatal(err)
	}
	f := &fakeSender{allowed: true}
	n := New(f, dir, nil)
	if ok, _ := n.Notify(KindUpdate, anyMessage); ok {
		t.Fatal("an update notification went out with the switch off")
	}
	if ok, _ := n.Notify(KindCrosspost, anyMessage); !ok {
		t.Fatal("a kind still on did not notify")
	}
}

func TestAskingForPermissionHappensOnceAndNotifiesOnlyIfGranted(t *testing.T) {
	f := &fakeSender{allowed: false, granted: false}
	n := New(f, t.TempDir(), nil)
	for i := 0; i < 3; i++ {
		if ok, _ := n.Notify(KindSync, anyMessage); ok {
			t.Fatal("notified without permission")
		}
	}
	if f.requested != 1 {
		t.Fatalf("permission was requested %d times, want 1", f.requested)
	}
}

func TestPermissionGrantedLaterNotifies(t *testing.T) {
	f := &fakeSender{allowed: false, granted: true}
	n := New(f, t.TempDir(), nil)
	if ok, _ := n.Notify(KindSync, anyMessage); !ok {
		t.Fatal("a notification was not sent after permission was granted")
	}
}

func TestSendFailureIsReported(t *testing.T) {
	f := &fakeSender{allowed: true, sendErr: errors.New("no daemon")}
	n := New(f, t.TempDir(), nil)
	if ok, err := n.Notify(KindUpdate, anyMessage); ok || err == nil {
		t.Fatalf("ok=%v err=%v, want a reported failure", ok, err)
	}
}

func TestClickedTargetIsTakenOnce(t *testing.T) {
	n := New(&fakeSender{}, t.TempDir(), nil)
	n.Clicked("outbox")
	if got := n.TakePending(); got != "outbox" {
		t.Fatalf("TakePending = %q, want outbox", got)
	}
	if got := n.TakePending(); got != "" {
		t.Fatalf("a second TakePending = %q, want nothing", got)
	}
}

func TestPrefsDefaultToAllOnAndRoundTrip(t *testing.T) {
	dir := t.TempDir()
	if p := LoadPrefs(dir); !p.Update || !p.Crosspost || !p.Sync {
		t.Fatalf("defaults = %+v, want all on", p)
	}
	if err := SavePrefs(dir, Prefs{Update: true, Crosspost: false, Sync: true}); err != nil {
		t.Fatal(err)
	}
	if p := LoadPrefs(dir); p.Crosspost {
		t.Fatalf("a saved choice was not kept: %+v", p)
	}
}

func TestSetRejectsAnUnknownKind(t *testing.T) {
	p := DefaultPrefs()
	if err := p.Set(Kind("bogus"), false); err == nil {
		t.Fatal("an unknown kind was accepted")
	}
}

func TestCrosspostBodyWordsEachOutcome(t *testing.T) {
	cases := []struct {
		posted, failed int
		want           string
	}{
		{1, 0, "Posted 1 post."},
		{4, 0, "Posted 4 posts."},
		{4, 1, "Posted 4 posts, 1 failed."},
		{0, 2, "2 posts failed."},
		{0, 1, "1 post failed."},
	}
	for _, c := range cases {
		if got := CrosspostBody(c.posted, c.failed); got != c.want {
			t.Errorf("CrosspostBody(%d, %d) = %q, want %q", c.posted, c.failed, got, c.want)
		}
	}
}
