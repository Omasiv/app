// Package fediverse posts to a user's existing fediverse account through its server's API
// (pressroom ADR 0054, ADR 0016 here). No server of ours is involved: the user signs in to their
// own instance, and the app posts and reads as them.
//
// Provider is the interface; the Mastodon API covers Mastodon, Pleroma, Akkoma, GoToSocial and
// Pixelfed. Misskey and its forks would be a second implementation.
//
// The sign-in protocol is here (PKCE, app registration, the code exchange). The loopback listener
// that receives the redirect is not: it belongs to the shell, which knows how its OS receives one.
package fediverse
