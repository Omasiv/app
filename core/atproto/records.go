package atproto

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// ErrRecordNotFound: the PDS has no record at that key.
var ErrRecordNotFound = errors.New("atproto: record not found")

// PutRecord creates or replaces the record at collection/rkey in the
// session's repo. Idempotent: the same call twice leaves one record.
func (c *XRPCClient) PutRecord(
	ctx context.Context,
	session Session,
	collection, rkey string,
	record any,
) (RecordResult, error) {
	var out RecordResult
	err := c.do(
		ctx,
		session,
		call{method: http.MethodPost, nsid: "com.atproto.repo.putRecord", body: map[string]any{
			"repo": session.Identity.DID, "collection": collection, "rkey": rkey, "record": record,
		}},
		&out,
		false,
		false,
	)
	if err != nil {
		return RecordResult{}, err
	}
	if out.URI != RecordURI(session.Identity.DID, collection, rkey) || out.CID == "" {
		return RecordResult{}, fmt.Errorf(
			"atproto: putRecord answered an unexpected record %q",
			out.URI,
		)
	}
	return out, nil
}

// Record is a stored record and its CID.
type Record struct {
	URI   string          `json:"uri"`
	CID   string          `json:"cid"`
	Value json.RawMessage `json:"value"`
}

// GetRecord reads a record from any repo on the session's PDS.
func (c *XRPCClient) GetRecord(
	ctx context.Context,
	session Session,
	repo, collection, rkey string,
) (Record, error) {
	var out Record
	err := c.do(
		ctx,
		session,
		call{method: http.MethodGet, nsid: "com.atproto.repo.getRecord", query: url.Values{
			"repo": {repo}, "collection": {collection}, "rkey": {rkey},
		}},
		&out,
		false,
		false,
	)
	var xe *xrpcError
	if errors.As(err, &xe) && (xe.Code == "RecordNotFound" || xe.Status == http.StatusNotFound) {
		return Record{}, ErrRecordNotFound
	}
	return out, err
}

// DeleteRecord removes a record from the session's repo; a missing record is fine.
func (c *XRPCClient) DeleteRecord(
	ctx context.Context,
	session Session,
	collection, rkey string,
) error {
	return c.do(
		ctx,
		session,
		call{method: http.MethodPost, nsid: "com.atproto.repo.deleteRecord", body: map[string]any{
			"repo": session.Identity.DID, "collection": collection, "rkey": rkey,
		}},
		nil,
		false,
		false,
	)
}

// Blob is an uploaded blob, as records embed it.
type Blob struct {
	Type     string            `json:"$type"`
	Ref      map[string]string `json:"ref"`
	MimeType string            `json:"mimeType"`
	Size     int               `json:"size"`
}

// UploadBlob stores bytes on the session's PDS for a record to reference.
func (c *XRPCClient) UploadBlob(
	ctx context.Context,
	session Session,
	data []byte,
	mime string,
) (Blob, error) {
	var out struct {
		Blob Blob `json:"blob"`
	}
	if err := c.do(ctx, session, call{method: http.MethodPost, nsid: "com.atproto.repo.uploadBlob", raw: data, rawType: mime}, &out, false, false); err != nil {
		return Blob{}, err
	}
	if out.Blob.Ref["$link"] == "" {
		return Blob{}, errors.New("atproto: uploadBlob answered no blob reference")
	}
	return out.Blob, nil
}

// RecordURI is at://<did>/<collection>/<rkey>.
func RecordURI(did, collection, rkey string) string {
	return "at://" + did + "/" + collection + "/" + rkey
}

// ParseRecordURI splits an at:// record URI into its repo DID, collection and key.
func ParseRecordURI(uri string) (did, collection, rkey string, err error) {
	rest, ok := strings.CutPrefix(uri, "at://")
	parts := strings.Split(rest, "/")
	if !ok || len(parts) != 3 || !isSupportedDID(parts[0]) || parts[1] == "" ||
		!validRKey(parts[2]) {
		return "", "", "", fmt.Errorf("atproto: %q is not a record URI", uri)
	}
	return parts[0], parts[1], parts[2], nil
}

func validRKey(k string) bool {
	if k == "" || len(k) > 512 || k == "." || k == ".." {
		return false
	}
	for _, r := range k {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._:~-", r)) {
			return false
		}
	}
	return true
}

const tidAlphabet = "234567abcdefghijklmnopqrstuvwxyz"

// TIDClock makes record keys. The zero value is ready; share one per
// process part (a Service) so its keys never repeat.
type TIDClock struct {
	mu   sync.Mutex
	last uint64
}

// Next returns a record key: a 13-character timestamp identifier
// (microseconds since the epoch and a random clock ID, base32-sortable),
// strictly increasing for this clock.
func (c *TIDClock) Next(now time.Time) string {
	var b [2]byte
	_, _ = rand.Read(b[:])
	clock := uint64(binary.BigEndian.Uint16(b[:])) & 0x3ff
	c.mu.Lock()
	micros := uint64(now.UnixMicro())
	if micros <= c.last {
		micros = c.last + 1
	}
	c.last = micros
	c.mu.Unlock()
	v := (micros&(1<<53-1))<<10 | clock
	out := make([]byte, 13)
	for i := 12; i >= 0; i-- {
		out[i] = tidAlphabet[v&31]
		v >>= 5
	}
	return string(out)
}
