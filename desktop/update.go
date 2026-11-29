package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/updater"
	"github.com/wailsapp/wails/v3/pkg/updater/providers/github"
)

// channel is the release channel the updater follows.
type channel string

const (
	// channelStable offers only published, non-prerelease releases.
	channelStable channel = "stable"
	// channelBeta also offers prereleases, and newer stable releases.
	channelBeta channel = "beta"
)

// channelFileName holds the persisted channel choice, inside the app's config directory.
const channelFileName = "update-channel"

// loadChannel reads the persisted channel from dir. A missing or unknown value is stable.
func loadChannel(dir string) channel {
	data, err := os.ReadFile(filepath.Join(dir, channelFileName))
	if err != nil {
		return channelStable
	}
	switch channel(strings.TrimSpace(string(data))) {
	case channelBeta:
		return channelBeta
	default:
		return channelStable
	}
}

// saveChannel persists c in dir, creating the directory if needed.
func saveChannel(dir string, c channel) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	path := filepath.Join(dir, channelFileName)
	if err := os.WriteFile(path, []byte(string(c)+"\n"), 0o600); err != nil {
		return fmt.Errorf("write update channel: %w", err)
	}
	return nil
}

// channelProvider is an updater.Provider that delegates to a stable or a beta GitHub provider,
// whichever matches the current channel. Download is stateless (the asset URL travels in the
// release metadata), so it is safe to route it to the provider that matches at download time.
type channelProvider struct {
	stable *github.Provider
	beta   *github.Provider

	mu      sync.RWMutex
	current channel
}

var _ updater.Provider = (*channelProvider)(nil)

func newChannelProvider(initial channel) (*channelProvider, error) {
	stable, err := github.New(github.Config{
		Repository:    updateRepository,
		ChecksumAsset: "SHA256SUMS",
		Prerelease:    false,
	})
	if err != nil {
		return nil, fmt.Errorf("stable update provider: %w", err)
	}
	beta, err := github.New(github.Config{
		Repository:    updateRepository,
		ChecksumAsset: "SHA256SUMS",
		Prerelease:    true,
	})
	if err != nil {
		return nil, fmt.Errorf("beta update provider: %w", err)
	}
	return &channelProvider{stable: stable, beta: beta, current: initial}, nil
}

// Set changes the channel the provider follows.
func (p *channelProvider) Set(c channel) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.current = c
}

// Get returns the channel the provider follows.
func (p *channelProvider) Get() channel {
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.current
}

// active returns the GitHub provider for the current channel.
func (p *channelProvider) active() *github.Provider {
	if p.Get() == channelBeta {
		return p.beta
	}
	return p.stable
}

// Name implements updater.Provider.
func (p *channelProvider) Name() string { return p.active().Name() }

// Check implements updater.Provider.
func (p *channelProvider) Check(
	ctx context.Context,
	req updater.CheckRequest,
) (*updater.Release, error) {
	return p.active().Check(ctx, req)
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

// updaterControl drives the in-app updater and remembers the channel choice.
type updaterControl struct {
	app       *application.App
	provider  *channelProvider
	configDir string
}

// setupUpdater configures the app's updater. It returns (nil, nil) for a development build, which
// never checks for updates, and then the caller shows no update items.
func setupUpdater(app *application.App, configDir string) (*updaterControl, error) {
	if isDevBuild() {
		return nil, nil
	}
	cp, err := newChannelProvider(loadChannel(configDir))
	if err != nil {
		return nil, err
	}
	// PublicKey stays unset until the release workflow signs artifacts (ADR 0072). Once it does,
	// set it here so signatures are mandatory and checked against this key.
	if err := app.Updater.Init(updater.Config{
		CurrentVersion: version,
		Providers:      []updater.Provider{cp},
		CheckInterval:  24 * time.Hour,
	}); err != nil {
		return nil, fmt.Errorf("init updater: %w", err)
	}
	return &updaterControl{app: app, provider: cp, configDir: configDir}, nil
}

// CheckNow checks for an update and installs it when one is found. It runs in the background and
// logs failures, so the menu click returns at once.
func (u *updaterControl) CheckNow(ctx context.Context) {
	go func() {
		if err := u.app.Updater.CheckAndInstall(ctx); err != nil {
			u.app.Logger.Error("update flow", "error", err)
		}
	}()
}

// Channel returns the channel the updater follows.
func (u *updaterControl) Channel() channel {
	return u.provider.Get()
}

// SetChannel switches the channel and persists the choice.
func (u *updaterControl) SetChannel(c channel) error {
	if c != channelStable && c != channelBeta {
		return fmt.Errorf("unknown update channel %q", c)
	}
	u.provider.Set(c)
	return saveChannel(u.configDir, c)
}
