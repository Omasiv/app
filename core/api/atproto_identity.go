package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/omasiv/app/core/atproto"
	"github.com/omasiv/app/core/secrets"
)

// Atproto identities (ADR 0016): an atproto account signed in on this device
// through OAuth. The session (tokens, DPoP key, nonce) lives only in the
// secrets store under atproto:<id>; atproto.json holds who it is.

const atprotoFile = "atproto.json"

const atprotoVersion = 1

// atprotoSignInTimeout bounds how long a browser sign-in may take.
const atprotoSignInTimeout = 10 * time.Minute

var (
	// ErrAtprotoInUse: a site publishes as this identity.
	ErrAtprotoInUse = errors.New("atproto identity is used by a site")
	// ErrAtprotoNoSession: the identity has no usable session on this device; sign in again.
	ErrAtprotoNoSession = errors.New("this atproto account needs signing in again")
)

// AtprotoIdentity is an atproto account on this device. It never holds tokens.
type AtprotoIdentity struct {
	ID        string    `json:"id"`
	Handle    string    `json:"handle"`
	DID       string    `json:"did"`
	PDS       string    `json:"pds"`
	CreatedAt time.Time `json:"createdAt"`
	// CanReact: this device's session may write likes. An identity signed in before likes existed
	// must sign in again to allow them.
	CanReact bool `json:"canReact"`
}

// AtprotoSignIn is a sign-in waiting for the user in the browser.
type AtprotoSignIn struct {
	ID      string `json:"id"`
	AuthURL string `json:"authUrl"` // open in the browser
}

type atprotoDoc struct {
	Version    int               `json:"version"`
	Identities []AtprotoIdentity `json:"identities"`
}

// atprotoSecret is the keychain value: one JSON so a refresh rewrites
// tokens, nonce and expiry together.
type atprotoSecret struct {
	Metadata    atproto.SessionMetadata `json:"metadata"`
	Credentials atproto.Credentials     `json:"credentials"`
}

type atprotoSignIn struct {
	cancel context.CancelFunc
	done   chan atprotoLogin
}

type atprotoLogin struct {
	session atproto.Session
	err     error
}

func atprotoSecretKey(id string) string { return "atproto:" + id }

// atprotoScopes is what the app asks for: Standard.site records, Bluesky
// posts and blobs (card thumbnails, icons).
func atprotoScopes() string {
	return strings.Join(atproto.ScopesForCapabilities(
		atproto.CapabilityStandardSitePublication,
		atproto.CapabilityStandardSiteDocuments,
		atproto.CapabilityBlueskyPosting,
		atproto.CapabilityBlueskyReactions,
		atproto.CapabilityBlobs,
	), " ")
}

func loadAtproto(dir string) (map[string]AtprotoIdentity, error) {
	out := map[string]AtprotoIdentity{}
	b, err := os.ReadFile(filepath.Join(dir, atprotoFile))
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read atproto identities: %w", err)
	}
	var doc atprotoDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", atprotoFile, err)
	}
	if doc.Version > atprotoVersion {
		return nil, fmt.Errorf(
			"api: atproto identities version %d is newer than this app supports (%d)",
			doc.Version,
			atprotoVersion,
		)
	}
	for _, x := range doc.Identities {
		out[x.ID] = x
	}
	return out, nil
}

func saveAtproto(dir string, m map[string]AtprotoIdentity) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(
		atprotoDoc{Version: atprotoVersion, Identities: sortedAtproto(m)},
		"",
		"  ",
	)
	if err != nil {
		return fmt.Errorf("api: encode atproto identities: %w", err)
	}
	return writeFileAtomic(dir, atprotoFile, append(b, '\n'), "atproto identities")
}

