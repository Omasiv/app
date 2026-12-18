package wire

// GitLab sign-in (ADR 0082). The shell passes the client ID on each call and keeps the device code and the tokens; the
// core keeps neither.

// GitLabDevice is what the user needs to approve the sign-in. The shell keeps DeviceCode for the polls.
type GitLabDevice struct {
	DeviceCode      string `json:"deviceCode"`
	UserCode        string `json:"userCode"`
	VerificationURI string `json:"verificationURI"`
	ExpiresIn       int64  `json:"expiresIn"` // seconds
	Interval        int64  `json:"interval"`  // seconds between polls
}

// GitLabPoll is one answer. Status is pending, slowDown, denied, expired or signedIn. Only signedIn carries the tokens,
// with the username and user ID of the account the token belongs to.
type GitLabPoll struct {
	Status    string `json:"status"`
	Access    string `json:"access"`
	Refresh   string `json:"refresh"`
	ExpiresIn int64  `json:"expiresIn"` // seconds
	Username  string `json:"username"`
	UserID    int64  `json:"userID"`
}
