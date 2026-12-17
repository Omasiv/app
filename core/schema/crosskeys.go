package schema

import "fmt"

// CrossKeys are the frontmatter keys the app owns for the links from an entry to what was made from it, by feature
// ("atproto", "bluesky", "fediverse", "micropub", "devto"). Two features must not share a key.
func (s Schema) CrossKeys() map[string]string {
	out := map[string]string{}
	if s.Atproto != nil && s.Atproto.Key != "" {
		out["atproto"] = s.Atproto.Key
	}
	if s.Bluesky != nil && s.Bluesky.Key != "" {
		out["bluesky"] = s.Bluesky.Key
	}
	if s.Fediverse != nil && s.Fediverse.Key != "" {
		out["fediverse"] = s.Fediverse.Key
	}
	if s.Micropub != nil && s.Micropub.Key != "" {
		out["micropub"] = s.Micropub.Key
	}
	if s.Devto != nil && s.Devto.Key != "" {
		out["devto"] = s.Devto.Key
	}
	return out
}

// KeyOwner is the feature (other than except) that already uses key, or "".
func (s Schema) KeyOwner(key, except string) string {
	for owner, k := range s.CrossKeys() {
		if owner != except && k == key {
			return owner
		}
	}
	return ""
}

// keyOrder is the order features claim their keys in: a key already claimed by an earlier feature refuses the
// later one, so the outcome does not depend on the order the files were read in.
var keyOrder = []string{"atproto", "fediverse", "bluesky", "micropub", "devto"}

// checkKeys drops a feature whose key is reserved for cross-post skips or is already claimed by an earlier
// feature. The feature's section is set to nil and its *Error says why, as for an invalid file.
func (s *Schema) checkKeys() {
	keys := s.CrossKeys()
	seen := map[string]string{}
	for _, f := range keyOrder {
		k, ok := keys[f]
		if !ok {
			continue
		}
		switch other, dup := seen[k]; {
		case k == CrosspostKey:
			s.drop(f, fmt.Sprintf("key %q is reserved for cross-post skips", k))
		case dup:
			s.drop(f, fmt.Sprintf("key %q is already the %s key", k, other))
		default:
			seen[k] = f
		}
	}
}

// drop removes a feature's section, recording why.
func (s *Schema) drop(feature, why string) {
	why = fmt.Sprintf("invalid config: %s", why)
	switch feature {
	case "atproto":
		s.Atproto, s.AtprotoError = nil, why
	case "fediverse":
		s.Fediverse, s.FediverseError = nil, why
	case "bluesky":
		s.Bluesky, s.BlueskyError = nil, why
	case "micropub":
		s.Micropub, s.MicropubError = nil, why
	case "devto":
		s.Devto, s.DevtoError = nil, why
	}
}
