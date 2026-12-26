package frontmatter

import (
	"bytes"
	"regexp"
	"sort"

	"gopkg.in/yaml.v3"
)

// bareDate finds a date that is written without quotes as a value.
var bareDate = regexp.MustCompile(`(?m)(?:[:=\[,]|^\s*-)\s*\d{4}-\d\d-\d\d`)

// yamlDateAsWritten reports whether s is a date to write without quotes, as the old lines of the value have theirs. The
// editor sends dates as text, and quoting one would change its type.
func yamlDateAsWritten(s string, old []byte) bool {
	var doc yaml.Node
	return bareDate.Match(old) && yaml.Unmarshal([]byte(s), &doc) == nil && len(doc.Content) == 1 &&
		doc.Content[0].Kind == yaml.ScalarNode && doc.Content[0].ShortTag() == "!!timestamp" && doc.Content[0].Value == s
}

// keysAsWritten returns m's keys in the order the old lines of the value first write them, then the new ones sorted. The
// editor sends a mapping with no order, and a rewrite must not shuffle a file's keys. A key found in the wrong place only
// changes the order, never a value.
func keysAsWritten(m map[string]any, old []byte) []string {
	keys := make([]string, 0, len(m))
	place := make(map[string]int, len(m))
	for k := range m {
		keys = append(keys, k)
		place[k] = keyPlace(old, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := place[keys[i]], place[keys[j]]
		if a != b {
			return a < b
		}
		return keys[i] < keys[j]
	})
	return keys
}

// keyPlace is where old first has key before a ":" or a "=", or past its end when it does not.
func keyPlace(old []byte, key string) int {
	for from := 0; key != ""; {
		i := bytes.Index(old[from:], []byte(key))
		if i < 0 {
			break
		}
		at := from + i
		rest := bytes.TrimLeft(old[at+len(key):], "\"' \t")
		if (at == 0 || !isKeyByte(old[at-1])) && len(rest) > 0 && (rest[0] == ':' || rest[0] == '=') {
			return at
		}
		from = at + len(key)
	}
	return len(old)
}

func isKeyByte(b byte) bool {
	return b == '_' || b == '-' || b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' || b >= 0x80
}
