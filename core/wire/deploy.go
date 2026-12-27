package wire

// DeployStatus is Value for DeployStatus: the newest build of one project on one deploy host (ADR 0103). Stage is one
// of "queue", "build" or "deploy". Status is one of "active", "success", "failure" or "canceled". Known is false when
// the host has no build of the publish branch yet.
type DeployStatus struct {
	Host          string `json:"host"`
	Known         bool   `json:"known"`
	BuildID       string `json:"buildId"`
	Stage         string `json:"stage"`
	Status        string `json:"status"`
	Branch        string `json:"branch"`
	CommitHash    string `json:"commitHash"`
	CommitMessage string `json:"commitMessage"`
	CreatedAt     string `json:"createdAt"`
	URL           string `json:"url"`
	Message       string `json:"message"`
}

// DeployAccount is one account a deploy host's token reads (ADR 0126). DeployAccounts returns a list of them.
type DeployAccount struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// DeployProject is one project a site can deploy to (ADR 0126). ID is what DeployStatus takes. Account is the name of the
// account it belongs to, or "". Kind is "worker" for a Cloudflare Worker, or "".
type DeployProject struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Account string `json:"account"`
	Kind    string `json:"kind"`
}

// DeployBuild is one build of a deploy project, from DeployBuilds, newest first (ADR 0191). Created is RFC 3339, or "".
type DeployBuild struct {
	ID         string `json:"id"`
	Created    string `json:"created"`
	Trigger    string `json:"trigger"`
	Branch     string `json:"branch"`
	CommitHash string `json:"commitHash"`
	Message    string `json:"message"`
	Stage      string `json:"stage"`
	Status     string `json:"status"`
	URL        string `json:"url"`
}

// DeployOutcome is how a publish ended (ADR 0259). Status is "none" (no build of it yet), "active", "success", "failure" or
// "canceled". BuildID and URL are the build's, "" for none.
type DeployOutcome struct {
	Status  string `json:"status"`
	BuildID string `json:"buildId"`
	URL     string `json:"url"`
}

// DeployLog is the end of one build's log (ADR 0191). Available is false for a host that gives no logs; Total counts
// every line, of which Lines are the last.
type DeployLog struct {
	Available bool     `json:"available"`
	Lines     []string `json:"lines"`
	Total     int      `json:"total"`
}
