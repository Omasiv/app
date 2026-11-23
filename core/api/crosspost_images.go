package api

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/webxsid/pressroom/core/schema"
)

// The images in an entry's body go with its cross-posts as attachments (Bluesky and the
// fediverse take up to four), instead of as text.
const maxPostImages = 4

// maxBlueskyImage is Bluesky's limit for one image blob.
const maxBlueskyImage = 1_000_000

// maxFediverseImage is a safe limit for one upload on most Mastodon-API servers.
const maxFediverseImage = 8 << 20

var postImageRef = regexp.MustCompile(`!\[([^\]]*)\]\(\s*<?([^)\s>]+)>?(?:\s+"[^"]*")?\s*\)`)

// postImage is an image the body shows: where it is and its alt text.
type postImage struct {
	Src, Alt string
}

// postImages lists the body's Markdown images, first four, in order, each once.
func postImages(data []byte) []postImage {
	body := fmBody(data)
	var out []postImage
	seen := map[string]bool{}
	for _, m := range postImageRef.FindAllSubmatch(body, -1) {
		src := strings.TrimSpace(string(m[2]))
		if src == "" || seen[src] || strings.HasPrefix(src, "data:") {
			continue
		}
		seen[src] = true
		out = append(out, postImage{Src: src, Alt: altText(string(m[1]), src)})
		if len(out) == maxPostImages {
			break
		}
	}
	return out
}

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
	if strings.EqualFold(alt, base) ||
		(!strings.Contains(alt, " ") && strings.ContainsAny(alt, "_-") && len(alt) > 16) {
		return ""
	}
	return alt
}

// fetchedImage is an image's bytes, ready to upload.
type fetchedImage struct {
	Data []byte
	MIME string
	Alt  string
}

func (s *Service) readImage(
	ctx context.Context,
	site fs.FS,
	entryPath, src string,
	max int,
) ([]byte, error) {
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, src, nil)
		if err != nil {
			return nil, err
		}
		resp, err := s.httpc.Do(req)
		if err != nil {
			return nil, fmt.Errorf("could not download it")
		}
		defer resp.Body.Close()
		if resp.StatusCode/100 != 2 {
			return nil, fmt.Errorf("the server answered %s", resp.Status)
		}
		b, err := io.ReadAll(io.LimitReader(resp.Body, int64(max)+1))
		if err != nil {
			return nil, err
		}
		if len(b) > max {
			return nil, fmt.Errorf("over %s", sizeLimit(max))
		}
		return b, nil
	}
	if strings.Contains(src, "://") {
		return nil, fmt.Errorf("unsupported address")
	}
	clean := strings.TrimPrefix(path.Clean("/"+src), "/")
	rel := path.Clean(path.Join(path.Dir(entryPath), src))
	for _, p := range []string{clean, "static/" + clean, "public/" + clean, rel} {
		st, err := fs.Stat(site, p)
		if err != nil || st.IsDir() {
			continue
		}
		if st.Size() > int64(max) {
			return nil, fmt.Errorf("over %s", sizeLimit(max))
		}
		return fs.ReadFile(site, p)
	}
	return nil, fmt.Errorf("not found in the site")
}

// postBodyText is the body as a post's plain text: images are left out, since they go with the
// post as attachments (and a file name standing in for alt text is noise).
func postBodyText(body []byte) string {
	return markdownText(mdImage.ReplaceAll(body, nil))
}

// imageWarnings names the images in the repo that a post would leave out (missing or over
// max). Images at a URL are only known once fetched, at post time.
func imageWarnings(site fs.FS, entryPath string, imgs []postImage, max int) []string {
	var out []string
	for _, im := range imgs {
		if strings.Contains(im.Src, "://") {
			continue
		}
		clean := strings.TrimPrefix(path.Clean("/"+im.Src), "/")
		rel := path.Clean(path.Join(path.Dir(entryPath), im.Src))
		found := false
		for _, p := range []string{clean, "static/" + clean, "public/" + clean, rel} {
			st, err := fs.Stat(site, p)
			if err != nil || st.IsDir() {
				continue
			}
			found = true
			if st.Size() > int64(max) {
				out = append(out, fmt.Sprintf(
					"%s is over %s and will be left out", path.Base(im.Src), sizeLimit(max)))
			}
			break
		}
		if !found {
			out = append(out, path.Base(im.Src)+" isn't in the site and will be left out")
		}
	}
	return out
}

