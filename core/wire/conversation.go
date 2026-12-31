package wire

// Codes of a conversation (ADR 0254).
const (
	CodeLikesNotAllowed = "likesNotAllowed" // the sign-in is from before the app asked to like posts; signing in again asks
	CodeRepliesOff      = "repliesOff"      // the post's writer does not take replies
)

// Conversation is what people answered to a post on Bluesky or the fediverse. Replies are in reading order: the direct ones
// oldest first, each followed by its own answers. Limit is the most characters a reply has. SignIn: it was read without a
// sign-in, so it can only be read. AllowLikes: signing in again allows likes.
//
// Account and Secret, here and below, are a Bluesky session as it is now, which the shell saves in place of the one it
// passed, also with a code: a session renews once. Both are "" when there is nothing to save.
type Conversation struct {
	Post       ConversationPost   `json:"post"`
	Replies    []ConversationPost `json:"replies"`
	Trimmed    bool               `json:"trimmed"`
	Limit      int                `json:"limit"`
	SignIn     bool               `json:"signIn"`
	AllowLikes bool               `json:"allowLikes"`
	Account    string             `json:"account"`
	Secret     string             `json:"secret"`
}

// ConversationPost is a post in a conversation. ID names it to its network. Text is Markdown, and Warning is what to show
// first in its place. Mention is what an answer starts with, "" for nothing. Visibility is who sees the post on the
// fediverse, and so an answer to it. Hidden says why it has no text: "signedIn" (its writer shows it only to people signed
// in to Bluesky) or "unavailable" (deleted or blocked). Like is the user's like, "" for none. Closed: it takes no replies.
// Depth is 0 for the post itself.
type ConversationPost struct {
	ID         string `json:"id"`
	URL        string `json:"url"`
	Name       string `json:"name"`
	Handle     string `json:"handle"`
	Mention    string `json:"mention"`
	At         string `json:"at"`
	Text       string `json:"text"`
	Warning    string `json:"warning"`
	Visibility string `json:"visibility"`
	Hidden     string `json:"hidden"`
	Like       string `json:"like"`
	Likes      int    `json:"likes"`
	Replies    int    `json:"replies"`
	Boosts     int    `json:"boosts"`
	Mine       bool   `json:"mine"`
	Closed     bool   `json:"closed"`
	Depth      int    `json:"depth"`
}

// ConversationPicture is a picture of a reply that is sent: its file, in the shell's upload folder, and its description.
type ConversationPicture struct {
	File  string `json:"file"`
	About string `json:"about"`
}

// ConversationLiked is the user's like after a change, "" when it was taken back.
type ConversationLiked struct {
	Like    string `json:"like"`
	Account string `json:"account"`
	Secret  string `json:"secret"`
}

// ConversationSent is a reply that is out. Earlier: it is the one of an earlier try that got no answer, with that try's text.
// Unanswered comes with a code: the reply may be out, so the next try passes its text as unanswered.
type ConversationSent struct {
	Post       ConversationPost `json:"post"`
	Earlier    bool             `json:"earlier"`
	Unanswered bool             `json:"unanswered"`
	Account    string           `json:"account"`
	Secret     string           `json:"secret"`
}
