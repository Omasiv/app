package bridge

import (
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/wire"
)

// siteFile finds the site's single file called name.
func (st readState) siteFile(name string) (schema.File, error) {
	files, err := content.SiteFiles(st.snap, st.sch)
	if err != nil {
		return schema.File{}, err
	}
	return content.SiteFileNamed(files, name)
}

// SiteFiles lists the site's single files: those its config names, else those its generator has (ADR 0248). Value is a
// JSON list of wire.SiteFile.
func SiteFiles(dir, branch, prefix, username, token string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	files, err := content.SiteFiles(st.snap, st.sch)
	if err != nil {
		return failureReply(err)
	}
	out := []wire.SiteFile{}
	for _, f := range files {
		out = append(out, siteFileWire(f))
	}
	return &Reply{Value: encode(out)}
}

// SiteFile reads the single file called file: its draft's version when it has one. Value is a wire.SiteFileContent.
func SiteFile(dir, branch, prefix, username, token, file string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	f, err := st.siteFile(file)
	if err != nil {
		return failureReply(err)
	}
	got, err := content.OpenSiteFile(st.snap, f)
	if err != nil {
		return failureReply(err)
	}
	fields := f.Fields
	if fields == nil {
		fields = []schema.Field{}
	}
	out := wire.SiteFileContent{
		File: siteFileWire(f), Entry: entryValue(got.Entry), Fields: encode(fields), Notes: append([]string{}, got.Notes...),
	}
	return &Reply{Value: encode(out)}
}

// SaveSiteFile changes a single file in its draft, as SaveEntry changes an entry. base is the entry's Base as opened.
func SaveSiteFile(dir, branch, prefix, username, token, file, base, fieldsJSON, deleteJSON, body string, bodySet bool, name, email string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	f, err := st.siteFile(file)
	if err != nil {
		return failureReply(err)
	}
	e := content.Edit{Base: base}
	if e.Fields, err = decodeFields(fieldsJSON); err != nil {
		return failureReply(err)
	}
	if e.Delete, err = decodeNames(deleteJSON); err != nil {
		return failureReply(err)
	}
	if bodySet {
		e.Body = &body
	}
	return savedReply(content.SaveSiteFile(st.s, st.snap, f, e, signature(name, email)))
}

func siteFileWire(f schema.File) wire.SiteFile {
	return wire.SiteFile{Name: f.Name, Label: f.Label, Path: f.Path, Section: f.Section, IsData: f.IsData()}
}
