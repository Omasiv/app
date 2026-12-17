package schema

import (
	"testing/fstest"
)

// yamlFile is a site file with a YAML frontmatter block and a one-line body.
func yamlFile(block string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte("---\n" + block + "\n---\nbody\n")}
}

// field returns the named field, or the zero Field.
func field(fields []Field, name string) Field {
	for _, f := range fields {
		if f.Name == name {
			return f
		}
	}
	return Field{}
}
