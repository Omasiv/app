// Package links finds the links in a site's entries and says what each one reaches: which entries link to an entry
// (backlinks) and whether each internal link resolves. It reads the publish branch only and never touches the
// network; external links are listed for a check the shell runs (ADR 0041).
package links
