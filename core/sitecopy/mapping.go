package sitecopy

import (
	"reflect"
	"sort"
	"strings"

	"github.com/webxsid/pressroom/core/schema"
)

// SuggestMappings suggests exact-name, type-compatible mappings. It never
// guesses relation/ref targets or raw values.
func SuggestMappings(
	sourceFields, destinationFields []schema.Field,
	values map[string]any,
) []Mapping {
	return SuggestMappingsWithReserved(sourceFields, destinationFields, values, nil)
}

// SuggestMappingsWithReserved also filters schema-configured application-owned
// delivery keys. Callers should pass source and destination CrossKeys paths.
func SuggestMappingsWithReserved(
	sourceFields, destinationFields []schema.Field,
	values map[string]any,
	reserved [][]string,
) []Mapping {
	var out []Mapping
	var walk func([]schema.Field, []schema.Field, []string)
	walk = func(src, dst []schema.Field, prefix []string) {
		for _, sf := range src {
			if excludedPath(appendPath(prefix, sf.Name)) ||
				reservedPath(appendPath(prefix, sf.Name), reserved) {
				continue
			}
			for _, df := range dst {
				if sf.Name != df.Name || excludedPath(appendPath(prefix, df.Name)) ||
					reservedPath(appendPath(prefix, df.Name), reserved) {
					continue
				}
				sp, dp := appendPath(prefix, sf.Name), appendPath(prefix, df.Name)
				if sf.Type == schema.Object && df.Type == schema.Object {
					walk(sf.Fields, df.Fields, sp)
					continue
				}
				value, ok := valueAt(values, sp)
				if compatible(sf, df, value, ok) {
					out = append(out, Mapping{SourcePath: sp, DestinationPath: dp})
				}
			}
		}
	}
	walk(sourceFields, destinationFields, nil)
	sort.Slice(
		out,
		func(i, j int) bool { return pathString(out[i].DestinationPath) < pathString(out[j].DestinationPath) },
	)
	return out
}

// MapFields transfers reviewed values into a new destination-shaped map.
// Values are deeply copied; invalid or ambiguous mappings are omitted and
// reported as blockers.
func MapFields(
	source map[string]any,
	destination []schema.Field,
	mappings []Mapping,
	overrides map[string]any,
	omitted [][]string,
) (map[string]any, []Diagnostic) {
	return MapFieldsWithReserved(source, destination, mappings, overrides, omitted, nil)
}

