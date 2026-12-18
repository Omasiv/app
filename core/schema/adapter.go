package schema

import (
	"fmt"
	"io/fs"
)

// Adapter knows one site generator's conventions.
type Adapter interface {
	Name() string // "hugo"; recorded as Schema.Generator
	// Detect reports whether the site is built with this generator.
	Detect(site fs.FS) bool
	// Collections proposes the site's collections. It may use ScanCollections
	// and SampleFields, a config file of the generator, or both.
	Collections(site fs.FS) (collections []Collection, warnings []string, err error)
}

// Adapters returns the built-in adapters in detection order. Zola comes
// before Hugo because both use config.toml and Zola's check is the narrower
// one. The generic adapter is last and always detects.
func Adapters() []Adapter {
	return []Adapter{
		astroAdapter{},
		eleventyAdapter{},
		jekyllAdapter{},
		zolaAdapter{},
		hugoAdapter{},
		Generic(),
	}
}

// Generic returns the adapter for sites whose generator is not recognised. It
// looks in the folders static sites commonly keep content in.
func Generic() Adapter { return genericAdapter{} }

type genericAdapter struct{}

func (genericAdapter) Name() string      { return "generic" }
func (genericAdapter) Detect(fs.FS) bool { return true }
func (genericAdapter) Collections(site fs.FS) ([]Collection, []string, error) {
	return ScanCollections(
		site,
		ScanOptions{Roots: []string{"content", "_posts", "src/content", "posts", "blog", "docs"}},
	)
}

// Infer proposes a schema for a site that has no config file, using the
// built-in adapters.
func Infer(site fs.FS) (Schema, error) { return InferWith(site, Adapters()) }

// InferWith proposes a schema using the first adapter that detects the site.
// If that adapter finds no collections, or none detects, the generic adapter
// answers.
func InferWith(site fs.FS, adapters []Adapter) (Schema, error) {
	s := Schema{Source: SourceInferred}
	for _, a := range adapters {
		if !a.Detect(site) {
			continue
		}
		if err := s.propose(site, a); err != nil {
			return Schema{}, err
		}
		break
	}
	if len(s.Collections) == 0 && s.Generator != Generic().Name() {
		if err := s.propose(site, Generic()); err != nil {
			return Schema{}, err
		}
	}
	if s.Files == nil {
		s.Files = []File{}
	}
	s.finishFiles(site)
	s.finishURLs()
	if err := s.Validate(); err != nil {
		// There is no config file here, so this is not an ErrConfig.
		return Schema{}, fmt.Errorf("%w: %s adapter: %v", ErrInfer, s.Generator, err)
	}
	return s, nil
}

// propose fills the schema from one adapter, keeping earlier warnings.
func (s *Schema) propose(site fs.FS, a Adapter) error {
	collections, warnings, err := a.Collections(site)
	if err != nil {
		return fmt.Errorf("schema: %s adapter: %w", a.Name(), err)
	}
	s.Generator = a.Name()
	if fp, ok := a.(fileProposer); ok {
		s.Files = fp.Files(site)
	}
	s.Warnings = append(s.Warnings, warnings...)
	s.Collections = make([]Collection, len(collections))
	for i, c := range collections {
		finishCollection(&c)
		s.Collections[i] = c
	}
	return nil
}

// DetectGenerator names the generator the first adapter that detects the site: "astro", "hugo" and so on, or
// "generic" when none does.
func DetectGenerator(site fs.FS) string {
	for _, a := range Adapters() {
		if a.Detect(site) {
			return a.Name()
		}
	}
	return Generic().Name()
}
