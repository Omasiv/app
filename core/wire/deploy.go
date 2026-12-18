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
