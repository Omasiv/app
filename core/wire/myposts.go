package wire

// MyPost is a post of the user's own account (ADR 0255), drawn as a Reader post. Its item's ID is unique over all networks, and Ref
// names it to its network, for its conversation.
type MyPost struct {
	Item    ReaderItem `json:"item"`
	Replies int        `json:"replies"`
	Likes   int        `json:"likes"`
	Boosts  int        `json:"boosts"`
}

// MyPostsPage is one page of an account's posts, newest first: those that start a thread. The shell keeps the pages in the order it
// read them, and passes them to MyPostsList. Network and Account are the ones asked for. Next is where the next page starts, ""
// after the last. Oldest is how far back the page goes, and Read when it was read.
type MyPostsPage struct {
	Network string   `json:"network"`
	Account string   `json:"account"`
	Posts   []MyPost `json:"posts"`
	Next    string   `json:"next"`
	Oldest  string   `json:"oldest"`
	Read    string   `json:"read"`
}

// MyPostsLink is a post that an entry of a site made. Title is "" for an entry without one. Keys are the names the core knows the
// post by.
type MyPostsLink struct {
	Collection string   `json:"collection"`
	Path       string   `json:"path"`
	Title      string   `json:"title"`
	Keys       []string `json:"keys"`
}

// MyPostsSite is a site's links, for MyPostsList. Site is the shell's name for it.
type MyPostsSite struct {
	Site  string        `json:"site"`
	Links []MyPostsLink `json:"links"`
}

// MyPostsAccount is an account the list can be narrowed to.
type MyPostsAccount struct {
	Network string `json:"network"`
	Account string `json:"account"`
}

// MyPostsQuery is what MyPostsList makes its rows of. No Accounts is all. From is "" for every post, "omasiv" for those an entry
// made, or "elsewhere". Site takes only the posts of its entries; "" is every site.
type MyPostsQuery struct {
	Pages    []MyPostsPage    `json:"pages"`
	Sites    []MyPostsSite    `json:"sites"`
	Accounts []MyPostsAccount `json:"accounts"`
	From     string           `json:"from"`
	Site     string           `json:"site"`
}

// MyPostsRow is the posts of one entry, or a single post from elsewhere, whose Site is "". Posts are the IDs of the items that were
// read, newest first, and the counts are theirs together. New is how many replies were not seen on this device.
type MyPostsRow struct {
	Key        string   `json:"key"`
	Site       string   `json:"site"`
	Collection string   `json:"collection"`
	Path       string   `json:"path"`
	Title      string   `json:"title"`
	At         string   `json:"at"`
	Posts      []string `json:"posts"`
	Replies    int      `json:"replies"`
	Likes      int      `json:"likes"`
	Boosts     int      `json:"boosts"`
	New        int      `json:"new"`
}

// MyPostsList is the rows, newest first. Until is how far back they go when there are older posts to read, else "". New is how many
// posts of the accounts have new replies, whatever From and Site leave out.
type MyPostsList struct {
	Rows  []MyPostsRow `json:"rows"`
	Until string       `json:"until"`
	New   int          `json:"new"`
}

// MyPostsSeen says how many replies of a post were seen. Server is the account's fediverse server, and ID is what the network calls
// the post, so that one which is not in the list yet can be marked too.
type MyPostsSeen struct {
	Network   string `json:"network"`
	Account   string `json:"account"`
	Server    string `json:"server"`
	ID        string `json:"id"`
	Published string `json:"published"`
	Replies   int    `json:"replies"`
}

// MyPostsUntold is a row with replies that a notification has to tell of (ADR 0259), and those of its posts that have some.
type MyPostsUntold struct {
	Row   MyPostsRow     `json:"row"`
	Posts []MyPostsFresh `json:"posts"`
}

// MyPostsFresh is how many replies of a post are to be told of. ID is the item's.
type MyPostsFresh struct {
	ID  string `json:"id"`
	New int    `json:"new"`
}

// MyPostsTold says that a post's replies were told of. ID and Published are the item's, Replies is the count of the page that was
// read at Read, and Own how many of the new ones are the user's own.
type MyPostsTold struct {
	Network   string `json:"network"`
	Account   string `json:"account"`
	ID        string `json:"id"`
	Published string `json:"published"`
	Read      string `json:"read"`
	Replies   int    `json:"replies"`
	Own       int    `json:"own"`
}
