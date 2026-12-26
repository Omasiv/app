package schema

import (
	"io/fs"
	"path"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/datafile"
)

// fileProposer is an adapter that also proposes single files: the site's
// own settings in its config, and its data files.
type fileProposer interface {
	Files(site fs.FS) []File
}

// inferFiles proposes single files with the first adapter that detects the site.
func inferFiles(site fs.FS) []File {
	for _, a := range Adapters() {
		if !a.Detect(site) {
			continue
		}
		if fp, ok := a.(fileProposer); ok {
			return fp.Files(site)
		}
		return nil
	}
	return nil
}

// configSources are the config files the adapters propose files from, and dataDirs the folders of data files.
var (
	configSources = []string{
		"hugo.toml", "hugo.yaml", "hugo.yml", "config.toml", "config.yaml", "config.yml",
		"config/_default/params.toml", "config/_default/params.yaml", "config/_default/params.yml",
		"hugo.json", "config.json",
		"_config.yml", "_config.yaml", "_config.toml",
	}
	dataDirs = []string{"data", "_data", "src/_data", "content/_data", "src/data"}
)

// FileSources are the files that single files are proposed from, for a caller to fetch before Load when a blob-free clone
// may not hold them. Only names are read here.
func FileSources(site fs.FS) []string {
	var out []string
	for _, p := range configSources {
		if anyFile(site, p) != "" {
			out = append(out, p)
		}
	}
	for _, dir := range dataDirs {
		ents, err := fs.ReadDir(site, dir)
		if err != nil {
			continue
		}
		n := 0
		for _, e := range ents {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") || datafile.KindOf(e.Name()) == "" {
				continue
			}
			out = append(out, path.Join(dir, e.Name()))
			// Some may turn out to be lists, which are not proposed, so more are read than can be shown.
			if n++; n == 2*maxDataFiles {
				break
			}
		}
	}
	return out
}

// maxDataFiles bounds how many data files of one folder are proposed.
const maxDataFiles = 30

func (hugoAdapter) Files(site fs.FS) []File {
	cfg := anyFile(
		site,
		"hugo.toml",
		"hugo.yaml",
		"hugo.yml",
		"config.toml",
		"config.yaml",
		"config.yml",
		"hugo.json",
		"config.json",
	)
	var out []File
	if cfg != "" {
		out = append(out, siteSettings(site, cfg, "title", "copyright")...)
		out = append(out, section(site, cfg, "params", "Site parameters")...)
	}
	if p := anyFile(site, "config/_default/params.toml", "config/_default/params.yaml", "config/_default/params.yml"); p != "" {
		out = appendNew(out, File{Name: "params", Label: "Site parameters", Path: p})
	}
	return append(out, dataFiles(site, "data")...)
}

func (zolaAdapter) Files(site fs.FS) []File {
	out := siteSettings(site, "config.toml", "title", "description")
	return append(out, section(site, "config.toml", "extra", "Extra settings")...)
}

func (jekyllAdapter) Files(site fs.FS) []File {
	cfg := anyFile(site, "_config.yml", "_config.yaml", "_config.toml")
	var out []File
	if cfg != "" {
		out = siteSettings(site, cfg, "title", "description", "author", "email")
	}
	return append(out, dataFiles(site, "_data")...)
}

func (eleventyAdapter) Files(site fs.FS) []File {
	for _, d := range []string{"_data", "src/_data", "content/_data"} {
		if isDir(site, d) {
			return dataFiles(site, d)
		}
	}
	return nil
}

func (astroAdapter) Files(site fs.FS) []File { return dataFiles(site, "src/data") }

// siteSettings proposes the config's top-level keys a site editor cares
// about (its title...), those the file has; nothing if it has none.
func siteSettings(site fs.FS, cfg string, keys ...string) []File {
	f := File{Name: "site", Label: "Site", Path: cfg, Format: formatOf(cfg)}
	fields, _ := fileFields(site, f)
	want := map[string]int{}
	for i, k := range keys {
		want[k] = i
	}
	for _, x := range fields {
		if _, ok := want[x.Name]; ok && x.Type != Object && x.Type != List {
			f.Fields = append(f.Fields, x)
		}
	}
	if len(f.Fields) == 0 {
		return nil
	}
	sort.SliceStable(
		f.Fields,
		func(i, j int) bool { return want[f.Fields[i].Name] < want[f.Fields[j].Name] },
	)
	return []File{f}
}

// section proposes one table or mapping of a config file, if it has it.
func section(site fs.FS, cfg, key, label string) []File {
	if datafile.KindOf(cfg) == datafile.JSON {
		return nil
	}
	src, err := readLimited(site, cfg, MaxConfigBytes)
	if err != nil {
		return nil
	}
	d, err := datafile.Open(cfg, src, key)
	if err != nil || len(d.Keys()) == 0 {
		return nil
	}
	return []File{{Name: key, Label: label, Path: cfg, Section: key, Format: formatOf(cfg)}}
}

// dataFiles proposes each YAML, TOML or JSON file directly in dir.
func dataFiles(site fs.FS, dir string) []File {
	ents, err := fs.ReadDir(site, dir)
	if err != nil {
		return nil
	}
	var out []File
	for _, e := range ents {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") || datafile.KindOf(e.Name()) == "" {
			continue
		}
		p := path.Join(dir, e.Name())
		if src, err := readLimited(site, p, MaxConfigBytes); err != nil {
			continue
		} else if _, err := datafile.Open(p, src, ""); err != nil {
			continue // a list at the top, or not readable: nothing to edit as fields
		}
		stem := strings.TrimSuffix(e.Name(), path.Ext(e.Name()))
		name := strings.TrimLeft(path.Base(dir), "_") + "/" + stem
		if !fileName.MatchString(name) {
			continue
		}
		out = appendNew(out, File{Name: name, Label: labelFor(stem), Path: p})
		if len(out) == maxDataFiles {
			break
		}
	}
	return out
}

func appendNew(files []File, f File) []File {
	for _, x := range files {
		if x.Name == f.Name {
			return files
		}
	}
	return append(files, f)
}
