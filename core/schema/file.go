package schema

import (
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/webxsid/pressroom/core/datafile"
	"gopkg.in/yaml.v3"
)

// Data file formats: a single file that is all fields, no body.
const (
	YAMLData Format = "yaml"
	TOMLData Format = "toml"
	JSONData Format = "json"
)

// File is one file edited on its own: a page (an About page: fields and a
// body) or a data or config file (_data/site.yml, Hugo's [params]).
type File struct {
	Name  string `json:"name"`
	Label string `json:"label,omitempty"`
	Path  string `json:"path"` // the file, slash-separated, inside the site
	// Section is the top-level key edited (a TOML table, a YAML mapping);
	// "" = the whole file. Data files only.
	Section string  `json:"section,omitempty"`
	Format  Format  `json:"format"` // from the extension: a frontmatter format for pages, yaml/toml/json for data
	Fields  []Field `json:"fields"` // none in the config: inferred from the file
}

var fileName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_.-]*(/[A-Za-z0-9][A-Za-z0-9_.-]*)*$`)

// IsData reports whether the file is a data file (no body).
func (f File) IsData() bool {
	return f.Format == YAMLData || f.Format == TOMLData || f.Format == JSONData
}

func validateFiles(files []File) error {
	names := map[string]bool{}
	for _, f := range files {
		if !fileName.MatchString(f.Name) || strings.Contains(f.Name, "..") {
			return fmt.Errorf(
				"%w: file %q: a name is letters, digits, \".\", \"_\", \"-\" and \"/\"",
				ErrConfig,
				f.Name,
			)
		}
		if names[f.Name] {
			return fmt.Errorf("%w: two files are named %q", ErrConfig, f.Name)
		}
		names[f.Name] = true
		if f.Path == "" || !fs.ValidPath(f.Path) || f.Path == "." || strings.Contains(f.Path, `\`) {
			return fmt.Errorf(
				"%w: file %q: path must be a file inside the site, written with single forward slashes, got %q",
				ErrConfig,
				f.Name,
				f.Path,
			)
		}
		switch f.Format {
		case YAMLData, TOMLData:
		case JSONData:
			if f.Section != "" {
				return fmt.Errorf(
					"%w: file %q: a section of a JSON file can't be edited",
					ErrConfig,
					f.Name,
				)
			}
		case YAMLFrontmatter, TOMLFrontmatter, JSONFrontmatter:
			if f.Section != "" {
				return fmt.Errorf("%w: file %q: only data files have sections", ErrConfig, f.Name)
			}
		default:
			return fmt.Errorf(
				"%w: file %q: %q is not a page (.md) or a YAML, TOML or JSON file",
				ErrConfig,
				f.Name,
				f.Path,
			)
		}
		if err := validateFields(f.Fields, 1); err != nil {
			return fmt.Errorf("%w: file %q: %v", ErrConfig, f.Name, err)
		}
	}
	return nil
}

func entryExt(p string) bool {
	switch strings.ToLower(path.Ext(p)) {
	case ".md", ".markdown", ".mdx":
		return true
	}
	return false
}

// formatOf is a file's format from its extension; pages default to YAML
// frontmatter (the file decides when read).
func formatOf(p string) Format {
	switch datafile.KindOf(p) {
	case datafile.YAML:
		return YAMLData
	case datafile.TOML:
		return TOMLData
	case datafile.JSON:
		return JSONData
	}
	if entryExt(p) {
		return YAMLFrontmatter
	}
	return ""
}

// finishFile fills in what a config may leave out, reading the file for
// its fields when none are given. A file that doesn't exist yet keeps no
// fields: it can't be edited until it does.
func finishFile(site fs.FS, f *File) []string {
	f.Path = strings.Trim(f.Path, "/")
	if f.Label == "" {
		f.Label = labelFor(path.Base(f.Name))
	}
	if f.Format == "" || !f.IsData() {
		f.Format = formatOf(f.Path)
	}
	var warnings []string
	if len(f.Fields) == 0 && site != nil {
		f.Fields, warnings = fileFields(site, *f)
	}
	if f.Fields == nil {
		f.Fields = []Field{}
	}
	finishFields(f.Fields)
	return warnings
}

// fileFields proposes fields from the file's own values.
func fileFields(site fs.FS, f File) ([]Field, []string) {
	if _, err := fs.Stat(site, f.Path); err != nil {
		return nil, []string{fmt.Sprintf("file %q: %s doesn't exist yet", f.Name, f.Path)}
	}
	if !f.IsData() {
		fields, _, w := SampleFields(site, []string{f.Path})
		return fields, w
	}
	src, err := readLimited(site, f.Path, MaxConfigBytes)
	if err != nil {
		return nil, []string{fmt.Sprintf("file %q: %v", f.Name, err)}
	}
	d, err := datafile.Open(f.Path, src, f.Section)
	if err != nil {
		return nil, []string{fmt.Sprintf("file %q: %v", f.Name, err)}
	}
	s := sampler{}
	fields := s.fields([]map[string]any{d.Fields()}, d.Keys(), "", 1, false)
	return fields, s.warnings
}

// pressroomFile reads one entry of pressroom.yml's "files".
func pressroomFile(n *yaml.Node, w *walk) (File, error) {
	f := File{}
	var err error
	if !isMap(n) {
		return f, at(n, "a file must be a mapping with name and path")
	}
	for key, dst := range map[string]*string{"name": &f.Name, "label": &f.Label, "path": &f.Path, "section": &f.Section} {
		if *dst, err = str(n, key); err != nil {
			return f, err
		}
	}
	if f.Name == "" || f.Path == "" {
		return f, at(n, "a file needs a name and a path")
	}
	if get(n, "fields") != nil {
		if f.Fields, err = pressroomFields(n, 1, w); err != nil {
			return f, err
		}
	}
	f.Format = formatOf(f.Path)
	return f, nil
}

// finishFiles completes a schema's files from the site and checks them.
func (s *Schema) finishFiles(site fs.FS) {
	for i := range s.Files {
		s.Warnings = append(s.Warnings, finishFile(site, &s.Files[i])...)
	}
}
