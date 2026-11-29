package sitecopy

import (
	"fmt"
	"net/url"
	"path"
	"sort"
	"strconv"
	"strings"

	"github.com/webxsid/pressroom/core/schema"
)

// InventoryReferences finds supported Markdown references and media-valued
// field references without changing source bytes.
func InventoryReferences(
	body []byte,
	fields map[string]any,
	fieldsSchema []schema.Field,
) Inventory {
	out := Inventory{Assets: []Asset{}, Occurrences: []Occurrence{}, Diagnostics: []Diagnostic{}}
	masked := markdownMask(body)
	imageUses := map[string]bool{}
	for _, use := range referenceUses(body, masked) {
		if use.kind == "image" {
			imageUses[normalizeReferenceID(use.id)] = true
		}
	}
	for _, span := range markdownSpans(body, masked) {
		if span.isDefinition && imageUses[normalizeReferenceID(span.referenceID)] {
			span.kind = referenceKind(span.raw, true)
		}
		addReference(&out, span)
	}
	lowerBody := strings.ToLower(string(body))
	if strings.Contains(string(body), "{{<") || strings.Contains(string(body), "{%") ||
		strings.Contains(lowerBody, "url(") ||
		strings.Contains(lowerBody, "<img") {
		out.Diagnostics = append(
			out.Diagnostics,
			Diagnostic{
				ID:       "unsupported-markup-" + stableID(string(body)),
				Severity: "warning",
				Code:     "unsupportedReferenceSyntax",
				Message:  "generator, CSS, or template reference syntax was left unchanged",
			},
		)
	}
	var walk func([]schema.Field, map[string]any, []string)
	walk = func(fs []schema.Field, vals map[string]any, prefix []string) {
		for _, f := range fs {
			p := appendPath(prefix, f.Name)
			v, exists := vals[f.Name]
			if !exists {
				continue
			}
			switch f.Type {
			case schema.Image:
				if s, ok := v.(string); ok {
					addFieldReference(&out, s, "image", p)
				}
			case schema.Markdown:
				if s, ok := v.(string); ok {
					addMarkdownFieldReferences(&out, s, p)
				}
			case schema.List:
				if items, ok := sequence(v); ok {
					for i, item := range items {
						itemPath := appendPath(p, strconv.Itoa(i))
						switch f.Of {
						case schema.Image:
							if s, ok := item.(string); ok {
								addFieldReference(&out, s, "image", itemPath)
							}
						case schema.Markdown:
							if s, ok := item.(string); ok {
								addMarkdownFieldReferences(&out, s, itemPath)
							}
						}
					}
				}
			case schema.Object:
				if m, ok := stringMap(v); ok {
					walk(f.Fields, m, p)
				}
			}
		}
	}
	walk(fieldsSchema, fields, nil)
	return out
}

