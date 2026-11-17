package schema

import (
	"fmt"
	"io/fs"
	"strings"

	"gopkg.in/yaml.v3"
)

// Storage is where new media goes.
type Storage string

const (
	StorageRepo Storage = "repo" // into Media.Input in the repository (the default)
	StorageS3   Storage = "s3"   // to S3-compatible storage
)

// DefaultMaxWidth is the width images are shrunk to when Media.MaxWidth is 0.
const DefaultMaxWidth = 2400

// DefaultMediaName names a media target the config left unnamed.
const DefaultMediaName = "default"

// Media is one place a site keeps images, and how pages refer to them. A site
// may have several; the first is the default.
type Media struct {
	Name     string    `json:"name"`
	Input    string    `json:"input"`              // repo folder, e.g. "static/images"; "" for s3
	Output   string    `json:"output"`             // public path prefix, e.g. "/images"
	Storage  Storage   `json:"storage"`            // repo or s3
	MaxWidth int       `json:"maxWidth,omitempty"` // 0 = DefaultMaxWidth
	S3       *S3Config `json:"s3,omitempty"`
	Inferred bool      `json:"inferred,omitempty"` // guessed from the site's folders, not configured
}

// S3Config is an S3-compatible bucket. Keys are never part of it: they belong
// to a storage identity on each device (ADR 0015), which also gives the
// endpoint and region when the config leaves them out.
type S3Config struct {
	Endpoint  string `json:"endpoint,omitempty"` // e.g. https://<account>.r2.cloudflarestorage.com
	Bucket    string `json:"bucket"`
	Region    string `json:"region,omitempty"` // "auto" for R2; default us-east-1
	PublicURL string `json:"publicUrl"`        // base URL the site serves objects from
	Prefix    string `json:"prefix,omitempty"` // key prefix; may use {year} and {month}
}

// validateMedia checks every target and that names are unique.
func validateMedia(ms []Media) error {
	seen := map[string]bool{}
	for i := range ms {
		if ms[i].Name == "" || strings.ContainsAny(ms[i].Name, "*[]:") {
			return fmt.Errorf("%w: media: a media target needs a name without * [ ] or :, got %q", ErrConfig, ms[i].Name)
		}
		if seen[ms[i].Name] {
			return fmt.Errorf("%w: media: two media targets are named %q", ErrConfig, ms[i].Name)
		}
		seen[ms[i].Name] = true
		if err := ms[i].validate(); err != nil {
			return err
		}
	}
	return nil
}

