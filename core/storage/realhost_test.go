package storage

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestRealS3 writes, lists and removes one object in a real S3-compatible bucket. It is opt-in
// (ADR 0012); the keys come from the environment and are never printed:
//
//	OMASIV_REAL_S3=1 OMASIV_S3_ENDPOINT=https://<account>.r2.cloudflarestorage.com \
//	OMASIV_S3_BUCKET=<bucket> OMASIV_S3_REGION=auto OMASIV_S3_PUBLIC_URL=https://<public base> \
//	OMASIV_S3_ACCESS_KEY=... OMASIV_S3_SECRET=... \
//	go test ./storage/ -run RealS3 -v
func TestRealS3(t *testing.T) {
	if os.Getenv("OMASIV_REAL_S3") != "1" {
		t.Skip("set OMASIV_REAL_S3=1 to write to a real bucket")
	}
	s := S3{
		Endpoint: os.Getenv("OMASIV_S3_ENDPOINT"), Bucket: os.Getenv("OMASIV_S3_BUCKET"),
		Region: os.Getenv("OMASIV_S3_REGION"), PublicURL: os.Getenv("OMASIV_S3_PUBLIC_URL"),
		AccessKey: os.Getenv("OMASIV_S3_ACCESS_KEY"), Secret: os.Getenv("OMASIV_S3_SECRET"),
	}
	ctx := context.Background()
	key := Key("omasiv-check", time.Now().UTC().Format("20060102-150405")+".txt", time.Now())
	url, err := s.PutIfAbsent(ctx, key, []byte("omasiv connection check\n"), "text/plain")
	if err != nil {
		t.Fatalf("PutIfAbsent: %v", err)
	}
	t.Logf("wrote; public URL %s", url)
	if _, err := s.List(ctx, "omasiv-check/", ""); err != nil {
		t.Fatalf("List: %v", err)
	}
	if err := s.Delete(ctx, key); err != nil {
		t.Fatalf("Delete: %v", err)
	}
}
