package api

// notifyOutbox tells the app that a site's Outbox may have changed. Callers hold outboxMu, as
// OnOutboxChanged requires.
func (s *Service) notifyOutbox(siteID string) {
	if s.onOutboxChanged != nil {
		s.onOutboxChanged(siteID)
	}
}
