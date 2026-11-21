package api

// A Bluesky post in progress: the record key chosen for an entry's post, kept
// on this device (in the same file as the fediverse's) until the entry has the
// link. A retry after a failed link commit reuses the key, and putRecord with
// a key that exists replaces the record, so it never posts twice.

func blueskyPendingID(siteID, path string) string { return "bluesky\x00" + siteID + "\x00" + path }

// blueskyPendingKey is the entry's saved record key ("" if there is none).
func (s *Service) blueskyPendingKey(siteID, path string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.fediversePending[blueskyPendingID(siteID, path)].Key
}

// setBlueskyPendingKey saves (or, with "", drops) the entry's record key.
func (s *Service) setBlueskyPendingKey(siteID, path, key string) error {
	id := blueskyPendingID(siteID, path)
	if key == "" {
		return s.setPendingID(id, nil)
	}
	return s.setPendingID(id, &fediversePending{Key: key})
}