func (m *Media) validate() error {
	switch m.Storage {
	case StorageRepo:
		if m.Input == "" || m.Input == "." || !fs.ValidPath(m.Input) || strings.Contains(m.Input, `\`) {
			return fmt.Errorf("%w: media: input must be a folder inside the site, written with single forward slashes, got %q", ErrConfig, m.Input)
		}
	case StorageS3:
		if m.S3 == nil || m.S3.Bucket == "" || m.S3.PublicURL == "" {
			return fmt.Errorf("%w: media %q: s3 needs bucket and publicUrl", ErrConfig, m.Name)
		}
		for _, u := range []string{m.S3.Endpoint, m.S3.PublicURL} {
			if u != "" && !strings.HasPrefix(u, "https://") && !strings.HasPrefix(u, "http://") {
				return fmt.Errorf("%w: media: s3 %q must be an http(s) URL", ErrConfig, u)
			}
		}
	default:
		return fmt.Errorf("%w: media: unknown storage %q (repo or s3)", ErrConfig, m.Storage)
	}
	if m.MaxWidth < 0 {
		return fmt.Errorf("%w: media: maxWidth must be positive", ErrConfig)
	}
	return nil
}

// repoMedia is repository media from an input folder and an output prefix.
func repoMedia(input, output string) *Media {
	// Not cleaned: a ".." must fail validation, not be folded away.
	input = strings.Trim(strings.TrimSpace(input), "/")
	if output == "" {
		output = "/" + input
	}
	if !strings.HasPrefix(output, "/") && !strings.Contains(output, "://") {
		output = "/" + output
	}
	return &Media{Input: input, Output: strings.TrimSuffix(output, "/"), Storage: StorageRepo}
}

// pagesCMSMedia reads .pages.yml "media": a folder, {input, output}, or a
// list of named media (the first is the default).
func pagesCMSMedia(root *yaml.Node, w *walk) ([]Media, error) {
	n := get(root, "media")
	if n == nil {
		return nil, nil
	}
	n = resolve(n)
	items := []*yaml.Node{n}
	if n.Kind == yaml.SequenceNode {
		items = n.Content
	}
	var out []Media
	for _, n := range items {
		n = resolve(n)
		switch {
		case n.Kind == yaml.ScalarNode:
			m := repoMedia(n.Value, "")
			m.Name = DefaultMediaName
			out = append(out, *m)
		case isMap(n):
			name, err := str(n, "name")
			if err != nil {
				return nil, err
			}
			in, err := str(n, "input")
			if err != nil {
				return nil, err
			}
			o, err := str(n, "output")
			if err != nil {
				return nil, err
			}
			if in == "" {
				w.warnf("media has no input folder; ignored")
				continue
			}
			m := repoMedia(in, o)
			m.Name = name
			if m.Name == "" {
				m.Name = DefaultMediaName
			}
			out = append(out, *m)
		default:
			return nil, at(n, "media must be a folder or a mapping with input and output")
		}
	}
	return out, nil
}

// decapMedia reads Decap/Sveltia media_folder and public_folder.
func decapMedia(root *yaml.Node) ([]Media, error) {
	in, err := str(root, "media_folder")
	if err != nil || in == "" {
		return nil, err
	}
	out, err := str(root, "public_folder")
	if err != nil {
		return nil, err
	}
	m := repoMedia(in, out)
	m.Name = DefaultMediaName
	return []Media{*m}, nil
}

// pressroomMedia reads pressroom.yml "media": one mapping, or a list of
// named mappings (the first is the default).
func pressroomMedia(root *yaml.Node) ([]Media, error) {
	n := get(root, "media")
	if n == nil {
		return nil, nil
	}
	n = resolve(n)
	items := []*yaml.Node{n}
	if n.Kind == yaml.SequenceNode {
		items = n.Content
	}
	var out []Media
	for _, n := range items {
		n = resolve(n)
		if !isMap(n) {
			return nil, at(n, "media must be a mapping or a list of mappings")
		}
		m, err := pressroomTarget(n)
		if err != nil {
			return nil, err
		}
		out = append(out, *m)
	}
	return out, nil
}

func pressroomTarget(n *yaml.Node) (*Media, error) {
	name, err := str(n, "name")
	if err != nil {
		return nil, err
	}
	if name == "" {
		name = DefaultMediaName
	}
	storage, err := str(n, "storage")
	if err != nil {
		return nil, err
	}
	in, err := str(n, "input")
	if err != nil {
		return nil, err
	}
	out, err := str(n, "output")
	if err != nil {
		return nil, err
	}
	var m *Media
	if storage == "" || storage == string(StorageRepo) {
		if in == "" {
			return nil, at(n, "media needs an input folder")
		}
		m = repoMedia(in, out)
	} else {
		m = &Media{Storage: Storage(storage), Output: out}
	}
	m.Name = name
	if v := get(n, "maxWidth"); v != nil {
		if err := v.Decode(&m.MaxWidth); err != nil {
			return nil, at(v, "maxWidth must be a number")
		}
	}
	if s3 := get(n, "s3"); s3 != nil {
		if !isMap(s3) {
			return nil, at(s3, "s3 must be a mapping")
		}
		c := &S3Config{}
		for key, dst := range map[string]*string{"endpoint": &c.Endpoint, "bucket": &c.Bucket, "region": &c.Region, "publicUrl": &c.PublicURL, "prefix": &c.Prefix} {
			if *dst, err = str(s3, key); err != nil {
				return nil, err
			}
		}
		c.Endpoint = strings.TrimSuffix(c.Endpoint, "/")
		c.PublicURL = strings.TrimSuffix(c.PublicURL, "/")
		c.Prefix = strings.Trim(c.Prefix, "/")
		m.S3 = c
	}
	return m, nil
}

// guessMedia picks a media folder from the site's folders when no config
// names one: an existing images folder, else one inside the generator's
// static folder. nil if the site has none of them.
func guessMedia(site fs.FS) []Media {
	isDir := func(p string) bool {
		st, err := fs.Stat(site, p)
		return err == nil && st.IsDir()
	}
	public := func(p string) string { // static/ and public/ are served from the site root
		for _, root := range []string{"static/", "public/"} {
			if rest, ok := strings.CutPrefix(p, root); ok {
				return "/" + rest
			}
		}
		return "/" + p
	}
	for _, p := range []string{"static/images", "public/images", "assets/images", "static/img", "public/img", "assets/img", "images", "img"} {
		if isDir(p) {
			m := repoMedia(p, public(p))
			m.Inferred = true
			m.Name = DefaultMediaName
			return []Media{*m}
		}
	}
	for _, root := range []string{"static", "public", "assets"} {
		if isDir(root) {
			m := repoMedia(root+"/images", public(root+"/images"))
			m.Inferred = true
			m.Name = DefaultMediaName
			return []Media{*m}
		}
	}
	return nil
}
