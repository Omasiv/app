package deploy

import "time"

// StatusNone: no build has the commit yet.
const StatusNone = "none"

// Outcome is how a publish ended, from a project's builds, newest first (ADR 0259): the status of the newest build of branch that is of
// commit, or was made after since and so has the commit in it. The zero Build with StatusNone says there is none yet. A build that was
// canceled only counts when no other does, as a host cancels one for the next.
func Outcome(builds []Build, branch, commit string, since time.Time) (Build, string) {
	var canceled *Build
	for i, b := range builds {
		if b.Branch != branch || (b.CommitHash != commit || commit == "") && !b.Created.After(since) {
			continue
		}
		switch b.Status {
		case StatusCancel:
			if canceled == nil {
				canceled = &builds[i]
			}
		case StatusFailure:
			return b, StatusFailure
		case StatusSuccess:
			// Cloudflare Pages reports each step's success.
			if b.Stage == StageDeploy || b.Stage == "" {
				return b, StatusSuccess
			}
			return b, StatusActive
		default:
			return b, StatusActive
		}
	}
	if canceled != nil {
		return *canceled, StatusCancel
	}
	return Build{}, StatusNone
}
