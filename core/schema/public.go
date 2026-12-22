package schema

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"gopkg.in/yaml.v3"
)

// PublicRoot is the Public value of a site served from its repository's root.
const PublicRoot = "."

// GuessPublic is the folder a site serves from its root, when omasiv.yml does not say (ADR 0211): static/, then
// public/, otherwise the root.
func GuessPublic(site fs.FS) string {
	for _, root := range []string{"static", "public"} {
		if st, err := fs.Stat(site, root); err == nil && st.IsDir() {
			return root
		}
	}
	return PublicRoot
}

// PublicPath is where a file at the site's address rel (no leading slash) is kept in the repository.
func PublicPath(public, rel string) string {
	return path.Join(public, strings.TrimPrefix(rel, "/"))
}

// checkPublic refuses a folder outside the site.
func checkPublic(p string) error {
	if p == PublicRoot {
		return nil
	}
	if strings.HasPrefix(p, "/") || !fs.ValidPath(p) || path.Clean(p) != p {
		return fmt.Errorf("%w: public: %q must be a folder inside the site, like static", ErrConfig, p)
	}
	return nil
}

// omasivPublic reads omasiv.yml's public key; "" when it has none.
func omasivPublic(root *yaml.Node) (string, error) {
	p, err := str(root, "public")
	if err != nil || p == "" {
		return "", err
	}
	if err := checkPublic(p); err != nil {
		return "", err
	}
	return p, nil
}

// WritePublic sets omasiv.yml's public key to public, or removes it when public is "" (the site then follows the
// guess). Every other line stays byte-identical. A site without omasiv.yml (existing nil) gets one with its
// collections, as WriteMedia does.
func WritePublic(existing []byte, collections []Collection, public string) ([]byte, error) {
	if public != "" {
		if err := checkPublic(public); err != nil {
			return nil, err
		}
	}
	if existing == nil {
		if public == "" {
			return nil, errors.New("schema: no omasiv.yml to remove the public folder from")
		}
		var err error
		if existing, err = WriteOmasiv(nil, collections, nil); err != nil {
			return nil, err
		}
	} else if old, err := ParseOmasiv(existing); err == nil && old.Public == public {
		return existing, nil
	}
	var block []byte
	if public != "" {
		m := &yaml.Node{Kind: yaml.MappingNode}
		pair(m, "public", scalar(public))
		var err error
		if block, err = encodeNode(m); err != nil {
			return nil, err
		}
	}
	out, err := spliceKey(existing, "public", block)
	if err != nil {
		return nil, err
	}
	got, err := ParseOmasiv(out)
	if err != nil {
		return nil, fmt.Errorf("schema: the written config does not read back: %w", err)
	}
	if got.Public != public {
		return nil, fmt.Errorf("schema: the written public folder reads back as %q", got.Public)
	}
	return out, nil
}
