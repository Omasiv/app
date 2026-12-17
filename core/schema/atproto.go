package schema

import (
	"fmt"
	"io/fs"

	"github.com/Omasiv/app/core/standardsite"
)

// loadAtproto reads the site's atproto settings through standardsite, which owns the file, and checks them
// against the site's collections. A site with no settings file has atproto off.
func loadAtproto(site fs.FS, s *Schema) error {
	st, found, err := standardsite.LoadSettings(site)
	if err != nil {
		return fmt.Errorf("%s: %w: %w", standardsite.SettingsFile, ErrConfig, err)
	}
	if !found {
		return nil
	}
	names := make([]string, 0, len(s.Collections))
	for _, c := range s.Collections {
		names = append(names, c.Name)
	}
	if err := st.Validate(names); err != nil {
		return fmt.Errorf("%s: %w: %w", standardsite.SettingsFile, ErrConfig, err)
	}
	s.Atproto = &st
	return nil
}
