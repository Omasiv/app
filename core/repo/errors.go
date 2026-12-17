package repo

import (
	"errors"
	"fmt"
)

// Code is a stable, machine-readable reason for an error (ADR 0010). The Swift shells switch on
// it; the message is for logs and must not be parsed.
type Code string

const (
	// CodeAuth: the host refused the credential (401 or 403), or none was given.
	CodeAuth Code = "auth"
	// CodeRepoNotFound: the repository does not exist at the URL.
	CodeRepoNotFound Code = "repoNotFound"
	// CodeStale: a ref did not have the value the caller expected. Nothing was pushed.
	CodeStale Code = "stale"
	// CodeRejected: the server refused an update (for example, it moved between advertisement
	// and receive). Nothing in the atomic push was applied.
	CodeRejected Code = "rejected"
	// CodeNotFound: the revision or the path does not exist in the clone.
	CodeNotFound Code = "notFound"
	// CodeBlobNotLocal: the file's content was left out of the partial clone. FetchFile fetches it.
	CodeBlobNotLocal Code = "blobNotLocal"
	// CodeNetwork: a fetch or push failed for a reason not covered above.
	CodeNetwork Code = "network"
	// CodeInvalid: the caller passed something the package cannot act on.
	CodeInvalid Code = "invalid"
)

// Error is the error type returned by this package. Use errors.As to read the fields, or
// errors.Is with a sentinel (matched by Code).
type Error struct {
	Code Code
	Ref  string // ref name, when the error is about one ref
	Path string // file path, when the error is about one file
	Err  error  // underlying error, if any; never contains a credential
}

func (e *Error) Error() string {
	msg := string(e.Code)
	if e.Ref != "" {
		msg += " " + e.Ref
	}
	if e.Path != "" {
		msg += " " + e.Path
	}
	if e.Err != nil {
		msg += ": " + e.Err.Error()
	}
	return "repo: " + msg
}

func (e *Error) Unwrap() error { return e.Err }

// Is matches a sentinel by Code, so errors.Is(err, ErrBlobNotLocal) works on any wrapped error.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && t.Code == e.Code && t.Ref == "" && t.Path == "" && t.Err == nil
}

// Sentinels for errors.Is.
var (
	ErrAuth         = &Error{Code: CodeAuth}
	ErrRepoNotFound = &Error{Code: CodeRepoNotFound}
	ErrStale        = &Error{Code: CodeStale}
	ErrRejected     = &Error{Code: CodeRejected}
	ErrNotFound     = &Error{Code: CodeNotFound}
	ErrBlobNotLocal = &Error{Code: CodeBlobNotLocal}
	ErrInvalid      = &Error{Code: CodeInvalid}
)

// CodeOf returns the Code of err, or "" if err is not a *Error.
func CodeOf(err error) Code {
	var e *Error
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func newErr(code Code, err error) *Error { return &Error{Code: code, Err: err} }

func wrapf(code Code, err error, format string, args ...any) *Error {
	return &Error{Code: code, Err: fmt.Errorf(format+": %w", append(args, err)...)}
}