// Rewrite updates only inventoried URL spans. Replacements may be keyed by
// occurrence ID for per-use decisions or by asset ID for a shared decision.
func Rewrite(
	body []byte,
	fields map[string]any,
	inventory Inventory,
	replacements map[string]string,
) ([]byte, map[string]any, error) {
	data := append([]byte(nil), body...)
	bodyEdits := []textEdit{}
	fieldEdits := map[string][]textEdit{}
	fieldPaths := map[string][]string{}
	updatedFields := cloneValue(fields).(map[string]any)
	for _, occurrence := range inventory.Occurrences {
		replacement, ok := replacements[occurrence.ID]
		if !ok {
			for _, asset := range inventory.Assets {
				if assetHasOccurrence(asset, occurrence.ID) {
					replacement, ok = replacements[asset.ID]
					if ok {
						break
					}
				}
			}
		}
		if !ok {
			continue
		}
		value := replacement + occurrence.Suffix
		if len(occurrence.FieldPath) > 0 {
			if occurrence.Start < 0 && occurrence.End < 0 {
				if err := setExistingPath(updatedFields, occurrence.FieldPath, value); err != nil {
					return nil, nil, err
				}
				continue
			}
			original, ok := valueAt(updatedFields, occurrence.FieldPath)
			fieldText, isText := original.(string)
			if !ok || !isText || occurrence.Start < 0 || occurrence.End < occurrence.Start ||
				occurrence.End > len(fieldText) {
				return nil, nil, fmt.Errorf(
					"invalid Markdown field reference span at %s [%d:%d]",
					pathString(occurrence.FieldPath),
					occurrence.Start,
					occurrence.End,
				)
			}
			key := pathString(occurrence.FieldPath)
			fieldPaths[key] = append([]string(nil), occurrence.FieldPath...)
			fieldEdits[key] = append(
				fieldEdits[key],
				textEdit{start: occurrence.Start, end: occurrence.End, value: value},
			)
			continue
		}
		if occurrence.Start < 0 || occurrence.End < occurrence.Start || occurrence.End > len(data) {
			return nil, nil, fmt.Errorf("invalid reference span")
		}
		bodyEdits = append(
			bodyEdits,
			textEdit{start: occurrence.Start, end: occurrence.End, value: value},
		)
	}
	for key, edits := range fieldEdits {
		original, ok := valueAt(updatedFields, fieldPaths[key])
		fieldText, isText := original.(string)
		if !ok || !isText {
			return nil, nil, fmt.Errorf("markdown field path does not contain text")
		}
		updated, err := applyTextEdits([]byte(fieldText), edits)
		if err != nil {
			return nil, nil, err
		}
		if err := setExistingPath(updatedFields, fieldPaths[key], string(updated)); err != nil {
			return nil, nil, err
		}
	}
	var err error
	data, err = applyTextEdits(data, bodyEdits)
	if err != nil {
		return nil, nil, err
	}
	return data, updatedFields, nil
}

type referenceSpan struct {
	start, end             int
	raw, kind, referenceID string
	isDefinition           bool
	fieldPath              []string
}
type textEdit struct {
	start, end int
	value      string
}

func addMarkdownFieldReferences(out *Inventory, value string, fieldPath []string) {
	body := []byte(value)
	mask := markdownMask(body)
	imageUses := map[string]bool{}
	for _, use := range referenceUses(body, mask) {
		if use.kind == "image" {
			imageUses[normalizeReferenceID(use.id)] = true
		}
	}
	for _, span := range markdownSpans(body, mask) {
		if span.isDefinition && imageUses[normalizeReferenceID(span.referenceID)] {
			span.kind = referenceKind(span.raw, true)
		}
		span.fieldPath = append([]string(nil), fieldPath...)
		addReference(out, span)
	}
}

func applyTextEdits(data []byte, edits []textEdit) ([]byte, error) {
	result := append([]byte(nil), data...)
	sort.Slice(edits, func(i, j int) bool { return edits[i].start > edits[j].start })
	last := len(result) + 1
	for _, edit := range edits {
		if edit.start < 0 || edit.end < edit.start || edit.end > len(result) || edit.end > last {
			return nil, fmt.Errorf("invalid or overlapping reference spans")
		}
		result = append(result[:edit.start], append([]byte(edit.value), result[edit.end:]...)...)
		last = edit.start
	}
	return result, nil
}

func markdownSpans(body, mask []byte) []referenceSpan {
	var out []referenceSpan
	// Definitions are parsed first and their destination span is the only span
	// rewritten for reference-style links, so shared definitions remain shared.
	lineStart := 0
	for lineStart < len(body) {
		lineEnd := lineStart
		for lineEnd < len(body) && body[lineEnd] != '\n' {
			lineEnd++
		}
		if lineEnd < len(body) {
			lineEnd++
		}
		if span, ok := definitionSpan(body, mask, lineStart, lineEnd); ok {
			out = append(out, span)
		}
		lineStart = lineEnd
	}
	for i := 0; i < len(body); i++ {
		if mask[i] == 0 {
			continue
		}
		image := body[i] == '!' && i+1 < len(body) && body[i+1] == '['
		bracket := i
		if image {
			bracket++
		} else if body[i] != '[' {
			continue
		}
		close := matchingBracket(body, mask, bracket)
		if close < 0 || close+1 >= len(body) || body[close+1] != '(' {
			continue
		}
		start, end, raw, ok := destinationSpan(body, mask, close+1)
		if !ok {
			continue
		}
		kind := referenceKind(raw, image)
		out = append(out, referenceSpan{start: start, end: end, raw: raw, kind: kind})
		i = end - 1
	}
	return out
}

