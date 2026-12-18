package wire

// Repositories the user can add after a sign-in (ADR 0098). The shell passes the token on each call and keeps nothing.

// RepoChoice is one repository in the list. CanPush says whether the user can push to it.
type RepoChoice struct {
	FullName      string `json:"fullName"`
	CloneURL      string `json:"cloneURL"`
	HTMLURL       string `json:"htmlURL"`
	DefaultBranch string `json:"defaultBranch"`
	IsPrivate     bool   `json:"isPrivate"`
	Archived      bool   `json:"archived"`
	CanPush       bool   `json:"canPush"`
}

// RepoList is the repositories a sign-in can reach, sorted by name. Truncated reports that there were more.
// InstallURL is set when a GitHub user has not installed the app anywhere; it is "" otherwise.
type RepoList struct {
	Repositories []RepoChoice `json:"repositories"`
	Truncated    bool         `json:"truncated"`
	InstallURL   string       `json:"installURL"`
}
