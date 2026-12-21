package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"path"
	"regexp"
	"time"

	"github.com/Omasiv/app/core/media"
	"github.com/Omasiv/app/core/repo"
)

// Pictures in notes (ADR 0166). A picture is a file in notes/pictures, named by the hash of its bytes, and a note links to
// it relatively, as pictures/<name>, so any Markdown editor shows it. The same picture added twice is one file, and a file
// never changes, so two devices cannot clash over one.

// picturesDir is where the pictures are, beside the notes that link to them.
const picturesDir = "notes/pictures"

var (
	// ErrPictureNotFound is a link to a picture that is not in the library.
	ErrPictureNotFound = &repo.Error{Code: repo.CodeNotFound, Err: errors.New("library: the picture is not in the library")}
	// ErrPictureFormat is a file that is not a JPEG, PNG, GIF, WebP or AVIF picture, or is too large.
	ErrPictureFormat = &repo.Error{
		Code: repo.CodeInvalid, Err: errors.New("library: a picture must be a JPEG, PNG, GIF, WebP or AVIF of at most 20 MB"),
	}

	pictureLink = regexp.MustCompile(`^pictures/[0-9a-f]{32}\.(?:jpg|png|gif|webp|avif)$`)
	// SVG is left out: it can carry script.
	pictureExt = map[string]string{"jpeg": ".jpg", "png": ".png", "gif": ".gif", "webp": ".webp", "avif": ".avif"}
)

// AddPicture keeps a picture in the library and returns the link a note gives it, relative to the note: "pictures/<name>".
// A picture that is there already is not committed again.
func AddPicture(r *repo.Repo, data []byte, now time.Time) (string, error) {
	ext, ok := pictureExt[media.Sniff(data)]
	if !ok || len(data) > media.MaxInput {
		return "", ErrPictureFormat
	}
	sum := sha256.Sum256(data)
	name := hex.EncodeToString(sum[:16]) + ext
	link := "pictures/" + name
	writeMu.Lock()
	defer writeMu.Unlock()
	root, err := r.FS(ref)
	if err != nil {
		return "", err
	}
	p := path.Join(picturesDir, name)
	if _, err := fs.Stat(root, p); err == nil {
		return link, nil
	}
	if err := commit(r, []repo.Change{{Path: p, Content: data}}, "Add picture", now); err != nil {
		return "", err
	}
	return link, nil
}

// ReadPicture returns the bytes of the picture a note links to, as AddPicture gave the link, fetching them if the clone left
// them out. Any other link is ErrPictureNotFound.
func ReadPicture(ctx context.Context, r *repo.Repo, link string) ([]byte, error) {
	if !pictureLink.MatchString(link) {
		return nil, ErrPictureNotFound
	}
	data, err := r.FetchFile(ctx, ref, path.Join("notes", link))
	if repo.CodeOf(err) == repo.CodeNotFound {
		return nil, ErrPictureNotFound
	}
	return data, err
}
