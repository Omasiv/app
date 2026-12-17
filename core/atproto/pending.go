package atproto

import (
	"encoding/json"
	"errors"
)

// pendingData is a Pending as it is written down: every field the exchange needs.
type pendingData struct {
	Identity    Identity
	Server      AuthorizationServer
	ClientID    string
	RedirectURI string
	State       string
	Verifier    string
	Nonce       string
	Scope       string
	DPoPKey     []byte // PKCS#8
}

// Marshal writes the sign-in down so that another call can finish it. The result holds the verifier and the DPoP
// key: the shell keeps it in its secrets store for the sign-in's short life, and drops it afterwards.
func (p *Pending) Marshal() ([]byte, error) {
	if p == nil || p.key == nil {
		return nil, errors.New("atproto: there is no sign-in to write down")
	}
	key, err := p.key.marshalPrivateKey()
	if err != nil {
		return nil, err
	}
	return json.Marshal(pendingData{
		Identity: p.identity, Server: p.server, ClientID: p.clientID, RedirectURI: p.redirectURI,
		State: p.state, Verifier: p.verifier, Nonce: p.nonce, Scope: p.scope, DPoPKey: key,
	})
}

// ParsePending reads a sign-in written down by Marshal. It refuses what it cannot read.
func ParsePending(b []byte) (*Pending, error) {
	var d pendingData
	if err := json.Unmarshal(b, &d); err != nil {
		return nil, invalid("the sign-in to finish is not one this app started")
	}
	key, err := parseDPoPPrivateKey(d.DPoPKey)
	if err != nil || d.State == "" || d.Verifier == "" || d.ClientID == "" {
		return nil, invalid("the sign-in to finish is not one this app started")
	}
	return &Pending{
		identity: d.Identity, server: d.Server, clientID: d.ClientID, redirectURI: d.RedirectURI,
		state: d.State, verifier: d.Verifier, nonce: d.Nonce, key: key, scope: d.Scope,
	}, nil
}
