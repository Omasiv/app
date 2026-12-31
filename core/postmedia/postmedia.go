// Package postmedia finds the images an entry's body shows and the card thumbnail of an entry, and reads them
// for a post (ADR 0030). Posts carry images as attachments and the link as text, and Bluesky and the fediverse
// both take a small number of them. Every service posts these same bytes, so the package is shared.
package postmedia

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"
	"time"
)

const (
	// MaxImages is how many images a post carries.
	MaxImages = 4
	// MaxBlueskyImage is Bluesky's limit for one image.
	MaxBlueskyImage = 1_000_000
	// MaxFediverseImage is a safe limit for one upload on most Mastodon-API servers.
	MaxFediverseImage = 8 << 20
)

// Ensure makes the named files of the site readable before they are read: a blob-free clone holds a file's bytes
// only once fetched (content.Snapshot.Ensure). nil means the files are already readable.
type Ensure func(paths ...string) error

// Image is an image the body shows: where it is and its alt text.
type Image struct {
	Src string `json:"src"`
	Alt string `json:"alt,omitempty"`
}

// imageRef is an image: its alt text, then its destination in angle brackets, where it may hold spaces, or bare.
var imageRef = regexp.MustCompile(`!\[([^\]]*)\]\(\s*(?:<([^<>\n]+)>|([^)\s<>][^)\s>]*))(?:\s+"[^"]*")?\s*\)`)

// Images lists the body's Markdown images, first MaxImages, in order, each once. body is the entry's text
// without its frontmatter.
func Images(body []byte) []Image {
	var out []Image
	seen := map[string]bool{}
	for _, m := range imageRef.FindAllSubmatch(body, -1) {
		src := strings.TrimSpace(string(m[2]) + string(m[3])) // only one of the two matches
		if src == "" || seen[src] || strings.HasPrefix(src, "data:") {
			continue
		}
		seen[src] = true
		out = append(out, Image{Src: src, Alt: altText(string(m[1]), src)})
		if len(out) == MaxImages {
			break
		}
	}
	return out
}

// asWords writes a file name as words, as the app does when it suggests an alt text.
var asWords = strings.NewReplacer("-", " ", "_", " ")

// altText keeps written alt text and drops a file name standing in for it.
func altText(alt, src string) string {
	alt = strings.TrimSpace(alt)
	if alt == "" {
		return ""
	}
	base := path.Base(src)
	if i := strings.LastIndex(base, "."); i > 0 {
		base = base[:i]
	}
	if strings.EqualFold(asWords.Replace(alt), asWords.Replace(base)) || (!strings.Contains(alt, " ") && strings.ContainsAny(alt, "_-") && len(alt) > 16) {
		return ""
	}
	return alt
}

// Remote says whether an image is at a web address rather than in the site.
func Remote(src string) bool { return strings.Contains(src, "://") }

// candidates are the repo paths an image in the site can be at: the path as written, under static/ or public/
// (a site's root folders), and relative to the entry.
func candidates(entryPath, src string) []string {
	clean := strings.TrimPrefix(path.Clean("/"+src), "/")
	rel := path.Clean(path.Join(path.Dir(entryPath), src))
	return []string{clean, "static/" + clean, "public/" + clean, rel}
}

// locate finds an image in the site: its path, and its size. ok is false when the site has no such file.
func locate(site fs.FS, ensure Ensure, entryPath, src string) (p string, size int64, ok bool, err error) {
	c := candidates(entryPath, src)
	if ensure != nil {
		if err := ensure(c...); err != nil {
			return "", 0, false, err
		}
	}
	for _, p := range c {
		st, err := fs.Stat(site, p)
		if err != nil || st.IsDir() {
			continue
		}
		return p, st.Size(), true, nil
	}
	return "", 0, false, nil
}

// Problems says, for each image in order, why a post would leave it out: missing from the site, or over max. ""
// means it goes. A web address is only known once fetched, at post time, so it is not checked here.
func Problems(site fs.FS, ensure Ensure, entryPath string, imgs []Image, max int) ([]string, error) {
	out := make([]string, len(imgs))
	for i, im := range imgs {
		if Remote(im.Src) {
			continue
		}
		_, size, ok, err := locate(site, ensure, entryPath, im.Src)
		if err != nil {
			return nil, err
		}
		switch {
		case !ok:
			out[i] = path.Base(im.Src) + " isn't in the site and will be left out"
		case size > int64(max):
			out[i] = fmt.Sprintf("%s is over %s and will be left out", path.Base(im.Src), sizeLimit(max))
		}
	}
	return out, nil
}

