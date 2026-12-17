package storage

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

// TestSigV4AWSExample checks the signer against AWS's published SigV4 example for S3 (GET Object with
// a Range header, us-east-1, 2013-05-24). A fake server cannot prove a signature is right; this does.
func TestSigV4AWSExample(t *testing.T) {
	u, _ := url.Parse("https://examplebucket.s3.amazonaws.com/test.txt")
	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("Range", "bytes=0-9")
	const emptyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
	req.Header.Set("X-Amz-Content-Sha256", emptyHash)
	req.Header.Set("X-Amz-Date", "20130524T000000Z")
	when := time.Date(2013, 5, 24, 0, 0, 0, 0, time.UTC)
	auth := authorization(req, "AKIAIOSFODNN7EXAMPLE", "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY", "us-east-1", emptyHash, when)
	const want = "f0e8bdb87c964420e857bd35b5d6ed310bd44f0170aba48dd91039c6036bdb41"
	if !strings.HasSuffix(auth, "Signature="+want) {
		t.Fatalf("signature mismatch:\n got %s\nwant signature %s", auth, want)
	}
	if !strings.Contains(auth, "SignedHeaders=host;range;x-amz-content-sha256;x-amz-date") {
		t.Fatalf("signed headers = %s", auth)
	}
}

func TestUriEncodeKeepsUnreservedOnly(t *testing.T) {
	if got := uriEncode("a b/~_-.é"); got != "a%20b%2F~_-.%C3%A9" {
		t.Fatalf("uriEncode = %q", got)
	}
}

func TestCanonicalQuerySortsKeysAndValues(t *testing.T) {
	q := url.Values{"b": {"2", "1"}, "a": {"x y"}}
	if got := canonicalQuery(q); got != "a=x%20y&b=1&b=2" {
		t.Fatalf("canonicalQuery = %q", got)
	}
}