// MapFieldsWithReserved also excludes schema-configured application-owned
// delivery keys. Callers should pass schema.Schema.CrossKeys() values here.
func MapFieldsWithReserved(
	source map[string]any,
	destination []schema.Field,
	mappings []Mapping,
	overrides map[string]any,
	omitted [][]string,
	reserved [][]string,
) (map[string]any, []Diagnostic) {
	out := map[string]any{}
	var diagnostics []Diagnostic
	used := map[string]bool{}
	omit := map[string]bool{}
	for _, p := range omitted {
		omit[pathString(p)] = true
	}
	for _, m := range mappings {
		dp := pathString(m.DestinationPath)
		if len(m.SourcePath) == 0 || len(m.DestinationPath) == 0 {
			diagnostics = append(
				diagnostics,
				diagnostic(
					"invalid-path",
					"blocker",
					"invalidMapping",
					"field mapping path is empty",
					m.DestinationPath,
				),
			)
			continue
		}
		if excludedPath(m.SourcePath) || excludedPath(m.DestinationPath) ||
			reservedPath(m.SourcePath, reserved) ||
			reservedPath(m.DestinationPath, reserved) {
			continue
		}
		if used[dp] {
			diagnostics = append(
				diagnostics,
				diagnostic(
					"duplicate-"+dp,
					"blocker",
					"duplicateDestination",
					"more than one source field maps to this destination field",
					m.DestinationPath,
				),
			)
			continue
		}
		used[dp] = true
		if omit[dp] {
			continue
		}
		value, ok := valueAt(source, m.SourcePath)
		if !ok {
			continue
		}
		field, ok := fieldAt(destination, m.DestinationPath)
		if !ok {
			diagnostics = append(
				diagnostics,
				diagnostic(
					"unknown-"+dp,
					"blocker",
					"unknownDestinationField",
					"destination field does not exist",
					m.DestinationPath,
				),
			)
			continue
		}
		if excludedPath(m.DestinationPath) || reservedPath(m.DestinationPath, reserved) {
			continue
		}
		if field.Type == schema.Relation || field.Type == schema.Ref ||
			field.Type == schema.List && (field.Of == schema.Relation || field.Of == schema.Ref) {
			diagnostics = append(
				diagnostics,
				diagnostic(
					"unresolved-"+dp,
					"blocker",
					"unresolvedReference",
					"relation and data reference values must be reviewed against the destination",
					m.DestinationPath,
				),
			)
			continue
		}
		if field.Type == schema.Raw {
			diagnostics = append(
				diagnostics,
				diagnostic(
					"raw-"+dp,
					"blocker",
					"rawValueReview",
					"raw values require explicit review",
					m.DestinationPath,
				),
			)
			continue
		}
		if problem := validateValue(field, value); problem != "" {
			diagnostics = append(
				diagnostics,
				diagnostic(
					"invalid-"+dp,
					"blocker",
					"incompatibleValue",
					problem,
					m.DestinationPath,
				),
			)
			continue
		}
		setPath(out, m.DestinationPath, cloneValue(value))
	}
	// Overrides are explicit values, keyed by a dotted destination path (or a
	// top-level key). They still cannot populate app-owned delivery metadata.
	keys := make([]string, 0, len(overrides))
	for key := range overrides {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		path := strings.Split(key, ".")
		if excludedPath(path) || reservedPath(path, reserved) || omit[pathString(path)] {
			continue
		}
		field, ok := fieldAt(destination, path)
		if !ok {
			diagnostics = append(
				diagnostics,
				diagnostic(
					"override-unknown-"+key,
					"blocker",
					"unknownDestinationField",
					"destination field does not exist",
					path,
				),
			)
			continue
		}
		if field.Type == schema.Relation || field.Type == schema.Ref ||
			field.Type == schema.List && (field.Of == schema.Relation || field.Of == schema.Ref) {
			diagnostics = append(
				diagnostics,
				diagnostic(
					"override-reference-"+key,
					"blocker",
					"unresolvedReference",
					"relation and data reference values must be reviewed against the destination",
					path,
				),
			)
			continue
		}
		if field.Type == schema.Raw {
			diagnostics = append(
				diagnostics,
				diagnostic(
					"override-raw-"+key,
					"blocker",
					"rawValueReview",
					"raw values require explicit review",
					path,
				),
			)
			continue
		}
		if problem := validateValue(field, overrides[key]); problem != "" {
			diagnostics = append(
				diagnostics,
				diagnostic("override-invalid-"+key, "blocker", "incompatibleValue", problem, path),
			)
			continue
		}
		setPath(out, path, cloneValue(overrides[key]))
	}
	return out, diagnostics
}

func compatible(src, dst schema.Field, value any, hasValue bool) bool {
	if src.Type == schema.Relation || src.Type == schema.Ref || dst.Type == schema.Relation ||
		dst.Type == schema.Ref ||
		src.Type == schema.Raw ||
		dst.Type == schema.Raw {
		return false
	}
	if src.Type == schema.List && (src.Of == schema.Relation || src.Of == schema.Ref) ||
		dst.Type == schema.List && (dst.Of == schema.Relation || dst.Of == schema.Ref) {
		return false
	}
	if src.Type == schema.Object || dst.Type == schema.Object {
		return src.Type == dst.Type
	}
	if src.Type == schema.List || dst.Type == schema.List {
		if src.Type != dst.Type || src.Of != dst.Of {
			return false
		}
		if hasValue {
			return validateValue(dst, value) == ""
		}
		return true
	}
	if src.Type == dst.Type ||
		(src.Type == schema.String || src.Type == schema.Text) &&
			(dst.Type == schema.String || dst.Type == schema.Text) {
		if dst.Type == schema.Select && hasValue {
			return selectValid(dst.Options, value)
		}
		return !hasValue || validateValue(dst, value) == ""
	}
	return false
}

func validateValue(field schema.Field, value any) string {
	switch field.Type {
	case schema.String,
		schema.Text,
		schema.Markdown,
		schema.Image,
		schema.Date,
		schema.DateTime,
		schema.Select:
		if _, ok := value.(string); !ok {
			return "value must be text"
		}
		if field.Type == schema.Select && !selectValid(field.Options, value) {
			return "value is not an available destination option"
		}
	case schema.Boolean:
		if _, ok := value.(bool); !ok {
			return "value must be boolean"
		}
	case schema.Number:
		if !isNumber(value) {
			return "value must be numeric"
		}
	case schema.List:
		items, ok := sequence(value)
		if !ok {
			return "value must be a list"
		}
		for _, item := range items {
			if validateValue(
				schema.Field{Type: field.Of, Options: field.Options, Fields: field.Fields},
				item,
			) != "" {
				return "list contains an incompatible value"
			}
		}
	case schema.Object:
		m, ok := stringMap(value)
		if !ok {
			return "value must be an object"
		}
		for _, child := range field.Fields {
			if v, exists := m[child.Name]; exists && validateValue(child, v) != "" {
				return "object contains an incompatible value"
			}
		}
		for key := range m {
			found := false
			for _, child := range field.Fields {
				if child.Name == key {
					found = true
					break
				}
			}
			if !found {
				return "object contains an unknown value"
			}
		}
	default:
		return "value type requires explicit review"
	}
	return ""
}

