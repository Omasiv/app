package bridge

import (
	"bytes"
	"errors"
	"io/fs"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// GeneralDraft is the draft that changes a site's general settings in omasiv.yml (ADR 0211).
const GeneralDraft = "site-files/general"

// PublicSettings is the General page's public folder (ADR 0211): the folder, whether it is guessed and the site's
// top-level folders to choose from. Nothing is written.
func PublicSettings(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	folders, err := topFolders(st.snap.Main)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.PublicSettings{
		Source: string(st.sch.Source), Folder: st.sch.Public, Inferred: st.sch.PublicInferred,
		Guess: schema.GuessPublic(st.snap.Main), Folders: folders,
	})}
}

// SavePublicSettings writes the site's public folder to omasiv.yml in the site-files/general draft. opened is the
// folder omasiv.yml set when the page opened ("" for a guessed one), and must still be it or the save is stale. public
// is the new folder, or "" to follow the guess, which removes the key. Nothing is written when it is unchanged.
func SavePublicSettings(dir, branch, prefix, username, token, opened, public, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	configured := st.sch.Public
	if st.sch.PublicInferred {
		configured = ""
	}
	if opened != configured {
		return failureReply(&repo.Error{Code: repo.CodeStale, Err: errors.New("the site's public folder changed since it was opened")})
	}
	if public == configured {
		return &Reply{}
	}
	var existing []byte
	if st.sch.Source == schema.SourceOmasiv {
		if err := st.snap.Ensure(omasivConfig); err != nil {
			return failureReply(err)
		}
		if existing, err = fs.ReadFile(st.snap.Main, omasivConfig); err != nil {
			return failureReply(err)
		}
	}
	out, err := schema.WritePublic(existing, st.sch.Collections, public)
	if err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	if existing != nil && bytes.Equal(out, existing) {
		return &Reply{}
	}
	hash, err := st.s.Save(GeneralDraft, []repo.Change{{Path: omasivConfig, Content: out}}, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Draft: GeneralDraft, Value: hash.String()}
}

// topFolders is the site's top-level folders, without hidden ones, sorted.
func topFolders(site fs.FS) ([]string, error) {
	des, err := fs.ReadDir(site, ".")
	if err != nil {
		return nil, err
	}
	out := []string{}
	for _, d := range des {
		if d.IsDir() && !strings.HasPrefix(d.Name(), ".") && d.Name() != "node_modules" {
			out = append(out, d.Name())
		}
	}
	sort.Strings(out)
	return out, nil
}
