package wire

// GitAccount is the account a git host's token belongs to (ADR 0125). Avatar is the address of its picture, or "".
type GitAccount struct {
	Username string `json:"username"`
	Avatar   string `json:"avatar"`
}
