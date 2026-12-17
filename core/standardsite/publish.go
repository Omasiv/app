package standardsite

import (
	"context"

	"github.com/Omasiv/app/core/atproto"
)

// The calls below make the writes, each for one session. They return the session (updated when a
// token was refreshed). The record key is the caller's: a TID from atproto.TIDClock, kept with the
// entry so a retry writes the same record again (pressroom ADR 0016).

// PutPublication writes the publication record at rkey.
func PutPublication(ctx context.Context, c *atproto.Client, s atproto.Session, rkey string, record map[string]any) (atproto.RecordResult, atproto.Session, error) {
	return c.PutRecord(ctx, s, CollectionPublication, rkey, record)
}

// DeletePublication removes the publication record at rkey. Document records stay.
func DeletePublication(ctx context.Context, c *atproto.Client, s atproto.Session, rkey string) (atproto.Session, error) {
	return c.DeleteRecord(ctx, s, CollectionPublication, rkey)
}

// PutDocument writes an entry's document record at rkey. Writing the same key again replaces the record.
func PutDocument(ctx context.Context, c *atproto.Client, s atproto.Session, rkey string, record map[string]any) (atproto.RecordResult, atproto.Session, error) {
	return c.PutRecord(ctx, s, CollectionDocument, rkey, record)
}

// DeleteDocument removes an entry's document record. A missing record is not an error.
func DeleteDocument(ctx context.Context, c *atproto.Client, s atproto.Session, rkey string) (atproto.Session, error) {
	return c.DeleteRecord(ctx, s, CollectionDocument, rkey)
}

// PutPost writes an entry's Bluesky post at rkey. The post's key is the document's, so a retry after a
// failed save replaces the post rather than posting twice.
func PutPost(ctx context.Context, c *atproto.Client, s atproto.Session, rkey string, record map[string]any) (atproto.RecordResult, atproto.Session, error) {
	return c.PutRecord(ctx, s, PostCollection, rkey, record)
}

// UploadThumb uploads a link card's thumbnail after checking it is a small image. The blob is what the
// card and the record refer to.
func UploadThumb(ctx context.Context, c *atproto.Client, s atproto.Session, data []byte) (*atproto.Blob, atproto.Session, error) {
	mime, err := ThumbMIME(data)
	if err != nil {
		return nil, s, invalid(err.Error())
	}
	b, s, err := c.UploadBlob(ctx, s, data, mime)
	if err != nil {
		return nil, s, err
	}
	return &b, s, nil
}
