// Package testgit hosts an in-process smart-HTTP git server (git http-backend behind
// net/http/cgi on a loopback httptest server) so gitsync scenarios run as ordinary
// go tests with no network. Test-only: it shells out to the git CLI, which is fine
// here but must never be imported by non-test code in core.
package testgit
