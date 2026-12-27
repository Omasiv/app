package outbox

import (
	"testing"
	"time"
)

// cloud is the shared records, with the rule the lock depends on: a save is refused when the record changed since the
// device last read it.
type cloud map[string]struct {
	payload string
	version int
}

// device is one of the user's devices, with the versions of the records it has read.
type device struct {
	Store
	name string
	c    cloud
	seen map[string]int
}

func newDevice(t *testing.T, name string, c cloud) *device {
	t.Helper()
	return &device{Store: store(t), name: name, c: c, seen: map[string]int{}}
}

func (d *device) here() Here { return Here{Device: d.name, Accounts: here.Accounts, Sites: here.Sites} }

func (d *device) pull(t *testing.T, now time.Time) {
	t.Helper()
	var in []string
	for id, r := range d.c {
		if d.seen[id] != r.version {
			d.seen[id] = r.version
			in = append(in, r.payload)
		}
	}
	ok(t, d.Merge(in, now))
}

// save saves one record and says whether it was accepted.
func (d *device) save(t *testing.T, r Record) bool {
	t.Helper()
	if d.c[r.ID].version != d.seen[r.ID] {
		return false
	}
	v := d.c[r.ID].version + 1
	d.c[r.ID] = struct {
		payload string
		version int
	}{r.Payload, v}
	d.seen[r.ID] = v
	ok(t, d.Saved(r.ID, r.Rev))
	return true
}

// push shares every change, merging when a save is refused.
func (d *device) push(t *testing.T, now time.Time) {
	t.Helper()
	for range 3 {
		rs, err := d.Unsaved()
		ok(t, err)
		for _, r := range rs {
			d.save(t, r)
		}
		d.pull(t, now)
	}
}

// claim takes the next job and has it accepted. nil when there is none, or another device was first.
func (d *device) claim(t *testing.T, now time.Time) *Job {
	t.Helper()
	due, err := d.Next(d.here(), now)
	ok(t, err)
	if due.Job == nil {
		return nil
	}
	rs, err := d.Unsaved()
	ok(t, err)
	for _, r := range rs {
		if r.ID != due.Job.ID {
			continue
		}
		if d.save(t, r) {
			return due.Job
		}
		d.seen[r.ID] = d.c[r.ID].version
		ok(t, d.Yield(d.c[r.ID].payload, now))
		return nil
	}
	t.Fatal("the job is not to be shared")
	return nil
}

// pair is two devices that both have one queued post.
func pair(t *testing.T) (mac, phone *device) {
	t.Helper()
	c := cloud{}
	mac, phone = newDevice(t, "mac", c), newDevice(t, "phone", c)
	add(t, mac.Store, false, item("a", "micropub"))
	mac.push(t, start)
	phone.pull(t, start)
	want(t, phone.Store, map[string]State{"a micropub": Waiting})
	return mac, phone
}

func TestTwoDevicesThatTakeOneJobAtOnceSendItOnce(t *testing.T) {
	mac, phone := pair(t)
	// Neither has seen the other's claim.
	first, second := phone.claim(t, start), mac.claim(t, start)
	if first == nil || second != nil {
		t.Fatalf("claims = %v, %v", first, second)
	}
	want(t, mac.Store, map[string]State{"a micropub": Sending})
	ok(t, phone.Finish(first.ID, posted, start))
	phone.push(t, start)
	mac.pull(t, start)
	want(t, mac.Store, map[string]State{"a micropub": Posted})
	if mac.claim(t, start.Add(time.Hour)) != nil {
		t.Fatal("sent again")
	}
}

func TestADeviceThatGoesAwayWhileSendingLosesTheJobAsOneThatMayBeOut(t *testing.T) {
	mac, phone := pair(t)
	if phone.claim(t, start) == nil {
		t.Fatal("no claim")
	}
	mac.pull(t, start)
	due, err := mac.Next(mac.here(), start.Add(time.Minute))
	ok(t, err)
	if due.Job != nil || due.Wait != StaleAfter-time.Minute {
		t.Fatalf("too early = %+v", due)
	}
	now := start.Add(StaleAfter)
	j := mac.claim(t, now)
	if j == nil || !j.Maybe {
		t.Fatalf("taken over = %+v", j)
	}
	ok(t, mac.Finish(j.ID, Result{State: Unknown}, now))
	mac.push(t, now)
	// The phone comes back with the answer it had: the post is out.
	ok(t, phone.Finish(j.ID, posted, now))
	phone.push(t, now)
	mac.pull(t, now)
	want(t, phone.Store, map[string]State{"a micropub": Posted})
	want(t, mac.Store, map[string]State{"a micropub": Posted})
}

