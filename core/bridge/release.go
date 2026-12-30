package bridge

import (
	"context"
	"net/http"
	"time"

	"github.com/Omasiv/app/core/release"
	"github.com/Omasiv/app/core/wire"
)

const releaseTimeout = 20 * time.Second

// releaseAPI is a variable so that a test can answer.
var releaseAPI = release.API

// ReleaseUpdate asks GitHub whether there is a newer direct download than current (ADR 0272). Its version is empty when
// there is none.
func ReleaseUpdate(current string) *Reply {
	ctx, cancel := context.WithTimeout(context.Background(), releaseTimeout)
	defer cancel()
	found, err := release.Check(ctx, &http.Client{Timeout: releaseTimeout}, releaseAPI, current)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.ReleaseUpdate{Version: found.Version, Download: found.Download, Page: found.Page})}
}
