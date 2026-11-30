package updates

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"runtime"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

const testRepo = "omasiv/app"

// checkReq is what the updater asks with on the running platform.
func checkReq(current string) updater.CheckRequest {
	return updater.CheckRequest{
		CurrentVersion: current,
		Platform:       runtime.GOOS,
		Arch:           runtime.GOARCH,
	}
}

// releasesFixture: a newer stable release and a newer beta, so each channel has its own answer.
func releasesFixture() []fakeRel {
	return []fakeRel{
		{tag: "v0.0.3-beta.1", prerelease: true, body: []byte("beta payload")},
		{tag: "v0.0.2", body: []byte("stable payload")},
	}
}

func providerFor(t *testing.T, f *fakeGitHub, ch Channel, key ed25519.PublicKey) *channelProvider {
	t.Helper()
	p, err := newChannelProvider(ch, providerOptions{
		Repository:      testRepo,
		APIBaseURL:      f.srv.URL,
		DownloadBaseURL: f.srv.URL,
		PublicKey:       key,
	})
	if err != nil {
		t.Fatalf("newChannelProvider: %v", err)
	}
	return p
}

func TestChannelRouting(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	tests := []struct {
		name    string
		channel Channel
		current string
		want    string // "" means nothing newer
	}{
		{"stable offers the newest stable", ChannelStable, "0.0.1", "0.0.2"},
		{"stable ignores a newer beta", ChannelStable, "0.0.2", ""},
		{"beta offers the newer prerelease", ChannelBeta, "0.0.1", "0.0.3-beta.1"},
		{"beta also sees the stable", ChannelBeta, "0.0.3-beta.1", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := providerFor(t, f, tt.channel, nil)
			rel, err := p.Check(context.Background(), checkReq(tt.current))
			if err != nil {
				t.Fatalf("Check: %v", err)
			}
			switch {
			case tt.want == "" && rel != nil:
				t.Errorf("got release %s, want none", rel.Version)
			case tt.want != "" && rel == nil:
				t.Errorf("got no release, want %s", tt.want)
			case rel != nil && rel.Version != tt.want:
				t.Errorf("version = %s, want %s", rel.Version, tt.want)
			}
		})
	}
}

func TestChannelSetSwitchesProvider(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	p := providerFor(t, f, ChannelStable, nil)
	if got := p.Get(); got != ChannelStable {
		t.Fatalf("initial channel = %q", got)
	}
	p.Set(ChannelBeta)
	rel, err := p.Check(context.Background(), checkReq("0.0.1"))
	if err != nil || rel == nil {
		t.Fatalf("after Set(beta): rel=%v err=%v", rel, err)
	}
	if rel.Version != "0.0.3-beta.1" {
		t.Errorf("after Set(beta) version = %s, want 0.0.3-beta.1", rel.Version)
	}
}

func TestSignatureAttachedAndVerifies(t *testing.T) {
	priv, pub := newTestKey(t)
	f := newFakeGitHub(t, releasesFixture()...)
	sig := ed25519.Sign(priv, digest256(f.releases[1].body))
	f.signWith("v0.0.2", sig)

	p := providerFor(t, f, ChannelStable, pub)
	rel, err := p.Check(context.Background(), checkReq("0.0.1"))
	if err != nil {
		t.Fatalf("Check: %v", err)
	}
	if rel == nil || rel.Verification == nil {
		t.Fatalf("release without verification: %+v", rel)
	}
	v := rel.Verification
	if v.SignatureAlgo != "ed25519" {
		t.Errorf("SignatureAlgo = %q, want ed25519", v.SignatureAlgo)
	}
	if !bytes.Equal(v.Signature, sig) {
		t.Errorf("attached signature differs from the published one")
	}
	if !bytes.Equal(v.Digest, digest256(f.releases[1].body)) {
		t.Errorf("checksum digest from SHA256SUMS does not match the artifact")
	}
	// The updater checks the signature over the digest it computes while downloading. The same
	// check here, with the public key, proves the release is accepted.
	if !ed25519.Verify(pub, v.Digest, v.Signature) {
		t.Errorf("attached signature does not verify against the digest")
	}
}

func TestMissingSignatureFailsClosed(t *testing.T) {
	_, pub := newTestKey(t)
	f := newFakeGitHub(t, releasesFixture()...) // no signature published
	p := providerFor(t, f, ChannelStable, pub)
	rel, err := p.Check(context.Background(), checkReq("0.0.1"))
	if err == nil {
		t.Fatalf("Check succeeded without a signature (release %v)", rel)
	}
	if rel != nil {
		t.Errorf("a release came back alongside the error: %s", rel.Version)
	}
}

func TestNoKeyMeansNoSignatureRequest(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	p := providerFor(t, f, ChannelStable, nil)
	rel, err := p.Check(context.Background(), checkReq("0.0.1"))
	if err != nil || rel == nil {
		t.Fatalf("Check: rel=%v err=%v", rel, err)
	}
	if rel.Verification != nil && rel.Verification.Signature != nil {
		t.Errorf("an unsigned build attached a signature")
	}
	if n := f.sigHits.Load(); n != 0 {
		t.Errorf("unsigned build requested %d signature file(s), want none", n)
	}
}

func TestAPIErrorIsReturned(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	f.failAPI.Store(true)
	p := providerFor(t, f, ChannelStable, nil)
	rel, err := p.Check(context.Background(), checkReq("0.0.1"))
	if err == nil {
		t.Fatalf("Check against a failing API succeeded (release %v)", rel)
	}
}

func digest256(b []byte) []byte {
	sum := sha256.Sum256(b)
	return sum[:]
}