func TestAStopOnAnotherDeviceComesBeforeAClaim(t *testing.T) {
	mac, phone := pair(t)
	ok(t, mac.Stop(start))
	mac.push(t, start)
	if phone.claim(t, start) != nil {
		t.Fatal("sent after the stop")
	}
	want(t, phone.Store, map[string]State{"a micropub": Paused})
	ok(t, phone.Resume(start))
	phone.push(t, start)
	mac.pull(t, start)
	if mac.claim(t, start) == nil {
		t.Fatal("not sent after the resume")
	}
}

func TestAStopReachesAPostAnotherDeviceIsSending(t *testing.T) {
	mac, phone := pair(t)
	j := phone.claim(t, start)
	mac.pull(t, start)
	ok(t, mac.Stop(start))
	mac.push(t, start)
	ok(t, phone.Finish(j.ID, Result{State: Waiting, Reason: "offline"}, start))
	phone.push(t, start)
	mac.pull(t, start)
	want(t, phone.Store, map[string]State{"a micropub": Paused})
	want(t, mac.Store, map[string]State{"a micropub": Paused})
}

func TestADeviceThatWasAwayLearnsThatAPostIsDone(t *testing.T) {
	mac, phone := pair(t)
	j := mac.claim(t, start)
	ok(t, mac.Finish(j.ID, posted, start))
	ok(t, mac.Linked([]string{j.ID}, start))
	mac.push(t, start)
	// The phone still has it waiting, and its claim is refused.
	if phone.claim(t, start.Add(time.Hour)) != nil {
		t.Fatal("sent again")
	}
	want(t, phone.Store, map[string]State{})
	// The mark goes after a while.
	if _, err := phone.Next(phone.here(), start.Add(KeepFor)); err != nil {
		t.Fatal(err)
	}
	if q, _ := phone.Read(); len(q.Jobs) != 0 {
		t.Fatalf("still there: %+v", q.Jobs)
	}
}

func TestThePaceIsKeptOverDevices(t *testing.T) {
	mac, phone := pair(t)
	add(t, mac.Store, false, item("b", "micropub"))
	mac.push(t, start)
	j := mac.claim(t, start)
	ok(t, mac.Finish(j.ID, posted, start))
	mac.push(t, start)
	phone.pull(t, start)
	if d, _ := phone.Next(phone.here(), start.Add(time.Second)); d.Job != nil || d.Wait != Pace-time.Second {
		t.Fatalf("too soon = %+v", d)
	}
	if phone.claim(t, start.Add(Pace)) == nil {
		t.Fatal("not sent after the pace")
	}
}

func TestAnotherDevicesLinksAreLeftToItForAWhile(t *testing.T) {
	mac, phone := pair(t)
	j := phone.claim(t, start)
	ok(t, phone.Finish(j.ID, posted, start))
	phone.push(t, start)
	mac.pull(t, start)
	if d := next(t, mac.Store, start.Add(LinksEvery)); len(d.Links) != 0 || d.Wait != othersLinks {
		t.Fatalf("due = %+v", d)
	}
	if d := next(t, mac.Store, start.Add(LinksEvery+othersLinks)); len(d.Links) != 1 {
		t.Fatalf("due = %+v", d)
	}
}

func TestAChangeMadeDuringASaveIsStillShared(t *testing.T) {
	mac, _ := pair(t)
	ok(t, mac.Stop(start))
	rs, err := mac.Unsaved()
	ok(t, err)
	ok(t, mac.Resume(start))
	ok(t, mac.Saved(rs[0].ID, rs[0].Rev))
	if rs, _ := mac.Unsaved(); len(rs) != 1 {
		t.Fatalf("unsaved = %+v", rs)
	}
}

func TestAJobFromANewerAppIsLeftAlone(t *testing.T) {
	s := store(t)
	ok(t, s.Merge([]string{`{"v":2,"job":{"id":"x"}}`, `{"v":1,"job":{"id":"x","site":"s"}}`}, start))
	want(t, s, map[string]State{})
}

func TestAnOldMarkDoesNotComeBack(t *testing.T) {
	a, b := store(t), store(t)
	add(t, a, false, item("a", "bluesky"))
	ok(t, a.RemoveSite("s1", start))
	rs, err := a.Unsaved()
	ok(t, err)
	ok(t, b.Merge([]string{rs[0].Payload}, start.Add(KeepFor)))
	if q, err := b.Read(); err != nil || len(q.Jobs) != 0 {
		t.Fatalf("jobs = %+v, %v", q.Jobs, err)
	}
	ok(t, b.Merge([]string{rs[0].Payload}, start.Add(KeepFor-time.Second)))
	if q, err := b.Read(); err != nil || len(q.Jobs) != 1 {
		t.Fatalf("a newer mark is not kept: %+v, %v", q.Jobs, err)
	}
}