func definitionSpan(body, mask []byte, start, end int) (referenceSpan, bool) {
	i := start
	for i < end && (body[i] == ' ' || body[i] == '\t') {
		i++
	}
	if i >= end || body[i] != '[' {
		return referenceSpan{}, false
	}
	close := matchingBracket(body, mask, i)
	if close < 0 || close+1 >= end || body[close+1] != ':' {
		return referenceSpan{}, false
	}
	pos := close + 2
	for pos < end && (body[pos] == ' ' || body[pos] == '\t') {
		pos++
	}
	if pos >= end {
		return referenceSpan{}, false
	}
	first, last, raw, ok := bareDestination(body, pos, end)
	if !ok {
		return referenceSpan{}, false
	}
	return referenceSpan{
		start:        first,
		end:          last,
		raw:          raw,
		kind:         referenceKind(raw, false),
		referenceID:  string(body[i+1 : close]),
		isDefinition: true,
	}, true
}

func destinationSpan(body, mask []byte, open int) (int, int, string, bool) {
	pos := open + 1
	depth := 0
	for pos < len(body) && (body[pos] == ' ' || body[pos] == '\t' || body[pos] == '\n') {
		pos++
	}
	first := pos
	if pos < len(body) && body[pos] == '<' {
		first++
		for pos = first; pos < len(body); pos++ {
			if mask[pos] != 0 && body[pos] == '>' {
				return first, pos, string(body[first:pos]), true
			}
		}
		return 0, 0, "", false
	}
	for ; pos < len(body); pos++ {
		if mask[pos] == 0 {
			return 0, 0, "", false
		}
		switch body[pos] {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				return first, pos, string(body[first:pos]), pos > first
			}
			depth--
		case ' ', '\t', '\n':
			if depth == 0 {
				return first, pos, string(body[first:pos]), pos > first
			}
		case '\\':
			pos++
		}
	}
	return 0, 0, "", false
}

func bareDestination(body []byte, start, end int) (int, int, string, bool) {
	if body[start] == '<' {
		for i := start + 1; i < end; i++ {
			if body[i] == '>' {
				return start + 1, i, string(body[start+1 : i]), true
			}
		}
		return 0, 0, "", false
	}
	i := start
	for i < end && body[i] != ' ' && body[i] != '\t' && body[i] != '\r' && body[i] != '\n' {
		i++
	}
	if i == start {
		return 0, 0, "", false
	}
	return start, i, string(body[start:i]), true
}

