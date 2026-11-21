package api

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/webxsid/pressroom/core/hosts"
)

var (
	// ErrSignInExpired: the code expired before the user finished.
	ErrSignInExpired = errors.New("the sign-in code expired")
	// ErrSignInDenied: the user cancelled on the host's page.
	ErrSignInDenied = errors.New("sign-in was cancelled on the host")
	// ErrSignInCancelled: CancelSignIn was called.
	ErrSignInCancelled = errors.New("sign-in was cancelled")
)

const (
	// maxSignIns is how many sign-ins may be in progress at once.
	maxSignIns = 8
	// userAttempts is how often "who signed in?" is asked before giving up.
	userAttempts = 3
)

// StartSignInRequest starts a browser sign-in for a host.
type StartSignInRequest struct {
	Host      string `json:"host"`                // "github.com" or "gitlab.com"
	AccountID string `json:"accountId,omitempty"` // sign in again for this account instead of adding one
}

// SignIn is what the user needs to finish a sign-in in the browser. The
// device code behind it never leaves the core.
type SignIn struct {
	ID              string    `json:"id"`
	UserCode        string    `json:"userCode"` // to type at VerificationURI
	VerificationURI string    `json:"verificationUri"`
	ExpiresAt       time.Time `json:"expiresAt"`
}

// signIn is a sign-in in progress. It lives in memory only.
type signIn struct {
	host       string
	deviceCode string
	interval   time.Duration
	expiresAt  time.Time
	accountID  string
	started    time.Time
	waiting    bool
	cancelled  bool
	stop       context.CancelFunc // set while waiting
}

// defaultSleep waits for d or until ctx is done.
func defaultSleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// StartSignIn begins a sign-in with the host and returns the code the user
// types at the host's page. Follow it with WaitSignIn.
func (s *Service) StartSignIn(ctx context.Context, req StartSignInRequest) (SignIn, error) {
	host, err := accountHost(req.Host)
	if err != nil {
		return SignIn{}, errors.New("api: sign in: a host name is required, such as github.com")
	}
	dh, auth, _, known := s.deviceHostFor(host)
	if !known {
		return SignIn{}, fmt.Errorf(
			"api: browser sign-in for %s: %w (add an access token instead)",
			host,
			ErrNotImplemented,
		)
	}
	if !dh.Configured() {
		return SignIn{}, fmt.Errorf(
			"api: sign-in to %s is not set up in this build: %w",
			host,
			hosts.ErrNotConfigured,
		)
	}

	s.mu.Lock()
	if req.AccountID != "" {
		a, ok := s.accounts[req.AccountID]
		switch {
		case !ok:
			s.mu.Unlock()
			return SignIn{}, fmt.Errorf("api: account %s: %w", req.AccountID, ErrNotFound)
		case a.Auth != auth || a.Host != host:
			s.mu.Unlock()
			return SignIn{}, fmt.Errorf(
				"%w: account %q does not sign in through %s",
				ErrAccountMismatch,
				a.Label,
				host,
			)
		}
	}
	now := s.now()
	if !s.makeRoomLocked(now) {
		s.mu.Unlock()
		return SignIn{}, errors.New(
			"api: too many sign-ins are in progress; finish or cancel one first",
		)
	}
	s.mu.Unlock()

	dc, err := dh.StartDevice(ctx)
	if err != nil {
		return SignIn{}, fmt.Errorf("api: sign in: %w", err)
	}
	id, err := newSiteID()
	if err != nil {
		return SignIn{}, err
	}
	expires := s.now().Add(dc.ExpiresIn).UTC()

	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.makeRoomLocked(s.now()) { // others may have started meanwhile
		return SignIn{}, errors.New(
			"api: too many sign-ins are in progress; finish or cancel one first",
		)
	}
	s.signIns[id] = &signIn{
		host:       host,
		deviceCode: dc.DeviceCode,
		interval:   dc.Interval,
		expiresAt:  expires,
		accountID:  req.AccountID,
		started:    s.now(),
	}
	return SignIn{
		ID:              id,
		UserCode:        dc.UserCode,
		VerificationURI: dc.VerificationURI,
		ExpiresAt:       expires,
	}, nil
}

// CancelSignIn stops a sign-in: a WaitSignIn in progress returns
// ErrSignInCancelled, and one not yet waited for is forgotten. An unknown or
// finished sign-in is ErrNotFound.
func (s *Service) CancelSignIn(signInID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	si, ok := s.signIns[signInID]
	if !ok {
		return ErrNotFound
	}
	if !si.waiting {
		delete(s.signIns, signInID)
		return nil
	}
	si.cancelled = true
	si.stop()
	return nil
}

