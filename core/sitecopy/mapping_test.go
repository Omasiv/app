package sitecopy

import (
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

func TestMappingsPreserveFalseZeroEmpty(t *testing.T) {
	schemaFields := []schema.Field{
		{Name: "published", Type: schema.Boolean},
		{Name: "rank", Type: schema.Number},
		{Name: "tags", Type: schema.List, Of: schema.String},
	}
	source := map[string]any{"published": false, "rank": 0, "tags": []any{}}
	mappings := []Mapping{
		{[]string{"published"}, []string{"published"}},
		{[]string{"rank"}, []string{"rank"}},
		{[]string{"tags"}, []string{"tags"}},
	}
	got, diagnostics := MapFields(source, schemaFields, mappings, nil, nil)
	if len(diagnostics) != 0 {
		t.Fatalf("MapFields diagnostics = %+v, want none", diagnostics)
	}
	if got["published"] != false || got["rank"] != 0 {
		t.Errorf("MapFields values = %#v, want false and zero preserved", got)
	}
	if items, ok := got["tags"].([]any); !ok || len(items) != 0 {
		t.Errorf("MapFields tags = %#v, want empty list", got["tags"])
	}
}

func TestMappingsRejectInvalidSelectAndReference(t *testing.T) {
	destination := []schema.Field{
		{Name: "kind", Type: schema.Select, Options: []string{"one"}},
		{Name: "related", Type: schema.Relation},
		{Name: "refs", Type: schema.List, Of: schema.Ref},
	}
	source := map[string]any{"kind": "two", "related": "posts/x.md", "refs": []any{"x"}}
	mappings := []Mapping{
		{[]string{"kind"}, []string{"kind"}},
		{[]string{"related"}, []string{"related"}},
		{[]string{"refs"}, []string{"refs"}},
	}
	_, diagnostics := MapFields(source, destination, mappings, nil, nil)
	if len(diagnostics) != 3 {
		t.Fatalf("MapFields diagnostics = %+v, want 3 blockers", diagnostics)
	}
	for _, d := range diagnostics {
		if d.Severity != "blocker" {
			t.Errorf("diagnostic severity = %q, want blocker", d.Severity)
		}
	}
}

func TestMappingsNestedPaths(t *testing.T) {
	fields := []schema.Field{
		{
			Name: "seo",
			Type: schema.Object,
			Fields: []schema.Field{
				{Name: "title", Type: schema.String},
				{Name: "rank", Type: schema.Number},
			},
		},
	}
	source := map[string]any{"seo": map[string]any{"title": "Hello", "rank": 0}}
	got, diagnostics := MapFields(
		source,
		fields,
		[]Mapping{
			{[]string{"seo", "title"}, []string{"seo", "title"}},
			{[]string{"seo", "rank"}, []string{"seo", "rank"}},
		},
		nil,
		nil,
	)
	if len(diagnostics) != 0 {
		t.Fatalf("MapFields diagnostics = %+v, want none", diagnostics)
	}
	seo := got["seo"].(map[string]any)
	if seo["title"] != "Hello" || seo["rank"] != 0 {
		t.Errorf("MapFields nested = %#v, want nested values", got)
	}
}

func TestMappingsRejectDuplicateDestinations(t *testing.T) {
	destination := []schema.Field{{Name: "title", Type: schema.String}}
	_, diagnostics := MapFields(
		map[string]any{"a": "a", "b": "b"},
		destination,
		[]Mapping{{[]string{"a"}, []string{"title"}}, {[]string{"b"}, []string{"title"}}},
		nil,
		nil,
	)
	if len(diagnostics) != 1 || diagnostics[0].Code != "duplicateDestination" {
		t.Fatalf("MapFields diagnostics = %+v, want duplicate destination blocker", diagnostics)
	}
}

func TestMappingsDropDeliveryMetadata(t *testing.T) {
	destination := []schema.Field{
		{Name: "title", Type: schema.String},
		{Name: "custom_delivery", Type: schema.String},
		{Name: "bluesky", Type: schema.String},
		{
			Name:   "notifications",
			Type:   schema.Object,
			Fields: []schema.Field{{Name: "email_delivery", Type: schema.String}},
		},
	}
	source := map[string]any{
		"title":           "Hello",
		"custom_delivery": "record",
		"bluesky":         "at://record",
		"notifications":   map[string]any{"email_delivery": "user-authored content"},
	}
	got, _ := MapFieldsWithReserved(
		source,
		destination,
		[]Mapping{
			{[]string{"title"}, []string{"title"}},
			{[]string{"custom_delivery"}, []string{"custom_delivery"}},
			{[]string{"bluesky"}, []string{"bluesky"}},
			{
				[]string{"notifications", "email_delivery"},
				[]string{"notifications", "email_delivery"},
			},
		},
		map[string]any{"custom_delivery": "override", "bluesky": "override"},
		nil,
		[][]string{{"custom_delivery"}, {"bluesky"}},
	)
	if _, ok := got["bluesky"]; ok {
		t.Errorf("MapFieldsWithReserved output = %#v, delivery metadata survived", got)
	}
	if _, ok := got["custom_delivery"]; ok {
		t.Errorf("MapFieldsWithReserved output = %#v, reserved field survived", got)
	}
	if got["title"] != "Hello" {
		t.Errorf("MapFieldsWithReserved title = %#v, want Hello", got["title"])
	}
	notifications := got["notifications"].(map[string]any)
	if notifications["email_delivery"] != "user-authored content" {
		t.Errorf(
			"MapFieldsWithReserved notifications = %#v, ordinary nested content was dropped",
			notifications,
		)
	}
}

func TestSuggestMappingsFiltersConfiguredDeliveryKeys(t *testing.T) {
	fields := []schema.Field{
		{Name: "release_record", Type: schema.String},
		{Name: "title", Type: schema.String},
	}
	got := SuggestMappingsWithReserved(
		fields,
		fields,
		map[string]any{"release_record": "provider id", "title": "Hello"},
		[][]string{{"release_record"}},
	)
	if len(got) != 1 || pathString(got[0].DestinationPath) != "title" {
		t.Errorf("SuggestMappingsWithReserved() = %+v, want title only", got)
	}
}

func TestCopyStorageIdentity(t *testing.T) {
	tests := []struct {
		name string
		a, b StorageLocation
		want bool
	}{
		{
			"same bucket prefixes omitted",
			StorageLocation{"HTTPS://Example.test/", "bucket"},
			StorageLocation{"https://example.test", "bucket"},
			true,
		},
		{
			"case-sensitive bucket",
			StorageLocation{"https://example.test", "Bucket"},
			StorageLocation{"https://example.test", "bucket"},
			false,
		},
		{
			"different bucket",
			StorageLocation{"https://example.test", "one"},
			StorageLocation{"https://example.test", "two"},
			false,
		},
		{"unknown endpoint", StorageLocation{"", "same"}, StorageLocation{"", "same"}, false},
		{
			"different endpoint path",
			StorageLocation{"https://example.test/a", "same"},
			StorageLocation{"https://example.test/b", "same"},
			false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SameStorage(tt.a, tt.b); got != tt.want {
				t.Errorf("SameStorage(%+v, %+v) = %v, want %v", tt.a, tt.b, got, tt.want)
			}
		})
	}
}
