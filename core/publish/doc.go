// Package publish publishes a draft to the site's publish branch and, for entries that publish to atproto,
// writes their document records (ADR 0025). The record's link (its URI) is written into the entry's file in
// the publish commit, so the link is never ahead of the branch, and a record that failed to write is written
// again later from that link: the file is the state, and nothing else is stored.
package publish
