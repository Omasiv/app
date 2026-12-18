package wire

// GitHub sign-in (ADR 0096). The shell passes the client ID on each call and keeps the device code and the tokens; the
// core keeps neither.

// GitHubDevice is what the user needs to approve the sign-in. The shell keeps DeviceCode for the polls.
type GitHubDevice struct {
	DeviceCode      string `json:"deviceCode"`
	UserCode        string `json:"userCode"`
	VerificationURI string `json:"verificationURI"`
	ExpiresIn       int64  `json:"expiresIn"` // seconds
	Interval        int64  `json:"interval"`  // seconds between polls
}

// GitHubPoll is one answer. Status is pending, slowDown, denied, expired or signedIn. Interval is the new pace in seconds
// for slowDown. Only signedIn carries the tokens, with the login and user ID of the account they belong to. The refresh
// token and its lifetime are 0 or "" when GitHub does not give them.
type GitHubPoll struct {
	Status           string `json:"status"`
	Interval         int64  `json:"interval"`
	Access           string `json:"access"`
	Refresh          string `json:"refresh"`
	ExpiresIn        int64  `json:"expiresIn"`        // seconds
	RefreshExpiresIn int64  `json:"refreshExpiresIn"` // seconds
	Login            string `json:"login"`
	UserID           int64  `json:"userID"`
}
