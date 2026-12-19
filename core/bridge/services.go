package bridge

import (
	"context"
	"errors"
	"io/fs"
	"net/url"
	"slices"
	"strings"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/standardsite"
	"github.com/Omasiv/app/core/storage"
	"github.com/Omasiv/app/core/wire"
)

// StorageTest checks an object storage's keys by reading the first page of a bucket's list (ADR 0128). It writes
// nothing. A key pair alone names no bucket, so the caller gives one.
func StorageTest(endpoint, region, accessKey, secret, bucket string) *Reply {
	bucket = strings.TrimSpace(bucket)
	u, err := url.Parse(endpoint)
	switch {
	case err != nil || u.Scheme != "https" || u.Host == "":
		return invalidReply("the endpoint must start with https://")
	case bucket == "":
		return invalidReply("a bucket is needed")
	case accessKey == "" || secret == "":
		return invalidReply("both keys are needed")
	}
	s := storage.S3{
		Endpoint: endpoint, Bucket: bucket, Region: region, AccessKey: accessKey, Secret: secret, Client: newS3HTTP(),
	}
	if _, err := s.List(context.Background(), "", ""); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}

func invalidReply(msg string) *Reply {
	return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New(msg)})
}

// SiteServices returns the accounts the site's settings name (ADR 0128). It reads only what this device holds: settings
// that are not here yet are blobNotLocal, so that they are not taken for no accounts. A settings file that cannot be
// read names none, and does not hide the others.
func SiteServices(dir, branch, prefix string) *Reply {
	s, err := openRead(dir, branch, prefix, "", "")
	if err != nil {
		return failureReply(err)
	}
	_, files, err := s.Published()
	if err != nil {
		return failureReply(err)
	}
	out := wire.SiteServices{Bluesky: []string{}}
	addDID := func(did string) {
		if did != "" && !slices.Contains(out.Bluesky, did) {
			out.Bluesky = append(out.Bluesky, did)
		}
	}
	readers := []struct {
		path string
		read func([]byte)
	}{
		{schema.BlueskyFile, func(b []byte) {
			if v, err := schema.ParseBluesky(b); err == nil && v != nil {
				addDID(v.DID)
			}
		}},
		{standardsite.SettingsFile, func(b []byte) {
			if v, err := standardsite.ParseSettings(b); err == nil {
				addDID(v.DID)
			}
		}},
		{schema.FediverseFile, func(b []byte) {
			if v, err := schema.ParseFediverse(b); err == nil && v != nil {
				out.Fediverse = fullAcct(v.Acct, v.Instance)
			}
		}},
		{schema.MicropubFile, func(b []byte) {
			if v, err := schema.ParseMicropub(b); err == nil && v != nil {
				out.Micropub = v.Endpoint
			}
		}},
		{schema.DevtoFile, func(b []byte) {
			if v, err := schema.ParseDevto(b); err == nil && v != nil {
				out.Devto = v.Account
			}
		}},
	}
	for _, r := range readers {
		data, err := fs.ReadFile(files, r.path)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return failureReply(err)
		}
		r.read(data)
	}
	return &Reply{Value: encode(out)}
}

// fullAcct adds the server to an account name that has none, as a server gives its own accounts.
func fullAcct(acct, instance string) string {
	u, err := url.Parse(instance)
	if acct == "" || strings.Contains(acct, "@") || err != nil || u.Host == "" {
		return acct
	}
	return acct + "@" + u.Host
}