func sizeLimit(max int) string {
	if max >= 1<<20 && max%(1<<20) == 0 {
		return fmt.Sprintf("%d MB", max>>20)
	}
	return fmt.Sprintf("%d MB", max/1_000_000)
}

// leftOut is the note on a post that went without some of its images.
func leftOut(skipped []string) string {
	if len(skipped) == 0 {
		return ""
	}
	n := "1 image was"
	if len(skipped) > 1 {
		n = fmt.Sprintf("%d images were", len(skipped))
	}
	return n + " left out: " + strings.Join(skipped, ", ") + "."
}

// PostImage is one image a post will carry, for the post dialogs.
type PostImage struct {
	// Src is as the body has it: a URL, or a path in the site.
	Src string `json:"src"`
	Alt string `json:"alt,omitempty"`
	// Problem says why it will be left out ("" = it goes). Only known for images in the site.
	Problem string `json:"problem,omitempty"`
}

func imagePreviews(site fs.FS, entryPath string, data []byte, max int) []PostImage {
	var out []PostImage
	for _, im := range postImages(data) {
		p := PostImage{Src: im.Src, Alt: im.Alt}
		if w := imageWarnings(site, entryPath, []postImage{im}, max); len(w) > 0 {
			p.Problem = w[0]
		}
		out = append(out, p)
	}
	return out
}

// photoURL is an image's public address, for a service that fetches images itself (Micropub):
// a URL as it is; a site path under the site's address (a static/ or public/ folder is the
// site's root); a relative one against the entry's page. "" when there is none.
func photoURL(siteURL, entryURL, src string) string {
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		return src
	}
	if strings.Contains(src, "://") || siteURL == "" {
		return ""
	}
	if strings.HasPrefix(src, "/") {
		p := strings.TrimPrefix(path.Clean(src), "/")
		for _, pre := range []string{"static/", "public/"} {
			p = strings.TrimPrefix(p, pre)
		}
		return strings.TrimRight(siteURL, "/") + "/" + p
	}
	base, err := url.Parse(entryURL)
	if err != nil || !base.IsAbs() {
		return ""
	}
	ref, err := url.Parse(src)
	if err != nil {
		return ""
	}
	return base.ResolveReference(ref).String()
}

// entryPostImages gets an entry's images ready for a post without holding the site's lock
// over the network: the entry and any files in the repo are read under it, downloads happen
// after. sc is the site's schema, for the caller to find its account.
func (s *Service) entryPostImages(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	max int,
) (out []fetchedImage, skipped []string, sc schema.Schema, err error) {
	var imgs []postImage
	local := map[string][]byte{}
	missing := map[string]error{}
	err = s.withSiteFS(siteID, "read the entry's images", func(site fs.FS) error {
		var p string
		var e error
		sc, _, p, e = entryContext(site, ref)
		if e != nil {
			return e
		}
		data, e := fs.ReadFile(site, p)
		if e != nil {
			return fmt.Errorf("entry %s: %w", p, ErrNotFound)
		}
		imgs = postImages(data)
		for _, im := range imgs {
			if strings.Contains(im.Src, "://") {
				continue
			}
			if b, e := s.readImage(ctx, site, p, im.Src, max); e == nil {
				local[im.Src] = b
			} else {
				missing[im.Src] = e
			}
		}
		return nil
	})
	if err != nil {
		return nil, nil, sc, err
	}
	for _, im := range imgs {
		b, ok := local[im.Src]
		if !ok {
			if e := missing[im.Src]; e != nil {
				skipped = append(skipped, fmt.Sprintf("%s (%v)", path.Base(im.Src), e))
				continue
			}
			var e error
			if b, e = s.readImage(ctx, nil, "", im.Src, max); e != nil {
				skipped = append(skipped, fmt.Sprintf("%s (%v)", path.Base(im.Src), e))
				continue
			}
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
		out = append(out, fetchedImage{Data: b, MIME: mime, Alt: im.Alt})
	}
	return out, skipped, sc, nil
}
