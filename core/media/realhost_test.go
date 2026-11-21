package media

import (
	"context"
	"os"
	"testing"
	"time"
)

// TestRealS3 uploads one tiny object to a real S3-compatible bucket. Opt-in
// (hard rule 7); keys come from the environment and are never printed:
//
//	PRESSROOM_REAL_S3=1 PRESSROOM_S3_ENDPOINT=https://<account>.r2.cloudflarestorage.com \
//	PRESSROOM_S3_BUCKET=<bucket> PRESSROOM_S3_REGION=auto PRESSROOM_S3_PUBLIC_URL=https://<public base> \
//	PRESSROOM_S3_ACCESS_KEY=... PRESSROOM_S3_SECRET=... \
//	go test ./core/media/ -run RealS3 -v
//
// It leaves pressroom-check/<time>.svg in the bucket.
func TestRealS3(t *testing.T) {
	if os.Getenv("PRESSROOM_REAL_S3") != "1" {
		t.Skip("set PRESSROOM_REAL_S3=1 to upload to a real bucket")
	}
	s := S3{
		Endpoint: os.Getenv("PRESSROOM_S3_ENDPOINT"), Bucket: os.Getenv("PRESSROOM_S3_BUCKET"),
		Region: os.Getenv("PRESSROOM_S3_REGION"), PublicURL: os.Getenv("PRESSROOM_S3_PUBLIC_URL"),
		AccessKey: os.Getenv("PRESSROOM_S3_ACCESS_KEY"), Secret: os.Getenv("PRESSROOM_S3_SECRET"),
	}
	key := Key("pressroom-check", time.Now().UTC().Format("20060102-150405")+".svg", time.Now())
	u, err := s.Put(
		context.Background(),
		key,
		[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1"/>`),
		"image/svg+xml",
	)
	if err != nil {
		t.Fatalf("Put: %v", err)
	}
	t.Logf("uploaded; public URL %s", u)
}
