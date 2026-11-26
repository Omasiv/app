# 0064: Reader media: podcast files, one player, feed parser version

- Status: accepted (2026-11-25); built.
- Extends ADR 0042 (the Reader). Touches `core/reader`, `core/api/reader_feeds.go` and `ui/app/src/reader/`.

## Context

Feeds put the real content of a post outside the text field we read: a podcast episode is an audio attachment with show notes, a YouTube post is Media RSS inside Atom. The Reader showed only the notes, or "this feed sends a summary", with no way to listen. Two related problems: a feed server answers "not modified" to a conditional fetch, so a parser that learns something new never re-reads stored posts; and a player living inside the open post stops when the post leaves the unread list.

## Decision

- **Enclosures.** `reader.Item.Enclosure` (URL, media type, bytes, seconds, cover) is read from RSS `<enclosure>` with `itunes:duration` and `itunes:image` (episode, then show), Atom `rel="enclosure"` links and JSON Feed `attachments`. Only `audio/*` and `video/*` count; a missing type is taken from the file extension. The core downloads nothing: the app plays the file from its address. It reaches the UI as `FeedItem.enclosure` (`api.FeedEnclosure`).
- **Video sites** (YouTube) are Media RSS in Atom: thumbnail, description and a "Watch on" link become Markdown (`mediaBody`). YouTube's player refuses to run inside the desktop shell (Error 153, its player wants an https origin), so the thumbnail opens the video in the browser. An embedded player would need a local web server in the shell; not done.
- **Feed parser version.** `Validators.Parser` and `reader.ParserVersion` (now 3). A source whose stored validators carry another version is fetched without `If-None-Match`/`If-Modified-Since`, so one full read re-parses its items. Bump the constant whenever parsing learns something new.
- **One player for the app** (`ui/app/src/reader/audioSession.ts`): a module-level store with one `Audio` element, outside React. Starting an episode stops the last. A post's header (`EpisodeHeader`) is a view of it while the post is open; a floating pill (`FloatingPlayer`, in `Frame`) shows while the loaded episode's post is not on screen. Nothing loads until play is pressed; nothing starts by itself.
- **Listened, not opened.** Posts with an enclosure are not marked read on open or at the end of the text. They are marked read at 90% played or at the end (`onPlayed`, handled in `Frame`; the Reader follows through the `pr-feed-read` window event).
- **Remembered on this device** (`audioMemory.ts`, local storage): playback speed, and the position in each of the last 60 episodes (nothing kept in the first 10 s or last 15 s).
- **Queue**: "Add to queue" on an episode; the next one plays when one ends; the floating pill has Next and an Up next list. The queue is in memory only.
- **System controls**: the media session (title, show, cover; play, pause, seek, next) so headphones, media keys and the lock screen work.
- **Chapters**: a timestamp at the start of a line in the show notes (`12:30 Topic`) becomes a link to `#seek-750`; `Preview` passes in-page links to an `onAnchor` callback and the Reader seeks the player. Structured chapter data (Podcasting 2.0 `podcast:chapters`) is not read yet.
- **Pictures over https**: feeds often give `http://` pictures, which the https app page blocks. Covers and Markdown images are upgraded to `https://`; a cover that still fails is hidden.

- **Thin feeds** (`tidy` in `core/reader/parse.go`, parser version 4): an image's title (xkcd's hover text) becomes the summary when there is none, and the Reader shows it as a caption under the picture (`Preview` `captions`); a title that is the whole post or is cut short with an ellipsis (microblogs) is dropped, so the post is shown as its text by its author (`headline`); an RSS author "a@b.c (Ann)" becomes "Ann".

- **Link posts** (Lobsters, Tildes, anything with RSS `<comments>`): `Item.Comments` and `Item.Tags` (categories) reach the UI; a body that is only a link to the discussion is dropped (not for Hacker News, whose body the Reader reads); the Reader shows a `LinkCard` (host, tags, "Read the article" in the app, "Discussion on <host>" in the browser) and the list row shows the host. Tildes puts "Link URL / Comments URL / Votes / Comments" in the body: those lines are read into `Item.Votes`/`Replies` and removed from the text (a self post keeps what its author wrote); an Atom `rel="replies"` link is the discussion too. Parser version 8.

## Consequences

- Feeds are re-read in full once after a parser version bump (one request each).
- The player and the queue are lost when the app quits; positions and speed are not.
- Playing from a normal https file works in the shell; a file that won't play shows "Open it in your browser".

## Deferred

- Skip silence and a sleep timer are deferred; neither is part of the current player.
- Downloading episodes for offline: needs a place to keep files and a size policy.
- Podcasting 2.0 chapters and transcripts; an in-page YouTube player.
- Reddit and other Atom link aggregators (Reddit blocks automated requests; its `[link]`/`[comments]` anchors are not read).
