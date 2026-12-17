package schema

import (
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/frontmatter"
)

// Limits on what inference reads from one collection.
const (
	MaxSamples     = 20        // files read per collection
	MaxSampleBytes = 256 << 10 // larger files are skipped
)

// maxSampleDepth is how deep objects may nest before a field becomes raw.
const maxSampleDepth = 3

var (
	dateRe     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
	dateTimeRe = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}[T ]\d{2}:\d{2}`)
)

var imageKeys = map[string]bool{
	"image": true, "cover": true, "coverimage": true, "thumbnail": true, "hero": true,
	"heroimage": true, "featuredimage": true, "banner": true, "ogimage": true,
}

var imageExts = []string{".png", ".jpg", ".jpeg", ".gif", ".webp", ".avif", ".svg"}

// SampleFields reads the given files (paths in site) and proposes fields and a
// format for their collection. Only the first MaxSamples paths are read. Files
// that cannot be read or parsed are skipped with a warning. It never fails: no
// usable file gives just the body field and YAML frontmatter.
func SampleFields(site fs.FS, files []string) (fields []Field, format Format, warnings []string) {
	if len(files) > MaxSamples {
		files = files[:MaxSamples]
	}
	var samples []map[string]any
	var order []string // top-level keys, first seen first
	seen := map[string]bool{}
	formats := map[frontmatter.Format]int{}
	for _, name := range files {
		src, err := readSample(site, name)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: skipped: %v", name, err))
			continue
		}
		doc, err := frontmatter.Parse(src)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf("%s: skipped: %v", name, err))
			continue
		}
		if doc.Format() == frontmatter.None {
			continue // says nothing about the fields
		}
		formats[doc.Format()]++
		samples = append(samples, doc.Fields())
		for _, k := range doc.Keys() {
			if !seen[k] {
				seen[k] = true
				order = append(order, k)
			}
		}
	}

	s := sampler{}
	fields = s.fields(samples, order, "", 1, true)
	if !seen["body"] {
		fields = append(fields, Field{Name: "body", Label: labelFor("body"), Type: Markdown})
	}

	format = YAMLFrontmatter
	if formats[frontmatter.TOML] > formats[frontmatter.YAML] {
		format = TOMLFrontmatter
	}
	if n := formats[frontmatter.JSON]; n > formats[frontmatter.YAML] &&
		n > formats[frontmatter.TOML] {
		format = JSONFrontmatter
	}
	return fields, format, append(warnings, s.warnings...)
}

// readSample reads one file, refusing anything over MaxSampleBytes without
// reading the rest of it.
func readSample(site fs.FS, name string) ([]byte, error) {
	return readLimited(site, name, MaxSampleBytes)
}

func readLimited(site fs.FS, name string, limit int64) ([]byte, error) {
	f, err := site.Open(name)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }() // read-only: nothing to lose on close
	src, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(src)) > limit {
		return nil, fmt.Errorf("larger than %d KiB", limit>>10)
	}
	return src, nil
}

type sampler struct {
	warnings []string
}

// fields infers one field per key of the maps. path is the dotted name of the
// field holding the maps, "" at the top. required says whether a key found in
// every map may be marked required: true where there is one map per file.
func (s *sampler) fields(
	maps []map[string]any,
	order []string,
	path string,
	depth int,
	required bool,
) []Field {
	fields := make([]Field, 0, len(order)+1)
	for _, key := range order {
		if key == "" {
			// A field needs a name; an empty key is left for the raw view.
			in := ""
			if path != "" {
				in = fmt.Sprintf(" in %q", path)
			}
			s.warnings = append(s.warnings, "an empty key"+in+" was skipped")
			continue
		}
		var values []any
		present := 0
		for _, m := range maps {
			if v, ok := m[key]; ok {
				present++
				if v != nil {
					values = append(values, v)
				}
			}
		}
		keyPath := key
		if path != "" {
			keyPath = path + "." + key
		}
		f := s.field(key, keyPath, values, depth)
		f.Required = required && len(maps) >= 2 && present == len(maps)
		fields = append(fields, f)
	}
	return fields
}

// field infers the type of one key from its non-null values.
func (s *sampler) field(key, path string, values []any, depth int) Field {
	f := Field{Name: key, Label: labelFor(key), Type: String}
	if len(values) == 0 {
		return f
	}
	raw := func(why string) Field {
		top, _, _ := strings.Cut(path, ".")
		at := ""
		if path != top {
			at = " (at " + path + ")"
		}
		s.warnings = append(
			s.warnings,
			fmt.Sprintf("field %q%s: %s; it is edited as raw YAML", top, at, why),
		)
		return Field{Name: key, Label: f.Label, Type: Raw}
	}

	var bools, numbers, lists int
	var strs []string
	var maps []map[string]any
	for _, v := range values {
		switch v := v.(type) {
		case bool:
			bools++
		case int64, float64:
			numbers++
		case string:
			strs = append(strs, v)
		case []any:
			lists++
		case map[string]any:
			maps = append(maps, v)
		}
	}
	n := len(values)
	switch {
	case bools == n:
		f.Type = Boolean
	case numbers == n:
		f.Type = Number
	case len(strs) == n:
		f.Type = stringType(key, strs)
	case len(maps) == n:
		if depth > maxSampleDepth {
			return raw("nested too deep")
		}
		f.Type = Object
		f.Fields = s.fields(maps, nestedOrder(maps), path, depth+1, true)
	case lists == n:
		var items []any
		for _, v := range values {
			items = append(items, v.([]any)...)
		}
		itemStrs := 0
		var itemMaps []map[string]any
		for _, item := range items {
			switch item := item.(type) {
			case string:
				itemStrs++
			case map[string]any:
				itemMaps = append(itemMaps, item)
			}
		}
		f.Type = List
		switch {
		case itemStrs == len(items):
			f.Of = String
		case len(itemMaps) == len(items):
			if depth > maxSampleDepth {
				return raw("nested too deep")
			}
			f.Of = Object
			// Items are not one per file, so nothing says a key is required.
			f.Fields = s.fields(itemMaps, nestedOrder(itemMaps), path, depth+1, false)
		default:
			return raw("its lists hold more than strings or more than objects")
		}
	default:
		return raw("its values are of different kinds")
	}
	return f
}

// stringType picks between date, datetime, image, text and string.
func stringType(key string, values []string) FieldType {
	dates, dateTimes, images, long := 0, 0, 0, false
	for _, v := range values {
		switch {
		case dateRe.MatchString(v):
			dates++
		case dateTimeRe.MatchString(v):
			dateTimes++
		}
		lower := strings.ToLower(v)
		for _, ext := range imageExts {
			if strings.HasSuffix(lower, ext) {
				images++
				break
			}
		}
		if strings.Contains(v, "\n") || len([]rune(v)) > 120 {
			long = true
		}
	}
	name := strings.NewReplacer("_", "", "-", "").Replace(strings.ToLower(key))
	switch {
	case dates == len(values):
		return Date
	case dates+dateTimes == len(values):
		return DateTime
	case imageKeys[name] || images == len(values):
		return Image
	case long:
		return Text
	}
	return String
}

// nestedOrder lists the keys of the maps: first seen first across the maps,
// alphabetical within one, because a decoded map has lost its file order.
func nestedOrder(maps []map[string]any) []string {
	var order []string
	seen := map[string]bool{}
	for _, m := range maps {
		keys := make([]string, 0, len(m))
		for k := range m {
			if !seen[k] {
				seen[k] = true
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		order = append(order, keys...)
	}
	return order
}