func sortedAtproto(m map[string]AtprotoIdentity) []AtprotoIdentity {
	out := make([]AtprotoIdentity, 0, len(m))
	for _, x := range m {
		out = append(out, x)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (s *Service) atprotoClient() *atproto.Client {
	return atproto.NewClientWith(s.httpc, s.lookupTXT)
}

// ListAtproto returns this device's atproto identities, ordered by ID.
func (s *Service) ListAtproto() ([]AtprotoIdentity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	list := sortedAtproto(s.atproto)
	for i := range list {
		list[i].CanReact = s.canReact(list[i].ID)
	}
	return list, nil
}

// canReact reads the identity's stored session scope.
func (s *Service) canReact(id string) bool {
	v, err := s.store.Get(atprotoSecretKey(id))
	if err != nil {
		return false
	}
	var sec atprotoSecret
	if json.Unmarshal([]byte(v), &sec) != nil {
		return false
	}
	return atproto.ScopeAllowsLikes(sec.Credentials.Scope)
}

// StartAtprotoSignIn resolves the handle and starts OAuth. It returns the
// URL to open in the browser; follow it with WaitAtprotoSignIn. The app
// identifies itself with the development localhost client for now (ADR 0016).
func (s *Service) StartAtprotoSignIn(ctx context.Context, handle string) (AtprotoSignIn, error) {
	if strings.TrimSpace(handle) == "" {
		return AtprotoSignIn{}, errors.New("enter your handle, e.g. alice.bsky.social")
	}
	s.mu.Lock()
	if len(s.atprotoSignIns) >= maxSignIns {
		s.mu.Unlock()
		return AtprotoSignIn{}, errors.New("api: too many sign-ins in progress")
	}
	id, err := s.newIDLocked(func(id string) bool { _, ok := s.atprotoSignIns[id]; return ok })
	s.mu.Unlock()
	if err != nil {
		return AtprotoSignIn{}, err
	}
	loginCtx, cancel := context.WithTimeout(context.Background(), atprotoSignInTimeout)
	urls := make(chan string, 1)
	si := &atprotoSignIn{cancel: cancel, done: make(chan atprotoLogin, 1)}
	go func() {
		sess, err := s.atprotoClient().
			LoginWithScope(loginCtx, handle, atprotoScopes(), func(u string) error {
				urls <- u
				return nil
			})
		si.done <- atprotoLogin{session: sess, err: err}
	}()
	select {
	case u := <-urls:
		s.mu.Lock()
		s.atprotoSignIns[id] = si
		s.mu.Unlock()
		return AtprotoSignIn{ID: id, AuthURL: u}, nil
	case r := <-si.done:
		cancel()
		return AtprotoSignIn{}, fmt.Errorf("api: atproto sign-in: %w", r.err)
	case <-ctx.Done():
		cancel()
		return AtprotoSignIn{}, ctx.Err()
	}
}

// WaitAtprotoSignIn waits for the browser to finish and saves the identity.
// Signing in again as a known DID replaces its session.
func (s *Service) WaitAtprotoSignIn(ctx context.Context, signInID string) (AtprotoIdentity, error) {
	s.mu.Lock()
	si, ok := s.atprotoSignIns[signInID]
	s.mu.Unlock()
	if !ok {
		return AtprotoIdentity{}, ErrNotFound
	}
	defer func() {
		si.cancel()
		s.mu.Lock()
		delete(s.atprotoSignIns, signInID)
		s.mu.Unlock()
	}()
	var r atprotoLogin
	select {
	case r = <-si.done:
	case <-ctx.Done():
		return AtprotoIdentity{}, ctx.Err()
	}
	if r.err != nil {
		if errors.Is(r.err, context.Canceled) {
			return AtprotoIdentity{}, ErrSignInCancelled
		}
		return AtprotoIdentity{}, fmt.Errorf("api: atproto sign-in: %w", r.err)
	}
	return s.saveAtprotoLogin(r.session)
}

// CancelAtprotoSignIn stops a sign-in in progress.
func (s *Service) CancelAtprotoSignIn(signInID string) error {
	s.mu.Lock()
	si, ok := s.atprotoSignIns[signInID]
	s.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	si.cancel()
	return nil
}

func (s *Service) saveAtprotoLogin(sess atproto.Session) (AtprotoIdentity, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	var x AtprotoIdentity
	for _, old := range s.atproto {
		if old.DID == sess.Identity.DID {
			x = old
		}
	}
	isNew := x.ID == ""
	if isNew {
		id, err := s.newIDLocked(func(id string) bool { _, ok := s.atproto[id]; return ok })
		if err != nil {
			return AtprotoIdentity{}, err
		}
		x = AtprotoIdentity{ID: id, DID: sess.Identity.DID, CreatedAt: s.now().UTC()}
	}
	old := x
	x.Handle, x.PDS = sess.Identity.Handle, sess.Identity.PDS
	if err := s.writeAtprotoSession(x.ID, sess); err != nil {
		return AtprotoIdentity{}, err
	}
	s.atproto[x.ID] = x
	if err := saveAtproto(s.dataDir, s.atproto); err != nil {
		if isNew {
			delete(s.atproto, x.ID)
			_ = s.store.Delete(atprotoSecretKey(x.ID))
		} else {
			s.atproto[x.ID] = old
		}
		return AtprotoIdentity{}, err
	}
	// Report the same CanReact that ListAtproto would, so the row a sign-in returns is not
	// flagged "Needs sign-in" until the list is reloaded.
	x.CanReact = s.canReact(x.ID)
	return x, nil
}

func (s *Service) writeAtprotoSession(id string, sess atproto.Session) error {
	creds, err := sess.Credentials()
	if err != nil {
		return fmt.Errorf("api: save atproto session: %w", err)
	}
	b, err := json.Marshal(atprotoSecret{Metadata: sess.Metadata(), Credentials: creds})
	if err != nil {
		return fmt.Errorf("api: save atproto session: %w", err)
	}
	if err := s.store.Set(atprotoSecretKey(id), string(b)); err != nil {
		return fmt.Errorf("api: save atproto session: %w", err)
	}
	return nil
}

func (s *Service) readAtprotoSession(id string) (atproto.Session, error) {
	v, err := s.store.Get(atprotoSecretKey(id))
	if err != nil {
		return atproto.Session{}, ErrAtprotoNoSession
	}
	var sec atprotoSecret
	if err := json.Unmarshal([]byte(v), &sec); err != nil {
		return atproto.Session{}, ErrAtprotoNoSession
	}
	sess, err := atproto.NewSession(sec.Metadata, sec.Credentials)
	if err != nil {
		return atproto.Session{}, ErrAtprotoNoSession
	}
	return sess, nil
}

// RemoveAtproto deletes an identity and its session. Refused while a site
// publishes as its DID.
func (s *Service) RemoveAtproto(id string) error {
	s.mu.Lock()
	x, ok := s.atproto[id]
	s.mu.Unlock()
	if !ok {
		return ErrNotFound
	}
	if users := s.sitesPublishingAs(x.DID); len(users) > 0 {
		return fmt.Errorf(
			"api: remove atproto identity: %w: %s",
			ErrAtprotoInUse,
			strings.Join(users, ", "),
		)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.store.Delete(atprotoSecretKey(id)); err != nil &&
		!errors.Is(err, secrets.ErrNotFound) {
		return fmt.Errorf("api: remove atproto identity: %w", err)
	}
	delete(s.atproto, id)
	return saveAtproto(s.dataDir, s.atproto)
}

// atprotoSessions gives the XRPC client sessions by DID, refreshed before use
// and after a refused token, one refresh per identity at a time.
type atprotoSessions struct {
	s *Service
}

func (a atprotoSessions) identityFor(did string) (AtprotoIdentity, *sync.Mutex, bool) {
	a.s.mu.Lock()
	defer a.s.mu.Unlock()
	for _, x := range a.s.atproto {
		if x.DID == did {
			l, ok := a.s.atprotoMu[x.ID]
			if !ok {
				l = &sync.Mutex{}
				a.s.atprotoMu[x.ID] = l
			}
			return x, l, true
		}
	}
	return AtprotoIdentity{}, nil, false
}

func (a atprotoSessions) LoadSession(ctx context.Context, did string) (atproto.Session, error) {
	x, lock, ok := a.identityFor(did)
	if !ok {
		return atproto.Session{}, ErrAtprotoNoSession
	}
	lock.Lock()
	defer lock.Unlock()
	sess, err := a.s.readAtprotoSession(x.ID)
	if err != nil {
		return sess, err
	}
	if exp := sess.AccessTokenExpiresAt; exp != nil && !a.s.now().Add(time.Minute).Before(*exp) {
		return a.refreshLocked(ctx, x.ID, sess)
	}
	return sess, nil
}

func (a atprotoSessions) LoadActiveSession(context.Context) (atproto.Session, error) {
	return atproto.Session{}, errors.New("api: atproto calls name their identity")
}

func (a atprotoSessions) RefreshSession(
	ctx context.Context,
	_ *atproto.Client,
	did string,
) (atproto.Session, error) {
	x, lock, ok := a.identityFor(did)
	if !ok {
		return atproto.Session{}, ErrAtprotoNoSession
	}
	lock.Lock()
	defer lock.Unlock()
	sess, err := a.s.readAtprotoSession(x.ID)
	if err != nil {
		return sess, err
	}
	return a.refreshLocked(ctx, x.ID, sess)
}

func (a atprotoSessions) refreshLocked(
	ctx context.Context,
	id string,
	sess atproto.Session,
) (atproto.Session, error) {
	next, err := a.s.atprotoClient().RefreshSession(ctx, sess)
	if err != nil {
		return atproto.Session{}, fmt.Errorf("%w: %v", ErrAtprotoNoSession, err)
	}
	if err := a.s.writeAtprotoSession(id, next); err != nil {
		return atproto.Session{}, err
	}
	return next, nil
}

func (a atprotoSessions) SaveSession(_ context.Context, sess atproto.Session, _ bool) error {
	x, lock, ok := a.identityFor(sess.Identity.DID)
	if !ok {
		return ErrAtprotoNoSession
	}
	lock.Lock()
	defer lock.Unlock()
	// The caller's copy may predate a refresh by another call: keep the
	// stored tokens and take only its nonce, unless it is the same session.
	stored, err := a.s.readAtprotoSession(x.ID)
	if err != nil {
		return err
	}
	if stored.AccessToken != sess.AccessToken {
		stored.DPoPNonce = sess.DPoPNonce
		return a.s.writeAtprotoSession(x.ID, stored)
	}
	return a.s.writeAtprotoSession(x.ID, sess)
}

// atprotoSession is a fresh session for did and an XRPC client using it.
func (s *Service) atprotoSession(
	ctx context.Context,
	did string,
) (atproto.Session, *atproto.XRPCClient, error) {
	store := atprotoSessions{s: s}
	sess, err := store.LoadSession(ctx, did)
	if err != nil {
		return atproto.Session{}, nil, err
	}
	return sess, atproto.NewXRPCClient(s.httpc, store), nil
}

// sitesPublishingAs names the sites whose atproto or Bluesky config names did.
func (s *Service) sitesPublishingAs(did string) []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.sitesUsingLocked(
		func(site SiteSummary) bool { return site.AtprotoDID == did || site.BlueskyDID == did },
	)
}
