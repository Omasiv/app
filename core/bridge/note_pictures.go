package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/Omasiv/app/core/library"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// Pictures in notes (ADR 0166). As with media, bytes do not cross the bridge: the shell names a file in its upload folder
// to add, and gets a picture back as a file in its cache folder.

// NotePictureAdd keeps the picture at filePath, inside uploadRoot, in the library. Value is the link a note gives it,
// relative to the note: "pictures/<name>". A file that is not a picture is "invalid".
func NotePictureAdd(dataDir, uploadRoot, filePath string) *Reply {
	data, _, err := readUploadFile(uploadRoot, filePath)
	if err != nil {
		return failureReply(err)
	}
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	link, err := library.AddPicture(r, data, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: link}
}

// NotePictureFile writes the picture a note links to into cacheDir and gives its path in Path. A picture's name is the
// hash of its bytes, so a file already there is the same picture and is not written again. A link that is not to a picture
// in the library is "notFound".
func NotePictureFile(dataDir, link, cacheDir string) *Reply {
	if cacheDir == "" {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: errors.New("no cache folder")})
	}
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	data, err := library.ReadPicture(context.Background(), r, link)
	if err != nil {
		return failureReply(err)
	}
	// ReadPicture accepted only "pictures/<hex>.<ext>", so the name has no folder in it.
	out := filepath.Join(cacheDir, path.Base(link))
	if _, err := os.Stat(out); err == nil {
		return &Reply{Path: out}
	}
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		return failureReply(err)
	}
	tmp, err := os.CreateTemp(cacheDir, ".picture-*")
	if err != nil {
		return failureReply(err)
	}
	_, werr := tmp.Write(data)
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		_ = os.Remove(tmp.Name())
		return failureReply(errors.Join(werr, cerr))
	}
	if err := os.Rename(tmp.Name(), out); err != nil {
		_ = os.Remove(tmp.Name())
		return failureReply(err)
	}
	return &Reply{Path: out}
}

// LibraryPictures lists the Library's pictures, newest first, as []wire.LibraryPicture with the notes that link to each
// (ADR 0167).
func LibraryPictures(dataDir string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	list, err := library.ListPictures(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	out := make([]wire.LibraryPicture, 0, len(list))
	for _, p := range list {
		w := wire.LibraryPicture{Link: p.Link, UsedBy: make([]wire.LibraryPictureUse, 0, len(p.UsedBy))}
		if !p.Added.IsZero() {
			w.Added = rfc(p.Added)
		}
		for _, u := range p.UsedBy {
			w.UsedBy = append(w.UsedBy, wire.LibraryPictureUse{ID: u.ID, Title: u.Title})
		}
		out = append(out, w)
	}
	return &Reply{Value: encode(out)}
}

// NotePicturesDelete removes pictures from the Library in one commit (ADR 0171). linksJSON is a JSON array of links. A
// picture that a note links to is "inUse" unless unlink is set, which takes its lines out of the notes in the same commit.
func NotePicturesDelete(dataDir, linksJSON string, unlink bool) *Reply {
	var links []string
	if err := json.Unmarshal([]byte(linksJSON), &links); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("bridge: the pictures to delete: %w", err)})
	}
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	if err := library.DeletePictures(context.Background(), r, links, unlink, time.Now()); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}
