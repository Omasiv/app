// Package fediverse talks to a user's existing fediverse account through
// its server's API (ADR 0054). No server of ours is involved: the app signs
// in to the user's own instance and posts and reads as them.
//
// Provider is the interface; the Mastodon-API implementation covers
// Mastodon, Pleroma, Akkoma, GoToSocial and Pixelfed. Misskey and its forks
// would be a second implementation.
package fediverse
