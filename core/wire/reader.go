package wire

// ReaderSource is a subscription as the shell shows it (ADR 0066). Supported says whether this build fetches it; an
// unsupported one is kept but not refreshed. LastError is "" when the last fetch worked.
type ReaderSource struct {
	ID       string `json:"id"`
	Kind     string `json:"kind"`
	URL      string `json:"url"`
	Title    string `json:"title"`
	SiteURL  string `json:"siteUrl"`
	Folder   string `json:"folder"`
	Paused   bool   `json:"paused"`
	Readable bool   `json:"readable"`
	// EveryMinutes is the least time between fetches; 0 is every refresh.
	EveryMinutes int    `json:"everyMinutes"`
	Supported    bool   `json:"supported"`
	Unread       int    `json:"unread"`
	LastFetch    string `json:"lastFetch"`
	LastError    string `json:"lastError"`
	ErrorStatus  int    `json:"errorStatus"`
	MovedTo      string `json:"movedTo"`
	// Icon is the address of the site\'s icon; "" until a refresh found one.
	Icon string `json:"icon"`
}

// ReaderItem is one post as the device keeps it. Content is Markdown; Summary is plain text.
type ReaderItem struct {
	ID       string `json:"id"`
	SourceID string `json:"sourceId"`
	Title    string `json:"title"`
	URL      string `json:"url"`
	Author   string `json:"author"`
	// BoostedBy is who passed the post on; "" when its author's own post was followed.
	BoostedBy string   `json:"boostedBy"`
	Published string   `json:"published"`
	Summary   string   `json:"summary"`
	Content   string   `json:"content"`
	Comments  string   `json:"comments"`
	Tags      []string `json:"tags"`
	Image     string   `json:"image"`
	Read      bool     `json:"read"`
	// Ref names the post on Bluesky (an at:// address) or on the account's fediverse server, for its conversation (ADR 0254).
	Ref string `json:"ref"`
	// ImageShape is the picture's width by its height, 0 when it is not known.
	ImageShape float64 `json:"imageShape"`
	// Social is what a list of people the user follows shows under a post. Its Shown is false for other posts.
	Social ReaderSocial `json:"social"`
	// Enclosure is the episode of a podcast. Its URL is "" when the post has none.
	Enclosure ReaderEnclosure `json:"enclosure"`
}

// ReaderSocial is what a network said about a post when it was last read, and what an answer to it needs (ADR 0279). Its
// fields are those of ConversationPost.
type ReaderSocial struct {
	Shown      bool   `json:"shown"`
	Handle     string `json:"handle"`
	Mention    string `json:"mention"`
	Visibility string `json:"visibility"`
	Warning    string `json:"warning"`
	Like       string `json:"like"`
	Likes      int    `json:"likes"`
	Replies    int    `json:"replies"`
	Boosts     int    `json:"boosts"`
	Mine       bool   `json:"mine"`
	Closed     bool   `json:"closed"`
}

// ReaderEnclosure is an audio or video file of a post (ADR 0154). Seconds is 0 when the feed does not say. Image is its cover.
// Chapters is the address of its chapters file, "" when the feed names none (ADR 0161).
type ReaderEnclosure struct {
	URL      string `json:"url"`
	Type     string `json:"type"`
	Seconds  int    `json:"seconds"`
	Image    string `json:"image"`
	Chapters string `json:"chapters"`
}

// ReaderChapter is a part of an episode that starts at Start seconds (ADR 0161).
type ReaderChapter struct {
	Start float64 `json:"start"`
	Title string  `json:"title"`
}

// ReaderPostQuery chooses the posts of a list (ADR 0147). A SourceID goes before a Folder; neither means every source.
// Limit 0 means the core's own limit.
type ReaderPostQuery struct {
	SourceID string `json:"sourceId"`
	Folder   string `json:"folder"`
	Unread   bool   `json:"unread"`
	// Words searches the posts. "" is every post.
	Words string `json:"words"`
	Limit int    `json:"limit"`
}

// ReaderPostList is the posts of a list, newest first. Their Content is "". Total is how many there are without the limit.
type ReaderPostList struct {
	Posts []ReaderItem `json:"posts"`
	Total int          `json:"total"`
}

// ReaderMarks is a source's read marks as the user's devices share them (ADR 0286). A post with a mark is as the mark says;
// any other is read when it was published at or before UpTo. UpToAt is when everything was marked read, in milliseconds.
type ReaderMarks struct {
	SourceID string       `json:"sourceId"`
	UpTo     string       `json:"upTo"`
	UpToAt   int64        `json:"upToAt"`
	Marks    []ReaderMark `json:"marks"`
}

// ReaderMark is what the user made of one post, and when, in milliseconds.
type ReaderMark struct {
	ID   string `json:"id"`
	Read bool   `json:"read"`
	At   int64  `json:"at"`
}

// ReaderMarksMerged is what merging the marks of other devices did. Changed: some of this device's are new. Send are those
// that the others do not have as they are now.
type ReaderMarksMerged struct {
	Changed bool          `json:"changed"`
	Send    []ReaderMarks `json:"send"`
}

// ReaderOutcome is what refreshing one source did. Error is "" when the fetch worked; NotModified says the server had
// nothing new.
type ReaderOutcome struct {
	SourceID    string `json:"sourceId"`
	Added       int    `json:"added"`
	NotModified bool   `json:"notModified"`
	Title       string `json:"title"`
	SiteURL     string `json:"siteUrl"`
	Error       string `json:"error"`
}

// ReaderFollowing is what refreshing a source that needs an account did (ADR 0157). SignIn says that the account has to sign in again
// first. Account and Secret are a Bluesky session as it is now, which the shell saves in place of the one it passed, also when there
// is an error: a session's refresh works once. Both are "" when there is nothing to save.
type ReaderFollowing struct {
	Outcome ReaderOutcome `json:"outcome"`
	SignIn  bool          `json:"signIn"`
	Account string        `json:"account"`
	Secret  string        `json:"secret"`
}

// ReaderCandidate is a source that discovery found for what the author typed. Kind and URL are what to subscribe to.
type ReaderCandidate struct {
	Kind  string `json:"kind"`
	URL   string `json:"url"`
	Title string `json:"title"`
}

// ReaderSchedule is what a refresh of everything would do now (ADR 0068). NextAt is when the next source that is waiting on
// its interval becomes due; "" when none is waiting.
type ReaderSchedule struct {
	Due    []string `json:"due"`
	NextAt string   `json:"nextAt"`
}

// ReaderArticle is a page's readable copy: its main content as Markdown, for reading in the Reader (ADR 0069). URL is the
// address after redirects.
type ReaderArticle struct {
	URL      string `json:"url"`
	Title    string `json:"title"`
	Byline   string `json:"byline"`
	Site     string `json:"site"`
	Markdown string `json:"markdown"`
}

// ReaderSourceChange is a change to some subscriptions (ADR 0150). Only the fields named in Fields, by their JSON names, are
// changed. A title is for one subscription.
type ReaderSourceChange struct {
	Fields       []string `json:"fields"`
	Title        string   `json:"title"`
	Folder       string   `json:"folder"`
	Paused       bool     `json:"paused"`
	Readable     bool     `json:"readable"`
	EveryMinutes int      `json:"everyMinutes"`
}

// ReaderMoves is what following feeds to their new addresses did (ADR 0153). Failed are the ids of those whose new address can't
// be read.
type ReaderMoves struct {
	Failed []string `json:"failed"`
}
