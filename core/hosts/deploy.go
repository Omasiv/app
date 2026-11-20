package hosts

import "time"

// Types every deploy host (Cloudflare, later others) reports in, so the app treats them alike (ADR 0052).

// DeployBuild is one build or deployment of a hosting project.
type DeployBuild struct {
	ID, ShortID, Environment, URL string
	Created                       time.Time
	Trigger                       string // what started it, as the host says (the app's adapter turns it into push, upload or hook)
	Branch, CommitHash, Message   string
	Stage                         string // the step it is at, in words: queue, start-up, clone, build, deploy
	Status                        string // that step's state: active, success, failure, canceled
	Skipped                       bool
}

// DeployLogLine is one line of a build log.
type DeployLogLine struct {
	Line string
	Time time.Time
}
