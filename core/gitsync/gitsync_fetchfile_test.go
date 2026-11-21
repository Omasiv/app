package gitsync_test

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/webxsid/pressroom/core/gitsync"
)

func TestFetchFileDownloadsMissingBlob(t *testing.T) {
	_, url := seed(t)
	r := device(t, url)
	main := mustRev(t)(r.MainRev())

	got, err := r.FetchFile(context.Background(), main, "static/images/big.jpg")
	if err != nil {
		t.Fatalf("FetchFile big image: %v", err)
	}
	if string(got) != bigImage {
		t.Fatalf("FetchFile big image: got %d bytes, want %d", len(got), len(bigImage))
	}
	// Now cached: the offline ReadFile must find it.
	if got, err := r.ReadFile(main, "static/images/big.jpg"); err != nil ||
		string(got) != bigImage {
		t.Fatalf("ReadFile after FetchFile: %d bytes, %v", len(got), err)
	}
}

func TestFetchFileLocalBlobNeedsNoNetwork(t *testing.T) {
	s, url := seed(t)
	r := device(t, url)
	main := mustRev(t)(r.MainRev())
	// Take the remote away: local reads must still work.
	if err := os.RemoveAll(s.Dir("site")); err != nil {
		t.Fatal(err)
	}

	got, err := r.FetchFile(context.Background(), main, "content/posts/post-2.md")
	if err != nil || string(got) != "---\ntitle: Post 2\n---\n\nBody 2\n" {
		t.Fatalf("FetchFile local post offline = %q, %v", got, err)
	}
	if _, err := r.FetchFile(context.Background(), main, "static/images/big.jpg"); err == nil {
		t.Fatal("FetchFile missing blob with remote gone: want error, got nil")
	}
}

func TestFetchFileMissingPath(t *testing.T) {
	_, url := seed(t)
	r := device(t, url)
	main := mustRev(t)(r.MainRev())

	if _, err := r.FetchFile(context.Background(), main, "content/posts/nope.md"); !errors.Is(
		err,
		gitsync.ErrNotFound,
	) {
		t.Fatalf("FetchFile missing path err = %v, want ErrNotFound", err)
	}
}

func TestFetchFileHonoursContext(t *testing.T) {
	_, url := seed(t)
	r := device(t, url)
	main := mustRev(t)(r.MainRev())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	if _, err := r.FetchFile(ctx, main, "static/images/big.jpg"); !errors.Is(
		err,
		context.Canceled,
	) {
		t.Fatalf("FetchFile with cancelled ctx err = %v, want context.Canceled", err)
	}
}