// Thumb finds an entry's card thumbnail in the site: the first image field that names a file in the site, directly
// or under static/ or public/, that is no larger than max. "" when there is none.
func Thumb(site fs.FS, ensure Ensure, fields map[string]any, max int) (string, error) {
	for _, k := range []string{"image", "cover", "thumbnail", "heroImage", "featured_image", "og_image"} {
		v, _ := fields[k].(string)
		v = strings.TrimSpace(v)
		if v == "" || Remote(v) {
			continue
		}
		v = strings.TrimPrefix(path.Clean("/"+v), "/")
		for _, p := range []string{v, "static/" + v, "public/" + v} {
			if ensure != nil {
				if err := ensure(p); err != nil {
					return "", err
				}
			}
			if st, err := fs.Stat(site, p); err == nil && !st.IsDir() && st.Size() <= int64(max) {
				return p, nil
			}
		}
	}
	return "", nil
}

// Fetched is an image's bytes, ready to upload.
type Fetched struct {
	Data []byte
	MIME string
	Alt  string
}

// Fetch reads the images for a post, in order. An image that cannot be read, is too large or is not an image is
// left out, and skipped says which and why. ensure makes the site's files readable first.
func Fetch(ctx context.Context, httpc *http.Client, site fs.FS, ensure Ensure, entryPath string, imgs []Image, max int) (out []Fetched, skipped []string, err error) {
	for _, im := range imgs {
		b, rerr := read(ctx, httpc, site, ensure, entryPath, im.Src, max)
		if rerr != nil {
			if errors.Is(rerr, errStore) {
				return nil, nil, rerr
			}
			skipped = append(skipped, fmt.Sprintf("%s (%v)", path.Base(im.Src), rerr))
			continue
		}
		mime := http.DetectContentType(b)
		if !strings.HasPrefix(mime, "image/") {
			if strings.HasSuffix(strings.ToLower(im.Src), ".avif") {
				mime = "image/avif"
			} else {
				skipped = append(skipped, path.Base(im.Src)+" (not an image)")
				continue
			}
		}
		out = append(out, Fetched{Data: b, MIME: mime, Alt: im.Alt})
	}
	return out, skipped, nil
}

// errStore is a failure of the site's own storage, which stops the post rather than leaving an image out.
var errStore = errors.New("store")

func read(ctx context.Context, httpc *http.Client, site fs.FS, ensure Ensure, entryPath, src string, max int) ([]byte, error) {
	if Remote(src) {
		return fetchURL(ctx, httpc, src, max)
	}
	p, size, ok, err := locate(site, ensure, entryPath, src)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errStore, err)
	}
	if !ok {
		return nil, errors.New("not found in the site")
	}
	if size > int64(max) {
		return nil, fmt.Errorf("over %s", sizeLimit(max))
	}
	b, err := fs.ReadFile(site, p)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", errStore, err)
	}
	return b, nil
}

// fetchURL downloads an image at a web address. Only http and https are read, and no more than max bytes.
func fetchURL(ctx context.Context, httpc *http.Client, src string, max int) ([]byte, error) {
	u, err := url.Parse(src)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("unsupported address")
	}
	if httpc == nil {
		httpc = &http.Client{Timeout: 30 * time.Second}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpc.Do(req)
	if err != nil {
		return nil, errors.New("could not download it")
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		return nil, fmt.Errorf("the server answered %s", resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, int64(max)+1))
	if err != nil {
		return nil, errors.New("could not download it")
	}
	if len(b) > max {
		return nil, fmt.Errorf("over %s", sizeLimit(max))
	}
	return b, nil
}

// LeftOut is the note on a post that went without some of its images, or "" when none did.
func LeftOut(skipped []string) string {
	if len(skipped) == 0 {
		return ""
	}
	n := "1 image was"
	if len(skipped) > 1 {
		n = fmt.Sprintf("%d images were", len(skipped))
	}
	return n + " left out: " + strings.Join(skipped, ", ") + "."
}

func sizeLimit(max int) string {
	if max >= 1<<20 && max%(1<<20) == 0 {
		return fmt.Sprintf("%d MB", max>>20)
	}
	return fmt.Sprintf("%d MB", max/1_000_000)
}
