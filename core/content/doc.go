// Package content lists, reads and summarises a site's entries (Markdown with frontmatter, in the
// collections the schema names). It works on an fs.FS, so the same code reads the published branch
// (repo.FS), a draft, or a plain folder in tests. Drafts, saves, deletes and publishing are the next
// slice, on top of core/site (ADR 0023).
package content
