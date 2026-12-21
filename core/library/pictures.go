package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"sort"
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

// Picture is one picture in the Library with the notes that link to it (ADR 0167).
type Picture struct {
	// Link is what a note writes for it, relative to the note: "pictures/<name>".
	Link string `json:"link"`
	// Added is when it was committed.
	Added time.Time `json:"added"`
	// UsedBy are the notes that link to it, and the scratchpad, whose ID is "".
	UsedBy []PictureUse `json:"usedBy"`
}

// PictureUse is a note that links to a picture.
type PictureUse struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

// ErrPictureInUse is a delete of a picture that a note links to, without force.
var ErrPictureInUse = fmt.Errorf("library: a note links to the picture: %w", media.ErrInUse)

var pictureUse = regexp.MustCompile(`pictures/([0-9a-f]{32}\.(?:jpg|png|gif|webp|avif))`)

// ListPictures lists the pictures in the Library, newest first, each with the notes and the scratchpad that link to it.
func ListPictures(ctx context.Context, r *repo.Repo) ([]Picture, error) {
	root, err := r.FS(ref)
	if err != nil {
		return nil, err
	}
	entries, err := fs.ReadDir(root, picturesDir)
	if errors.Is(err, fs.ErrNotExist) {
		return []Picture{}, nil
	}
	if err != nil {
		return nil, err
	}
	uses, err := pictureUses(ctx, r)
	if err != nil {
		return nil, err
	}
	// When each was added, from one walk of the history rather than one per picture.
	added, err := r.FilesAdded(ref, picturesDir)
	if err != nil {
		return nil, err
	}
	out := []Picture{}
	for _, e := range entries {
		link := "pictures/" + e.Name()
		if e.IsDir() || !pictureLink.MatchString(link) {
			continue
		}
		p := Picture{Link: link, UsedBy: uses[e.Name()]}
		if p.UsedBy == nil {
			p.UsedBy = []PictureUse{}
		}
		p.Added = added[e.Name()].UTC()
		out = append(out, p)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Added.Equal(out[j].Added) {
			return out[i].Link < out[j].Link
		}
		return out[i].Added.After(out[j].Added)
	})
	return out, nil
}

// DeletePicture removes a picture from the Library. One that a note links to is ErrPictureInUse unless force is set; the
// notes then keep a link to nothing.
func DeletePicture(ctx context.Context, r *repo.Repo, link string, force bool, now time.Time) error {
	if !pictureLink.MatchString(link) {
		return ErrPictureNotFound
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	root, err := r.FS(ref)
	if err != nil {
		return err
	}
	p := path.Join("notes", link)
	if _, err := fs.Stat(root, p); err != nil {
		return ErrPictureNotFound
	}
	if !force {
		uses, err := pictureUses(ctx, r)
		if err != nil {
			return err
		}
		if len(uses[path.Base(link)]) > 0 {
			return ErrPictureInUse
		}
	}
	return commit(r, []repo.Change{{Path: p, Delete: true}}, "Delete picture", now)
}

// pictureUses maps each picture's name to the notes, and the scratchpad, that link to it. A note that cannot be read
// is an error, so a picture is never called unused when it may not be.
func pictureUses(ctx context.Context, r *repo.Repo) (map[string][]PictureUse, error) {
	out := map[string][]PictureUse{}
	add := func(body []byte, use PictureUse) {
		seen := map[string]bool{}
		for _, m := range pictureUse.FindAllSubmatch(body, -1) {
			name := string(m[1])
			if !seen[name] {
				seen[name] = true
				out[name] = append(out[name], use)
			}
		}
	}
	// Each note is read once, by the listing.
	list, err := scanNotes(ctx, r, func(n NoteSummary, data []byte) { add(data, PictureUse{ID: n.ID, Title: n.Title}) })
	if err != nil {
		return nil, err
	}
	if len(list.Diagnostics) > 0 {
		return nil, fmt.Errorf("library: %s cannot be read, so what links to a picture is not known", list.Diagnostics[0].Path)
	}
	pad, err := r.FetchFile(ctx, ref, scratchpadPath)
	switch {
	case err == nil:
		add(pad, PictureUse{Title: "Scratchpad"})
	case repo.CodeOf(err) != repo.CodeNotFound:
		return nil, err
	}
	return out, nil
}
