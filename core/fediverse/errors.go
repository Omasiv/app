package fediverse

import "errors"

// errString is a plain message as an error value.
type errString string

func (e errString) Error() string { return string(e) }

var (
	errSignIn  = errors.New("the fediverse server refused the sign-in")
	errNoLikes = errors.New("this fediverse account can't like posts yet: sign in to it again to allow it")
	errNoMedia = errors.New("this fediverse account can't upload images yet: sign in to it again to allow it, or post without images")
)
