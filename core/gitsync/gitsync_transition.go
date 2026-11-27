package gitsync

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/go-git/go-git/v6/plumbing"
)

const transitionRef = "main/transition"

type mainTransition struct {
	Kind      string            `json:"kind"`
	Branch    string            `json:"branch,omitempty"`
	Local     string            `json:"local,omitempty"`
	Synced    string            `json:"synced,omitempty"`
	Map       map[string]string `json:"map,omitempty"`
	ClearHeld bool              `json:"clearHeld,omitempty"`
	GitDone   bool              `json:"gitDone,omitempty"`
}

// startTransition durably records the desired final state before any related refs move.
func (r *Repo) startTransition(t mainTransition) error {
	if err := r.persistTransition(t); err != nil {
		return err
	}
	return r.transitionStep("journal:write")
}

func (r *Repo) persistTransition(t mainTransition) error {
	b, err := json.Marshal(t)
	if err != nil {
		return err
	}
	o := r.r.Storer.NewEncodedObject()
	o.SetType(plumbing.BlobObject)
	w, err := o.Writer()
	if err != nil {
		return err
	}
	if _, err = w.Write(b); err != nil {
		_ = w.Close()
		return err
	}
	if err = w.Close(); err != nil {
		return err
	}
	h, err := r.r.Storer.SetEncodedObject(o)
	if err != nil {
		return err
	}
	return r.setRef(r.ownRef(transitionRef), h)
}

func (r *Repo) readTransition() (mainTransition, bool, error) {
	ref, err := r.r.Reference(r.ownRef(transitionRef), true)
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return mainTransition{}, false, nil
	}
	if err != nil {
		return mainTransition{}, false, err
	}
	o, err := r.r.Storer.EncodedObject(plumbing.BlobObject, ref.Hash())
	if err != nil {
		return mainTransition{}, false, err
	}
	reader, err := o.Reader()
	if err != nil {
		return mainTransition{}, false, err
	}
	b, readErr := io.ReadAll(reader)
	closeErr := reader.Close()
	if readErr != nil {
		return mainTransition{}, false, readErr
	}
	if closeErr != nil {
		return mainTransition{}, false, closeErr
	}
	var t mainTransition
	if err := json.Unmarshal(b, &t); err != nil {
		return t, false, fmt.Errorf("gitsync: parse main transition: %w", err)
	}
	return t, true, nil
}

func (r *Repo) recoverMainTransition() error {
	t, ok, err := r.readTransition()
	if err != nil || !ok {
		return err
	}
	switch t.Kind {
	case "resolve":
		for old, next := range t.Map {
			if err := r.setRef(r.ownRef(mainMapRefs+old), plumbing.NewHash(next)); err != nil {
				return err
			}
			if err := r.transitionStep("resolve:map:" + old); err != nil {
				return err
			}
		}
		if err := r.setRef(r.ownRef(mainSyncedSuffix), plumbing.NewHash(t.Synced)); err != nil {
			return err
		}
		if err := r.transitionStep("resolve:synced"); err != nil {
			return err
		}
		if err := r.setRef(r.ownRef(mainLocalSuffix), plumbing.NewHash(t.Local)); err != nil {
			return err
		}
		if err := r.transitionStep("resolve:local"); err != nil {
			return err
		}
		for _, ns := range []string{mainQuietRefs, mainMineRefs, mainBlockedRefs} {
			if err := r.clearNSJournal(ns, "resolve:clear:"+ns); err != nil {
				return err
			}
		}
		if t.ClearHeld {
			if err := r.removeRef(r.ownRef(mainLocalSuffix)); err != nil {
				return err
			}
			if err := r.transitionStep("resolve:remove-local"); err != nil {
				return err
			}
			if err := r.removeRef(r.ownRef(mainSyncedSuffix)); err != nil {
				return err
			}
			if err := r.transitionStep("resolve:remove-synced"); err != nil {
				return err
			}
		}
	case "detach":
		if t.GitDone {
			r.opts.URL, r.opts.Credentials = "", nil
			return nil
		}
		if err := r.setRef(r.trackingRef(t.Branch), plumbing.NewHash(t.Local)); err != nil {
			return err
		}
		if err := r.transitionStep("detach:branch"); err != nil {
			return err
		}
		if err := r.removeRef(r.ownRef(mainLocalSuffix)); err != nil {
			return err
		}
		if err := r.transitionStep("detach:remove-local"); err != nil {
			return err
		}
		if err := r.removeRef(r.ownRef(mainSyncedSuffix)); err != nil {
			return err
		}
		if err := r.transitionStep("detach:remove-synced"); err != nil {
			return err
		}
		for _, ns := range []string{mainQuietRefs, mainMineRefs, mainBlockedRefs} {
			if err := r.clearNSJournal(ns, "detach:clear:"+ns); err != nil {
				return err
			}
		}
		if err := r.r.DeleteRemote(remoteName); err != nil {
			// The remote can already be gone after a crash between deletion and marker cleanup.
			if _, lookupErr := r.r.Remote(remoteName); lookupErr == nil {
				return err
			}
		}
		if err := r.transitionStep("detach:remote"); err != nil {
			return err
		}
		r.opts.URL, r.opts.Credentials = "", nil
		t.GitDone = true
		if err := r.persistTransition(t); err != nil {
			return err
		}
		if err := r.transitionStep("detach:git-done"); err != nil {
			return err
		}
		return nil // The API keeps this journal until its persisted config is cleared.
	default:
		return fmt.Errorf("gitsync: unknown main transition %q", t.Kind)
	}
	return r.removeRef(r.ownRef(transitionRef))
}

func (r *Repo) clearNSJournal(ns, stage string) error {
	refs, err := r.r.References()
	if err != nil {
		return err
	}
	var names []plumbing.ReferenceName
	err = refs.ForEach(func(ref *plumbing.Reference) error {
		if strings.HasPrefix(ref.Name().String(), r.own(ns)) {
			names = append(names, ref.Name())
		}
		return nil
	})
	refs.Close()
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := r.removeRef(name); err != nil {
			return err
		}
		if err := r.transitionStep(stage + ":" + name.String()); err != nil {
			return err
		}
	}
	return nil
}

// RecoverTransitions completes an interrupted held-ref or unlink transaction. It is safe to call
// before every API operation; completed journals are removed (or retained only for unlink config).
func (r *Repo) RecoverTransitions() error { return r.recoverMainTransition() }

func (r *Repo) transitionStep(name string) error {
	if r.transitionHook != nil {
		return r.transitionHook(name)
	}
	return nil
}

// DetachPending reports that the git transition completed but its owning API config still needs
// to be saved. The journal stays until the caller has durably cleared that config.
func (r *Repo) DetachPending() bool {
	t, ok, err := r.readTransition()
	return err == nil && ok && t.Kind == "detach"
}

// CompleteDetach clears the recovery journal after the caller persisted its unlinked config.
func (r *Repo) CompleteDetach() error {
	t, ok, err := r.readTransition()
	if err != nil || !ok {
		return err
	}
	if t.Kind != "detach" {
		return errors.New("gitsync: another main transition is pending")
	}
	return r.removeRef(r.ownRef(transitionRef))
}
