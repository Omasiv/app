// Package notes implements the portable Markdown document format used by the
// account-wide Library notes and scratchpad.
package notes

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/frontmatter"
)

const (
	Version         = 1
	ScratchpadID    = "scratchpad"
	ScratchpadTitle = "Scratchpad"
)

var (
	ErrInvalidDocument    = errors.New("notes: invalid document")
	ErrUnsupportedVersion = errors.New("notes: unsupported document version")
	ErrInvalidID          = errors.New("notes: invalid document id")
)

var idPattern = regexp.MustCompile(`^[0-9a-f]{32}$`)

// UnsupportedVersionError reports a document format version this client cannot edit.
type UnsupportedVersionError struct{ Version int64 }

func (e *UnsupportedVersionError) Error() string {
	return fmt.Sprintf("notes: unsupported document version %d", e.Version)
}
func (e *UnsupportedVersionError) Is(target error) bool { return target == ErrUnsupportedVersion }

// Document is a portable Library Markdown document.
type Document struct {
	ID, Title                   string
	Tags                        []string
	Created, Updated            time.Time
	Body                        string
	OperationID, Source, Digest string
}

// Edit contains the mutable fields of a note. Identity and creation time are immutable.
type Edit struct {
	Title *string
	Tags  *[]string
	Body  *string
}

func validID(id string) bool { return id == ScratchpadID || idPattern.MatchString(id) }

// Parse validates a version 1 YAML-frontmatter Library document.
func Parse(src []byte) (Document, error) {
	var out Document
	doc, err := frontmatter.Parse(src)
	if err != nil {
		return out, fmt.Errorf("%w: %v", ErrInvalidDocument, err)
	}
	if doc.Format() != frontmatter.YAML {
		return out, fmt.Errorf("%w: notes require YAML frontmatter", ErrInvalidDocument)
	}
	fields := doc.Fields()
	version, ok := intValue(fields["version"])
	if !ok {
		return out, fmt.Errorf("%w: missing or invalid version", ErrInvalidDocument)
	}
	if version != Version {
		return out, &UnsupportedVersionError{Version: version}
	}
	id, ok := fields["id"].(string)
	if !ok || !validID(id) {
		return out, fmt.Errorf("%w: %q", ErrInvalidID, id)
	}
	title, ok := fields["title"].(string)
	if !ok || strings.TrimSpace(title) == "" {
		return out, fmt.Errorf("%w: title is required", ErrInvalidDocument)
	}
	if id == ScratchpadID && title != ScratchpadTitle {
		return out, fmt.Errorf("%w: scratchpad title is reserved", ErrInvalidDocument)
	}
	tags, ok := stringSlice(fields["tags"])
	if !ok {
		return out, fmt.Errorf("%w: tags must be a string list", ErrInvalidDocument)
	}
	created, ok := timeValue(fields["created"])
	if !ok {
		return out, fmt.Errorf("%w: created must be a UTC RFC3339 timestamp", ErrInvalidDocument)
	}
	updated, ok := timeValue(fields["updated"])
	if !ok {
		return out, fmt.Errorf("%w: updated must be a UTC RFC3339 timestamp", ErrInvalidDocument)
	}
	out = Document{
		ID:          id,
		Title:       title,
		Tags:        NormalizeTags(tags),
		Created:     created,
		Updated:     updated,
		Body:        string(doc.Body()),
		OperationID: stringValue(fields["extraction_operation"]),
		Source:      stringValue(fields["extraction_source"]),
		Digest:      stringValue(fields["extraction_digest"]),
	}
	return out, nil
}

// Encode creates a canonical version 1 YAML document.
func Encode(doc Document) ([]byte, error) {
	if !validID(doc.ID) {
		return nil, fmt.Errorf("%w: %q", ErrInvalidID, doc.ID)
	}
	if strings.TrimSpace(doc.Title) == "" ||
		(doc.ID == ScratchpadID && doc.Title != ScratchpadTitle) {
		return nil, fmt.Errorf("%w: title is required or reserved", ErrInvalidDocument)
	}
	if doc.Created.IsZero() || doc.Updated.IsZero() {
		return nil, fmt.Errorf("%w: timestamps are required", ErrInvalidDocument)
	}
	fm, err := frontmatter.New(frontmatter.YAML)
	if err != nil {
		return nil, err
	}
	for _, field := range []struct {
		k string
		v any
	}{
		{"version", Version},
		{"id", doc.ID},
		{"title", doc.Title},
		{"tags", NormalizeTags(doc.Tags)},
		{"created", frontmatter.Plain(doc.Created.UTC().Format(time.RFC3339))},
		{"updated", frontmatter.Plain(doc.Updated.UTC().Format(time.RFC3339))},
	} {
		if err := fm.Set(field.k, field.v); err != nil {
			return nil, err
		}
	}
	if doc.OperationID != "" {
		if err := fm.Set("extraction_operation", doc.OperationID); err != nil {
			return nil, err
		}
	}
	if doc.Digest != "" {
		if err := fm.Set("extraction_digest", doc.Digest); err != nil {
			return nil, err
		}
	}
	if doc.Source != "" {
		if err := fm.Set("extraction_source", doc.Source); err != nil {
			return nil, err
		}
	}
	fm.SetBody([]byte(doc.Body))
	return fm.Bytes(), nil
}

// Patch updates only fields supplied in edit and changes updated only when a
// field actually changes. Unrelated frontmatter bytes are left intact.
func Patch(src []byte, edit Edit, at time.Time) ([]byte, error) {
	current, err := Parse(src)
	if err != nil {
		return nil, err
	}
	fm, err := frontmatter.Parse(src)
	if err != nil {
		return nil, err
	}
	changed := false
	if edit.Title != nil && *edit.Title != current.Title {
		if strings.TrimSpace(*edit.Title) == "" ||
			(current.ID == ScratchpadID && *edit.Title != ScratchpadTitle) {
			return nil, fmt.Errorf("%w: invalid title", ErrInvalidDocument)
		}
		if err := fm.Set("title", *edit.Title); err != nil {
			return nil, err
		}
		changed = true
	}
	if edit.Tags != nil {
		tags := NormalizeTags(*edit.Tags)
		if !equalStrings(tags, current.Tags) {
			if err := fm.Set("tags", tags); err != nil {
				return nil, err
			}
			changed = true
		}
	}
	if edit.Body != nil && *edit.Body != current.Body {
		fm.SetBody([]byte(*edit.Body))
		changed = true
	}
	if !changed {
		return append([]byte(nil), src...), nil
	}
	if at.IsZero() {
		return nil, fmt.Errorf("%w: update time is required", ErrInvalidDocument)
	}
	if err := fm.Set("updated", frontmatter.Plain(at.UTC().Format(time.RFC3339))); err != nil {
		return nil, err
	}
	return fm.Bytes(), nil
}

func intValue(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int64:
		return n, true
	}
	return 0, false
}
func stringValue(v any) string { s, _ := v.(string); return s }
func stringSlice(v any) ([]string, bool) {
	switch list := v.(type) {
	case []string:
		return append([]string(nil), list...), true
	case []any:
		out := make([]string, len(list))
		for i, item := range list {
			s, ok := item.(string)
			if !ok {
				return nil, false
			}
			out[i] = s
		}
		return out, true
	default:
		return nil, false
	}
}

func timeValue(v any) (time.Time, bool) {
	s, ok := v.(string)
	if !ok {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return time.Time{}, false
	}
	_, offset := t.Zone()
	if offset != 0 {
		return time.Time{}, false
	}
	return t.UTC(), true
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
