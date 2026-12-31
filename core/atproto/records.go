package atproto

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// ErrRecordNotFound: the PDS has no record at that key.
var ErrRecordNotFound = &repo.Error{Code: repo.CodeNotFound, Err: errString("no such record")}

// RecordResult is the URI and CID of a record the PDS stored.
type RecordResult struct {
	URI string `json:"uri"`
	CID string `json:"cid"`
}

// Record is a stored record, with its CID and value as JSON.
type Record struct {
	URI   string          `json:"uri"`
	CID   string          `json:"cid"`
	Value json.RawMessage `json:"value"`
}

// Blob is an uploaded blob, as records embed it.
type Blob struct {
	Type     string            `json:"$type"`
	Ref      map[string]string `json:"ref"`
	MimeType string            `json:"mimeType"`
	Size     int               `json:"size"`
}

// PutRecord creates or replaces the record at collection/rkey in the session's repo. The same call
// twice leaves one record.
func (c *Client) PutRecord(ctx context.Context, s Session, collection, rkey string, record any) (RecordResult, Session, error) {
	var out RecordResult
	s, err := c.Do(ctx, s, Request{Method: http.MethodPost, NSID: "com.atproto.repo.putRecord", Body: map[string]any{
		"repo": s.Identity.DID, "collection": collection, "rkey": rkey, "record": record,
	}}, &out)
	if err != nil {
		return RecordResult{}, s, err
	}
	if out.URI != RecordURI(s.Identity.DID, collection, rkey) || out.CID == "" {
		return RecordResult{}, s, &repo.Error{Code: repo.CodeNetwork, Err: errString("the PDS stored an unexpected record")}
	}
	return out, s, nil
}

// CreateRecord creates a record under a server-chosen key.
func (c *Client) CreateRecord(ctx context.Context, s Session, collection string, record any) (RecordResult, Session, error) {
	var out RecordResult
	s, err := c.Do(ctx, s, Request{Method: http.MethodPost, NSID: "com.atproto.repo.createRecord", Body: map[string]any{
		"repo": s.Identity.DID, "collection": collection, "record": record,
	}}, &out)
	if err != nil {
		return RecordResult{}, s, err
	}
	if out.URI == "" {
		return RecordResult{}, s, &repo.Error{Code: repo.CodeNetwork, Err: errString("createRecord gave no URI")}
	}
	return out, s, nil
}

// GetRecord reads a record from any repo on the session's PDS.
func (c *Client) GetRecord(ctx context.Context, s Session, repoDID, collection, rkey string) (Record, Session, error) {
	var out Record
	s, err := c.Do(ctx, s, Request{Method: http.MethodGet, NSID: "com.atproto.repo.getRecord", Query: url.Values{
		"repo": {repoDID}, "collection": {collection}, "rkey": {rkey},
	}}, &out)
	var xe *XRPCError
	if errors.As(err, &xe) && (xe.Code == "RecordNotFound" || xe.Status == http.StatusNotFound) {
		return Record{}, s, ErrRecordNotFound
	}
	return out, s, err
}

// DeleteRecord removes a record from the session's repo. A missing record is not an error.
func (c *Client) DeleteRecord(ctx context.Context, s Session, collection, rkey string) (Session, error) {
	s, err := c.Do(ctx, s, Request{Method: http.MethodPost, NSID: "com.atproto.repo.deleteRecord", Body: map[string]any{
		"repo": s.Identity.DID, "collection": collection, "rkey": rkey,
	}}, nil)
	var xe *XRPCError
	if errors.As(err, &xe) && (xe.Code == "RecordNotFound" || xe.Status == http.StatusNotFound) {
		return s, nil
	}
	return s, err
}

// UploadBlob stores bytes on the session's PDS, for a record to reference.
func (c *Client) UploadBlob(ctx context.Context, s Session, data []byte, mime string) (Blob, Session, error) {
	var out struct {
		Blob Blob `json:"blob"`
	}
	s, err := c.Do(ctx, s, Request{Method: http.MethodPost, NSID: "com.atproto.repo.uploadBlob", Raw: data, RawType: mime}, &out)
	if err != nil {
		return Blob{}, s, err
	}
	if out.Blob.Ref["$link"] == "" {
		return Blob{}, s, &repo.Error{Code: repo.CodeNetwork, Err: errString("uploadBlob gave no reference")}
	}
	return out.Blob, s, nil
}

// RecordURI is at://<did>/<collection>/<rkey>.
func RecordURI(did, collection, rkey string) string {
	return "at://" + did + "/" + collection + "/" + rkey
}

// ParseRecordURI splits an at:// record URI into its repo DID, collection and key.
func ParseRecordURI(uri string) (did, collection, rkey string, err error) {
	rest, ok := strings.CutPrefix(uri, "at://")
	parts := strings.Split(rest, "/")
	if !ok || len(parts) != 3 || !isSupportedDID(parts[0]) || parts[1] == "" || !validRKey(parts[2]) {
		return "", "", "", invalid("not a record URI")
	}
	return parts[0], parts[1], parts[2], nil
}

func validRKey(k string) bool {
	if k == "" || len(k) > 512 || k == "." || k == ".." {
		return false
	}
	for _, r := range k {
		if !validRKeyRune(r) {
			return false
		}
	}
	return true
}

func validRKeyRune(r rune) bool {
	return r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune("._:~-", r)
}

const tidAlphabet = "234567abcdefghijklmnopqrstuvwxyz"

// TIDClock makes record keys (TIDs). The zero value is ready. Share one per process: its keys then
// never repeat.
type TIDClock struct {
	mu   sync.Mutex
	last uint64
}

// Next returns a 13-character TID: microseconds since the epoch and a random clock ID, base32-sortable,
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
	return encodeTID(micros, clock)
}

// StableTID is the TID that belongs to seed: the same seed always gives the same key, so that writing a record again
// replaces it (ADR 0277). The time in it means nothing. It is always within 2023, as a key from the future can be
// refused.
func StableTID(seed string) string {
	h := sha256.Sum256([]byte(seed))
	start := time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC)
	year := uint64((365 * 24 * time.Hour).Microseconds())
	micros := uint64(start.UnixMicro()) + binary.BigEndian.Uint64(h[:8])%year
	return encodeTID(micros, uint64(binary.BigEndian.Uint16(h[8:10]))&0x3ff)
}

func encodeTID(micros, clock uint64) string {
	v := (micros&(1<<53-1))<<10 | clock
	out := make([]byte, 13)
	for i := 12; i >= 0; i-- {
		out[i] = tidAlphabet[v&31]
		v >>= 5
	}
	return string(out)
}