func selectValid(options []string, value any) bool {
	s, ok := value.(string)
	if !ok {
		return false
	}
	for _, option := range options {
		if s == option {
			return true
		}
	}
	return false
}

func isNumber(v any) bool {
	switch v.(type) {
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return true
	}
	return false
}

func sequence(v any) ([]any, bool) {
	if x, ok := v.([]any); ok {
		return x, true
	}
	rv := reflect.ValueOf(v)
	if rv.IsValid() && (rv.Kind() == reflect.Slice || rv.Kind() == reflect.Array) {
		out := make([]any, rv.Len())
		for i := 0; i < rv.Len(); i++ {
			out[i] = rv.Index(i).Interface()
		}
		return out, true
	}
	return nil, false
}

func stringMap(v any) (map[string]any, bool) {
	if x, ok := v.(map[string]any); ok {
		return x, true
	}
	rv := reflect.ValueOf(v)
	if rv.IsValid() && rv.Kind() == reflect.Map && rv.Type().Key().Kind() == reflect.String {
		out := make(map[string]any, rv.Len())
		iter := rv.MapRange()
		for iter.Next() {
			out[iter.Key().String()] = iter.Value().Interface()
		}
		return out, true
	}
	return nil, false
}

func cloneValue(v any) any {
	if m, ok := stringMap(v); ok {
		out := make(map[string]any, len(m))
		for k, value := range m {
			out[k] = cloneValue(value)
		}
		return out
	}
	if items, ok := sequence(v); ok {
		out := make([]any, len(items))
		for i, item := range items {
			out[i] = cloneValue(item)
		}
		return out
	}
	return v
}

func valueAt(m map[string]any, path []string) (any, bool) {
	var current any = m
	for _, key := range path {
		values, ok := stringMap(current)
		if !ok {
			return nil, false
		}
		current, ok = values[key]
		if !ok {
			return nil, false
		}
	}
	return current, true
}

func setPath(m map[string]any, path []string, value any) {
	current := m
	for _, key := range path[:len(path)-1] {
		next, ok := stringMap(current[key])
		if !ok {
			next = map[string]any{}
			current[key] = next
		}
		current = next
	}
	current[path[len(path)-1]] = value
}

func fieldAt(fields []schema.Field, path []string) (schema.Field, bool) {
	for i, name := range path {
		found := false
		for _, field := range fields {
			if field.Name == name {
				if i == len(path)-1 {
					return field, true
				}
				fields, found = field.Fields, true
				break
			}
		}
		if !found {
			return schema.Field{}, false
		}
	}
	return schema.Field{}, false
}

func appendPath(path []string, name string) []string {
	out := append([]string(nil), path...)
	return append(out, name)
}
func pathString(path []string) string { return strings.Join(path, ".") }
func excludedPath(path []string) bool {
	for _, p := range path {
		if excludedName(p) {
			return true
		}
	}
	return false
}

func excludedName(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	if n == "atproto" || n == "bluesky" || n == "fediverse" || n == "micropub" || n == "devto" ||
		n == "outbox" ||
		n == "crosspost" ||
		n == "draftbranch" ||
		n == "draft_branch" {
		return true
	}
	return strings.HasSuffix(n, "_crosspost") || strings.HasSuffix(n, "_outbox") ||
		strings.HasSuffix(n, "_delivery") ||
		strings.HasSuffix(n, "_post_record")
}

func diagnostic(id, severity, code, message string, path []string) Diagnostic {
	return Diagnostic{
		ID:        id,
		Severity:  severity,
		Code:      code,
		Message:   message,
		FieldPath: append([]string(nil), path...),
	}
}

func reservedPath(path []string, reserved [][]string) bool {
	for _, p := range reserved {
		if pathString(path) == pathString(p) {
			return true
		}
	}
	return false
}
