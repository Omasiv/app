package atproto

import (
	"fmt"
	"net/url"
)

// validateHTTPSEndpoint accepts an https URL with a host and no userinfo or fragment.
func validateHTTPSEndpoint(value string) error {
	parsed, err := url.Parse(value)
	if err != nil {
		return fmt.Errorf("parse URL: %w", err)
	}
	switch {
	case parsed.Scheme != "https":
		return fmt.Errorf("must use HTTPS")
	case parsed.Host == "":
		return fmt.Errorf("host is required")
	case parsed.User != nil:
		return fmt.Errorf("userinfo is not allowed")
	case parsed.Fragment != "":
		return fmt.Errorf("fragment is not allowed")
	}
	return nil
}
