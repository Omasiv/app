package schema

// CrosspostKey is the frontmatter key the app owns for per-entry cross-post
// skips: `crosspost: {bluesky: false}` keeps the entry from being posted
// automatically to that destination (ADR 0056). It is not configurable, and
// no service's link key may take it.
const CrosspostKey = "crosspost"

// CrosspostSkips reads an entry's skips: the destinations set to false.
func CrosspostSkips(fields map[string]any) map[string]bool {
	out := map[string]bool{}
	m, ok := fields[CrosspostKey].(map[string]any)
	if !ok {
		return out
	}
	for dest, v := range m {
		if b, ok := v.(bool); ok && !b {
			out[dest] = true
		}
	}
	return out
}
