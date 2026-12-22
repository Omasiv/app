package bridge

import (
	"context"
	"encoding/base64"
	"net/http"
	"time"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/siteicon"
	"github.com/Omasiv/app/core/wire"
)

// siteIconTimeout bounds reading the live page and its icons.
const siteIconTimeout = 30 * time.Second

// SiteIcons lists the icons the live site at liveURL offers, best first (ADR 0193). It reads the network only when the
// person asks; the shell keeps the one chosen.
func SiteIcons(liveURL string) *Reply {
	ctx, cancel := context.WithTimeout(context.Background(), siteIconTimeout)
	defer cancel()
	found, err := siteicon.Find(ctx, &http.Client{Timeout: siteIconTimeout}, liveURL)
	if err != nil {
		return failureReply(&repo.Error{Code: repo.CodeNotFound, Err: err})
	}
	out := make([]wire.SiteIcon, 0, len(found))
	for _, c := range found {
		out = append(out, wire.SiteIcon{
			URL: c.URL, Type: c.Type, Size: len(c.Data), TooLarge: c.TooLarge,
			Data: base64.StdEncoding.EncodeToString(c.Data),
		})
	}
	return &Reply{Value: encode(out)}
}

// SiteUnpushed names the site's drafts with saves that are not on the host: the ones with a local ref, which sync
// removes once it has pushed (ADR 0013, 0193). It reads this device's copy only.
func SiteUnpushed(dir, branch, prefix string) *Reply {
	s, err := openRead(dir, branch, prefix, "", "")
	if err != nil {
		return failureReply(err)
	}
	drafts, err := s.ListDrafts()
	if err != nil {
		return failureReply(err)
	}
	out := []string{}
	for _, d := range drafts {
		if d.Local {
			out = append(out, d.Name)
		}
	}
	return &Reply{Value: encode(out)}
}
