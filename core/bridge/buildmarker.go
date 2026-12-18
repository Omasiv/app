package bridge

import (
	"context"
	"errors"
	"io/fs"
	"net/http"

	"github.com/Omasiv/app/core/buildmarker"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/sitefeed"
	"github.com/Omasiv/app/core/wire"
)

// The build marker (ADR 0088): a file the site serves with a token that each publish rewrites, so the live site shows
// a deploy has landed. The shell gives the live address; the core keeps nothing.

// BuildMarkerDraft is the draft that turns the marker on or off.
const BuildMarkerDraft = "site-files/build-marker"

// newMarkerHTTP is the HTTP client for the live check. Nil uses the default. Tests set it to reach a test server.
var newMarkerHTTP = func() *http.Client { return nil }

// markerFor returns the generator and where it keeps the marker ("" when it has none). It reads the Eleventy config when
// that is the generator, so the snapshot must have fetched it.
func markerFor(st readState) (gen, p string, err error) {
	gen = schema.DetectGenerator(st.snap.Main)
	input := "."
	if gen == "eleventy" {
		if err := st.snap.Ensure(sitefeed.EleventyConfigs()...); err != nil {
			return "", "", err
		}
		input, err = sitefeed.EleventyInput(st.snap.Main)
		if err != nil {
			return "", "", err
		}
	}
	p, ok := buildmarker.Path(gen, input)
	if !ok {
		return gen, "", nil
	}
	if err := st.snap.Ensure(p); err != nil {
		return "", "", err
	}
	return gen, p, nil
}

// buildMarkerExtra returns the marker file for the publish commit: a fresh token, when the marker is on the publish branch
// and the draft does not touch it. A draft that enables or disables the marker is published as it is.
func buildMarkerExtra(st readState, draft string) ([]repo.Change, error) {
	gen, p, err := markerFor(st)
	if err != nil || p == "" {
		return nil, err
	}
	if _, owned, err := buildmarker.Owned(st.snap.Main, gen, p); err != nil || !owned {
		return nil, err
	}
	for _, d := range st.snap.Drafts {
		if d.Name != draft {
			continue
		}
		for _, t := range d.Touched {
			if t == p {
				return nil, nil
			}
		}
	}
	token, err := buildmarker.NewToken()
	if err != nil {
		return nil, err
	}
	return []repo.Change{{Path: p, Content: buildmarker.Render(gen, token)}}, nil
}

// BuildMarkerStatus reports whether the marker is on, and whether the live site at address serves the published token.
func BuildMarkerStatus(dir, branch, prefix, username, token, address string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	gen, p, err := markerFor(st)
	if err != nil {
		return failureReply(err)
	}
	out := wire.BuildMarkerStatus{Generator: gen, Supported: p != "", State: buildmarker.Neutral}
	if p == "" {
		out.Message = "This generator has no build marker."
		return &Reply{Value: encode(out)}
	}
	published, owned, err := buildmarker.Owned(st.snap.Main, gen, p)
	if err != nil {
		return failureReply(err)
	}
	out.Enabled = owned
	if !owned {
		out.Message = "The build marker is off."
		return &Reply{Value: encode(out)}
	}
	if address == "" {
		out.Message = "Set the live address to check the deploy."
		return &Reply{Value: encode(out)}
	}
	live, liveErr := buildmarker.Live(context.Background(), newMarkerHTTP(), address)
	out.State = buildmarker.Check(published, live, liveErr)
	if liveErr != nil {
		out.Message = liveErr.Error()
	}
	return &Reply{Value: encode(out)}
}

// BuildMarkerSet turns the marker on (a draft that writes it with a fresh token) or off (a draft that deletes it). A file
// the site wrote itself is never replaced or removed.
func BuildMarkerSet(dir, branch, prefix, username, token string, enabled bool, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	gen, p, err := markerFor(st)
	if err != nil {
		return failureReply(err)
	}
	if p == "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("this generator has no build marker")})
	}
	_, owned, err := buildmarker.Owned(st.snap.Main, gen, p)
	if err != nil {
		return failureReply(err)
	}
	if enabled {
		if owned {
			return &Reply{} // already on
		}
		if _, err := fs.Stat(st.snap.Main, p); err == nil {
			return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("the site has its own file where the build marker goes")})
		}
		tok, err := buildmarker.NewToken()
		if err != nil {
			return failureReply(err)
		}
		hash, err := st.s.Save(BuildMarkerDraft, []repo.Change{{Path: p, Content: buildmarker.Render(gen, tok)}}, signature(name, email))
		if err != nil {
			return failureReply(err)
		}
		return &Reply{Draft: BuildMarkerDraft, Value: hash.String()}
	}
	if _, err := fs.Stat(st.snap.Main, p); errors.Is(err, fs.ErrNotExist) {
		return &Reply{} // already off
	}
	if !owned {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("the site has its own file where the build marker goes; it is not removed")})
	}
	hash, err := st.s.Save(BuildMarkerDraft, []repo.Change{{Path: p, Delete: true}}, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Draft: BuildMarkerDraft, Value: hash.String()}
}
