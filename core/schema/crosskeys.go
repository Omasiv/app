package schema

// CrossKeys are the frontmatter keys the app owns for the links from an entry
// to what was made from it, by feature ("atproto", "bluesky", "fediverse", and
// later destinations). Two features must not share a key.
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