func matchingBracket(body, mask []byte, start int) int {
	depth := 0
	for i := start; i < len(body); i++ {
		if mask[i] == 0 {
			return -1
		}
		if body[i] == '\\' {
			i++
			continue
		}
		if body[i] == '[' {
			depth++
		}
		if body[i] == ']' {
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

func markdownMask(body []byte) []byte {
	mask := make([]byte, len(body))
	for i := range mask {
		mask[i] = 1
	}
	inFence := false
	for start := 0; start < len(body); {
		end := start
		for end < len(body) && body[end] != '\n' {
			end++
		}
		line := strings.TrimSpace(string(body[start:end]))
		if strings.HasPrefix(line, "```") || strings.HasPrefix(line, "~~~") {
			inFence = !inFence
		}
		if inFence {
			for i := start; i < end; i++ {
				mask[i] = 0
			}
		}
		if end < len(body) {
			end++
		}
		start = end
	}
	for i := 0; i < len(body); i++ {
		if mask[i] == 0 || body[i] != '`' {
			continue
		}
		j := i + 1
		for j < len(body) && body[j] == '`' {
			j++
		}
		count := j - i
		for k := j; k < len(body); k++ {
			if mask[k] != 0 && body[k] == '`' {
				n := k + 1
				for n < len(body) && body[n] == '`' {
					n++
				}
				if n-k == count {
					for x := i; x < n; x++ {
						mask[x] = 0
					}
					i = n - 1
					break
				}
				k = n - 1
			}
		}
	}
	return mask
}

func referenceKind(raw string, image bool) string {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err == nil && (u.IsAbs() || strings.HasPrefix(raw, "//")) {
		return "external"
	}
	if image {
		return "image"
	}
	ext := strings.ToLower(path.Ext(strings.SplitN(strings.SplitN(raw, "?", 2)[0], "#", 2)[0]))
	if strings.Contains(
		" .pdf .zip .txt .csv .doc .docx .xls .xlsx .ppt .pptx .mp3 .mp4 .webm .wav .ogg .tar .gz .",
		" "+ext+" ",
	) {
		return "attachment"
	}
	return "contentLink"
}

func addReference(out *Inventory, span referenceSpan) {
	ref := strings.TrimSpace(span.raw)
	if ref == "" {
		return
	}
	base, suffix := splitSuffix(ref)
	occ := Occurrence{
		ID:        "occ-" + stableID(ref, fmt.Sprint(span.start), fmt.Sprint(span.fieldPath)),
		Kind:      span.kind,
		Start:     span.start,
		End:       span.end,
		FieldPath: append([]string(nil), span.fieldPath...),
		Reference: ref,
		Suffix:    suffix,
	}
	out.Occurrences = append(out.Occurrences, occ)
	assetID := "asset-" + stableID(base, span.kind)
	for i := range out.Assets {
		if out.Assets[i].ID == assetID {
			out.Assets[i].Occurrences = append(out.Assets[i].Occurrences, occ)
			return
		}
	}
	asset := Asset{ID: assetID, Reference: ref, Kind: span.kind, Occurrences: []Occurrence{occ}}
	if span.kind != "external" && span.kind != "contentLink" {
		if decoded, err := url.PathUnescape(base); err == nil {
			asset.SourcePath = decoded
		}
	}
	out.Assets = append(out.Assets, asset)
}

func addFieldReference(out *Inventory, raw, kind string, fieldPath []string) {
	span := referenceSpan{
		start:     -1,
		end:       -1,
		raw:       raw,
		kind:      referenceKind(raw, kind == "image"),
		fieldPath: fieldPath,
	}
	addReference(out, span)
}

func splitSuffix(raw string) (string, string) {
	idx := len(raw)
	if q := strings.IndexAny(raw, "?#"); q >= 0 {
		idx = q
	}
	return raw[:idx], raw[idx:]
}

func normalizeReferenceID(id string) string {
	return strings.ToLower(strings.Join(strings.Fields(strings.TrimSpace(id)), " "))
}

func assetHasOccurrence(asset Asset, id string) bool {
	for _, o := range asset.Occurrences {
		if o.ID == id {
			return true
		}
	}
	return false
}

func referenceUses(body, mask []byte) []struct{ id, kind string } {
	var out []struct{ id, kind string }
	for i := 0; i < len(body); i++ {
		if mask[i] == 0 {
			continue
		}
		image := body[i] == '!' && i+1 < len(body) && body[i+1] == '['
		bracket := i
		if image {
			bracket++
		} else if body[i] != '[' {
			continue
		}
		close := matchingBracket(body, mask, bracket)
		if close < 0 {
			continue
		}
		j := close + 1
		for j < len(body) && (body[j] == ' ' || body[j] == '\t') {
			j++
		}
		if j < len(body) && body[j] == '[' {
			k := matchingBracket(body, mask, j)
			if k > j {
				kind := "link"
				if image {
					kind = "image"
				}
				out = append(out, struct{ id, kind string }{string(body[j+1 : k]), kind})
			}
		}
		i = close
	}
	return out
}

func setExistingPath(m map[string]any, path []string, value any) error {
	if len(path) == 0 {
		return fmt.Errorf("empty field path")
	}
	_, err := setValueAt(m, path, value)
	return err
}

func setValueAt(current any, path []string, value any) (any, error) {
	if len(path) == 0 {
		return value, nil
	}
	if values, ok := stringMap(current); ok {
		child, exists := values[path[0]]
		if !exists {
			return nil, fmt.Errorf("field path does not exist")
		}
		updated, err := setValueAt(child, path[1:], value)
		if err != nil {
			return nil, err
		}
		values[path[0]] = updated
		return values, nil
	}
	if items, ok := sequence(current); ok {
		index, err := strconv.Atoi(path[0])
		if err != nil || index < 0 || index >= len(items) {
			return nil, fmt.Errorf("field path does not exist")
		}
		updated, err := setValueAt(items[index], path[1:], value)
		if err != nil {
			return nil, err
		}
		items[index] = updated
		return items, nil
	}
	return nil, fmt.Errorf("field path does not exist")
}
