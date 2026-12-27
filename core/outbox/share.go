package outbox

import (
	"encoding/json"
	"fmt"
	"time"
)

// The user's devices share the queue, one record for each job (ADR 0253). The record's store refuses a save when another
// device changed the record since this one read it. That makes a job's record its lock:
//
//  1. Next marks a job as sending on this device.
//  2. The caller saves the record. If the save is refused, it hands the other device's version to Yield and does not send.
//  3. If it is accepted, the caller says so with Saved, sends, records the result with Finish, and saves again.
//
// Every other change is saved the same way; when that is refused, Merge settles which version stays.

const recordVersion = 1

// Record is a job as the devices share it. Payload is not for the caller to read.
type Record struct {
	ID      string `json:"id"`
	Rev     int    `json:"rev"` // to pass to Saved
	Payload string `json:"payload"`
}

type payload struct {
	Version int `json:"v"`
	Job     Job `json:"job"`
}

// Unsaved are the jobs this device changed and has not shared.
func (s Store) Unsaved() ([]Record, error) {
	q, err := s.Read()
	if err != nil {
		return nil, err
	}
	var out []Record
	for _, j := range q.Jobs {
		if !j.Dirty {
			continue
		}
		r := Record{ID: j.ID, Rev: j.Rev}
		j.Rev, j.Dirty = 0, false // this device's own
		b, err := json.Marshal(payload{Version: recordVersion, Job: j})
		if err != nil {
			return nil, fmt.Errorf("outbox: %w", err)
		}
		r.Payload = string(b)
		out = append(out, r)
	}
	return out, nil
}

// Saved says that a job was shared as it was at rev. A change made since is still to be shared.
func (s Store) Saved(id string, rev int) error {
	return s.write(func(q *Queue) bool {
		i := q.index(id)
		if i < 0 || !q.Jobs[i].Dirty || q.Jobs[i].Rev != rev {
			return false
		}
		q.Jobs[i].Dirty = false
		return true
	})
}

// Merge takes in jobs as the other devices left them. This device's own unsaved change stays when it knows more.
func (s Store) Merge(payloads []string, now time.Time) error {
	return s.take(payloads, now, func(local, remote Job) bool { return local.Dirty && local.outranks(remote) })
}

// Yield gives up a job this device marked as sending, because another device changed its record first.
func (s Store) Yield(payload string, now time.Time) error {
	return s.take([]string{payload}, now, func(Job, Job) bool { return false })
}

func (s Store) take(payloads []string, now time.Time, keep func(local, remote Job) bool) error {
	var jobs []Job
	for _, p := range payloads {
		var in payload
		if err := json.Unmarshal([]byte(p), &in); err != nil {
			return fmt.Errorf("outbox: a shared job can't be read: %w", err)
		}
		// One from a newer app, or one that is not what its id says, is left alone.
		if in.Version != recordVersion || in.Job.ID != ID(in.Job.Site, in.Job.Path, in.Job.Dest) {
			continue
		}
		jobs = append(jobs, in.Job)
	}
	return s.write(func(q *Queue) bool {
		changed := false
		for _, r := range jobs {
			if r.Hold.After(now) {
				q.hold(r.account(), r.Hold)
				changed = true
			}
			i := q.index(r.ID)
			if i < 0 {
				if r.settled() && !r.At.Add(KeepFor).After(now) {
					continue // a mark this device has dropped
				}
				q.Jobs = append(q.Jobs, r)
				changed = true
				continue
			}
			l := &q.Jobs[i]
			if keep(*l, r) {
				// A stop on another device reaches a post that goes back to waiting here.
				if r.Stop && l.State == Waiting && l.Attempt == r.Attempt {
					l.State, changed = Paused, true
					l.Rev++
				}
				continue
			}
			r.Rev = l.Rev
			if *l != r {
				*l, changed = r, true
			}
		}
		return changed
	})
}

// outranks says whether j, changed here, stays over r, changed by another device from the same start.
func (j Job) outranks(r Job) bool {
	switch {
	case j.Attempt != r.Attempt:
		return j.Attempt > r.Attempt
	case j.State == Sending && r.State == Sending && j.Holder != r.Holder:
		return false // the other device's claim was accepted first
	case r.State == Sending && j.State != Sending && r.Holder == j.Holder && r.Holder != "":
		return true // how the job this device was sending went
	case j.rank() != r.rank():
		return j.rank() > r.rank()
	}
	return j.At.After(r.At)
}

// rank orders the states of one attempt by how much they say about a post that is out.
func (j Job) rank() int {
	switch j.State {
	case Done:
		return 5
	case Posted:
		return 4
	case Sending:
		return 3
	case Unknown:
		return 2
	case Failed, LeftOut, SignedOut, Removed:
		return 1
	}
	return 0
}
