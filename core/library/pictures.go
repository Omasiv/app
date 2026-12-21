package library

import (
	"bytes"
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

// DeletePictures removes pictures from the Library in one commit (ADR 0171). Without unlink, a picture that a note links
// to is ErrPictureInUse and nothing is deleted. With unlink, the notes' picture lines for them are taken out in the same
// commit, and every other byte of those notes stays as it was.
func DeletePictures(ctx context.Context, r *repo.Repo, links []string, unlink bool, now time.Time) error {
	if len(links) == 0 {
		return ErrPictureNotFound
	}
	names := map[string]bool{}
	for _, link := range links {
		if !pictureLink.MatchString(link) {
			return ErrPictureNotFound
		}
		names[path.Base(link)] = true
	}
	writeMu.Lock()
	defer writeMu.Unlock()
	root, err := r.FS(ref)
	if err != nil {
		return err
	}
	changes := []repo.Change{}
	for name := range names {
		p := path.Join(picturesDir, name)
		if _, err := fs.Stat(root, p); err != nil {
			return ErrPictureNotFound
		}
		changes = append(changes, repo.Change{Path: p, Delete: true})
	}
	files, err := pictureFiles(ctx, r)
	if err != nil {
		return err
	}
	for _, f := range files {
		used := false
		for _, m := range pictureUse.FindAllSubmatch(f.data, -1) {
			used = used || names[string(m[1])]
		}
		if !used {
			continue
		}
		if !unlink {
			return ErrPictureInUse
		}
		if edited, ok := unlinkPictures(f.data, names); ok {
			changes = append(changes, repo.Change{Path: f.path, Content: edited})
		}
	}
	sort.Slice(changes, func(i, j int) bool { return changes[i].Path < changes[j].Path })
	message := "Delete picture"
	if len(names) > 1 {
		message = fmt.Sprintf("Delete %d pictures", len(names))
	}
	return commit(r, changes, message, now)
}

// pictureLine is a picture written as Markdown, as a note or the scratchpad links to one: ![alt](pictures/<name>), with
// notes/ before it in the scratchpad, and an optional title.
var pictureLine = regexp.MustCompile(
	`!\[[^\]\n]*\]\(<?(?:notes/)?pictures/([0-9a-f]{32}\.(?:jpg|png|gif|webp|avif))>?(?:[ \t]+"[^"\n]*")?\)`)

// pictureTextLink is a plain link to a picture, [words](pictures/<name>), which keeps its words when the picture goes
// (ADR 0173). Pictures are taken out first, so a "!" before it is not left.
var pictureTextLink = regexp.MustCompile(
	`\[([^\]\n]*)\]\(<?(?:notes/)?pictures/([0-9a-f]{32}\.(?:jpg|png|gif|webp|avif))>?(?:[ \t]+"[^"\n]*")?\)`)

// pictureTag is an HTML picture, <img ... src="pictures/<name>" ...>, taken out whole (ADR 0173).
var pictureTag = regexp.MustCompile(
	`<img\b[^>\n]*\bsrc=["'](?:notes/)?pictures/([0-9a-f]{32}\.(?:jpg|png|gif|webp|avif))["'][^>\n]*>`)

// unlinkPictures takes the named pictures out of a note's text: Markdown and HTML pictures go, and a plain link keeps
// its words. A line left with nothing but spaces goes, and so does one
// of the blank lines around it when both sides are blank, or the blank line before it at the end of the text, so that a
// paragraph of its own leaves no gap. Every other line is kept byte for byte.
func unlinkPictures(data []byte, names map[string]bool) ([]byte, bool) {
	lines := bytes.SplitAfter(data, []byte("\n"))
	blank := func(line []byte) bool { return len(bytes.TrimSpace(line)) == 0 }
	out := make([]byte, 0, len(data))
	lastBlank, lastBlankAt := true, -1
	changed, skipBlank := false, false
	isLast := func(i int) bool {
		for _, rest := range lines[i+1:] {
			if len(rest) > 0 {
				return false
			}
		}
		return true
	}
	for i, line := range lines {
		if len(line) == 0 {
			continue
		}
		if skipBlank && blank(line) {
			skipBlank = false
			continue
		}
		skipBlank = false
		text := bytes.TrimRight(line, "\r\n")
		ending := line[len(text):]
		edited := pictureLine.ReplaceAllFunc(text, func(m []byte) []byte {
			if names[string(pictureLine.FindSubmatch(m)[1])] {
				return nil
			}
			return m
		})
		edited = pictureTextLink.ReplaceAllFunc(edited, func(m []byte) []byte {
			if sub := pictureTextLink.FindSubmatch(m); names[string(sub[2])] {
				return sub[1]
			}
			return m
		})
		edited = pictureTag.ReplaceAllFunc(edited, func(m []byte) []byte {
			if names[string(pictureTag.FindSubmatch(m)[1])] {
				return nil
			}
			return m
		})
		if bytes.Equal(edited, text) {
			if blank(line) {
				lastBlankAt = len(out)
			}
			out = append(out, line...)
			lastBlank = blank(line)
			continue
		}
		changed = true
		if blank(edited) {
			if lastBlank && lastBlankAt >= 0 && isLast(i) {
				out = out[:lastBlankAt]
			}
			skipBlank = lastBlank
			continue
		}
		out = append(append(out, edited...), ending...)
		lastBlank = false
	}
	return out, changed
}

// noteFile is a note, or the scratchpad, as it is in the Library, with how a picture's list names it.
type noteFile struct {
	path string
	data []byte
	use  PictureUse
}

// pictureFiles reads every note and the scratchpad. A note that cannot be read is an error, so a picture is never called
// unused when it may not be.
func pictureFiles(ctx context.Context, r *repo.Repo) ([]noteFile, error) {
	out := []noteFile{}
	// Each note is read once, by the listing.
	list, err := scanNotes(ctx, r, func(n NoteSummary, data []byte) {
		out = append(out, noteFile{path: path.Join("notes", n.ID+".md"), data: data, use: PictureUse{ID: n.ID, Title: n.Title}})
	})
	if err != nil {
		return nil, err
	}
	if len(list.Diagnostics) > 0 {
		return nil, fmt.Errorf("library: %s cannot be read, so what links to a picture is not known", list.Diagnostics[0].Path)
	}
	pad, err := r.FetchFile(ctx, ref, scratchpadPath)
	switch {
	case err == nil:
		out = append(out, noteFile{path: scratchpadPath, data: pad, use: PictureUse{Title: "Scratchpad"}})
	case repo.CodeOf(err) != repo.CodeNotFound:
		return nil, err
	}
	return out, nil
}

// pictureUses maps each picture's name to the notes, and the scratchpad, that link to it.
func pictureUses(ctx context.Context, r *repo.Repo) (map[string][]PictureUse, error) {
	files, err := pictureFiles(ctx, r)
	if err != nil {
		return nil, err
	}
	out := map[string][]PictureUse{}
	for _, f := range files {
		seen := map[string]bool{}
		for _, m := range pictureUse.FindAllSubmatch(f.data, -1) {
			name := string(m[1])
			if !seen[name] {
				seen[name] = true
				out[name] = append(out[name], f.use)
			}
		}
	}
	return out, nil
}
