package updates

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// checksumAsset is the release asset holding "<sha256>  <file>" lines for every artifact.
const checksumAsset = "SHA256SUMS"

// providerOptions are the parts of the update source that a test points somewhere else.
type providerOptions struct {
	// Repository is "owner/name" on GitHub.
	Repository string
	// APIBaseURL overrides https://api.github.com.
	APIBaseURL string
	// DownloadBaseURL overrides https://github.com, the host of the release asset URLs
	// that carry signatures.
	DownloadBaseURL string
	// PublicKey, when set, makes a signature mandatory on every release.
	PublicKey []byte
}

// channelProvider is an updater.Provider that delegates to a stable or a beta GitHub provider,
// whichever matches the current channel. It also attaches each release's Ed25519 signature.
// Download is stateless (the asset URL travels in the release metadata), so it is safe to route it
// to the provider that matches at download time.
type channelProvider struct {
	stable *github.Provider
	beta   *github.Provider
	opts   providerOptions
	client *http.Client

	mu      sync.RWMutex
	current Channel
}

var _ updater.Provider = (*channelProvider)(nil)

func newChannelProvider(initial Channel, opts providerOptions) (*channelProvider, error) {
	base := github.Config{
		Repository:    opts.Repository,
		BaseURL:       opts.APIBaseURL,
		ChecksumAsset: checksumAsset,
	}
	stableCfg, betaCfg := base, base
	betaCfg.Prerelease = true
	stable, err := github.New(stableCfg)
	if err != nil {
		return nil, fmt.Errorf("stable update provider: %w", err)
	}
	beta, err := github.New(betaCfg)
	if err != nil {
		return nil, fmt.Errorf("beta update provider: %w", err)
	}
	if opts.DownloadBaseURL == "" {
		opts.DownloadBaseURL = "https://github.com"
	}
	return &channelProvider{
		stable:  stable,
		beta:    beta,
		opts:    opts,
		client:  &http.Client{Timeout: 30 * time.Second},
		current: initial,
	}, nil
}

// Set changes the channel the provider follows.
func (p *channelProvider) Set(c Channel) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.current = c
}

// Get returns the channel the provider follows.
func (p *channelProvider) Get() Channel {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.current
}

// active returns the GitHub provider for the current channel.
func (p *channelProvider) active() *github.Provider {
	if p.Get() == ChannelBeta {
		return p.beta
	}
	return p.stable
}

// Name implements updater.Provider.
func (p *channelProvider) Name() string { return p.active().Name() }

// Check implements updater.Provider. With a public key configured, the release's signature is
// fetched and attached; a release without one is refused by the updater, so it fails closed.
func (p *channelProvider) Check(
	ctx context.Context,
	req updater.CheckRequest,
) (*updater.Release, error) {
	rel, err := p.active().Check(ctx, req)
	if err != nil || rel == nil || len(p.opts.PublicKey) == 0 {
		return rel, err
	}
	if err := p.attachSignature(ctx, rel); err != nil {
		return nil, err
	}
	return rel, nil
}

// attachSignature downloads "<artifact>.sig" from the release and sets it on rel. The signature
// is over the artifact's SHA-256, the digest the updater computes while it downloads.
func (p *channelProvider) attachSignature(ctx context.Context, rel *updater.Release) error {
	tag, _ := rel.Metadata["github.release.tag"].(string)
	if tag == "" || rel.Artifact.Filename == "" {
		return fmt.Errorf(
			"update %s: release has no tag or artifact name to find its signature",
			rel.Version,
		)
	}
	sigURL := strings.TrimRight(p.opts.DownloadBaseURL, "/") + "/" + p.opts.Repository +
		"/releases/download/" + url.PathEscape(tag) + "/" + url.PathEscape(rel.Artifact.Filename) +
		signatureSuffix
	sig, err := p.fetch(ctx, sigURL)
	if err != nil {
		return fmt.Errorf("update %s: signature: %w", rel.Version, err)
	}
	if rel.Verification == nil {
		rel.Verification = &updater.Verification{}
	}
	rel.Verification.Signature = sig
	rel.Verification.SignatureAlgo = signatureAlgo
	return nil
}

// fetch returns the body of a small file at u, which must be an https URL.
func (p *channelProvider) fetch(ctx context.Context, u string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSignatureBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxSignatureBytes {
		return nil, fmt.Errorf("file is larger than %d bytes", maxSignatureBytes)
	}
	return body, nil
}

// Download implements updater.Provider.
func (p *channelProvider) Download(
	ctx context.Context,
	r *updater.Release,
	dst io.Writer,
	onProgress func(written, total int64),
) error {
	return p.active().Download(ctx, r, dst, onProgress)
}