// WaitSignIn blocks until the sign-in finishes and returns the account it
// added or updated. It asks the host at the pace the host allows, and ends
// with ErrSignInExpired, ErrSignInDenied, ErrSignInCancelled or ctx's error.
// It may be called once per sign-in; the sign-in is forgotten when it returns.
func (s *Service) WaitSignIn(ctx context.Context, signInID string) (Account, error) {
	ctx, stop := context.WithCancel(ctx)
	defer stop()

	s.mu.Lock()
	si, ok := s.signIns[signInID]
	if !ok {
		s.mu.Unlock()
		return Account{}, ErrNotFound
	}
	if si.waiting {
		s.mu.Unlock()
		return Account{}, errors.New("api: this sign-in is already being waited for")
	}
	si.waiting, si.stop = true, stop
	deviceCode, interval, expiresAt, accountID := si.deviceCode, si.interval, si.expiresAt, si.accountID
	s.mu.Unlock()
	dh, auth, kind, known := s.deviceHostFor(si.host)
	if !known {
		return Account{}, fmt.Errorf("api: sign in: %w", ErrNotImplemented)
	}
	defer func() {
		s.mu.Lock()
		delete(s.signIns, signInID)
		s.mu.Unlock()
	}()

	// stopped explains why ctx ended: our own CancelSignIn, or the caller's.
	stopped := func() error {
		s.mu.Lock()
		defer s.mu.Unlock()
		if si.cancelled {
			return ErrSignInCancelled
		}
		return ctx.Err()
	}

	var tok hosts.Token
	var lastErr error
	for {
		// Always wait first: the host counts the interval from the code's issue.
		if err := s.sleep(ctx, interval); err != nil || ctx.Err() != nil {
			return Account{}, stopped()
		}
		if !s.now().Before(expiresAt) {
			if lastErr != nil {
				return Account{}, fmt.Errorf(
					"%w; the host could not be reached: %w",
					ErrSignInExpired,
					lastErr,
				)
			}
			return Account{}, ErrSignInExpired
		}
		var err error
		tok, err = dh.PollDevice(ctx, deviceCode)
		if err == nil {
			break
		}
		var slow *hosts.SlowDownError
		var definite *hosts.APIError
		switch {
		case ctx.Err() != nil:
			return Account{}, stopped()
		case errors.Is(err, hosts.ErrPending):
		case errors.As(err, &slow):
			// Never go below what we already wait, whatever the answer says.
			interval = max(slow.Interval, interval+5*time.Second)
		case errors.Is(err, hosts.ErrDenied):
			return Account{}, ErrSignInDenied
		case errors.Is(err, hosts.ErrExpired):
			return Account{}, ErrSignInExpired
		case errors.As(err, &definite), errors.Is(err, hosts.ErrNotConfigured):
			return Account{}, fmt.Errorf("api: sign in: %w", err)
		default:
			// The network or the host hiccuped; the code is still good.
			lastErr = err
		}
	}

	// The code is spent and the tokens are in hand: a hiccup now would cost
	// the user the whole sign-in, so ask a few times.
	var user hosts.User
	for attempt := 1; ; attempt++ {
		var err error
		if user, err = dh.User(ctx, tok.Access); err == nil {
			break
		}
		if ctx.Err() != nil {
			return Account{}, stopped()
		}
		if attempt == userAttempts || errors.Is(err, hosts.ErrUnauthorized) {
			return Account{}, fmt.Errorf("api: sign in: %w", err)
		}
		if err := s.sleep(ctx, interval); err != nil || ctx.Err() != nil {
			return Account{}, stopped()
		}
	}
	return s.saveSignInAccount(dh, auth, kind, accountID, user, tok)
}

// makeRoomLocked forgets expired sign-ins nobody is waiting for and, if the
// table is still full, the oldest one nobody is waiting for. It reports
// whether there is room for one more. Callers hold s.mu.
func (s *Service) makeRoomLocked(now time.Time) bool {
	oldest := ""
	for id, si := range s.signIns {
		if si.waiting {
			continue
		}
		if !now.Before(si.expiresAt) {
			delete(s.signIns, id)
			continue
		}
		if oldest == "" || si.started.Before(s.signIns[oldest].started) {
			oldest = id
		}
	}
	if len(s.signIns) >= maxSignIns && oldest != "" {
		delete(s.signIns, oldest)
	}
	return len(s.signIns) < maxSignIns
}
