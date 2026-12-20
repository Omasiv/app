import Foundation
import OmasivKit

/// A post as the list shows it.
struct PostRow: Equatable, Identifiable {
    let post: PostID
    let title: String
    /// The feed, or the writer in a list of people the user follows.
    let feed: String
    let boostedBy: String
    /// When it was published: the time today, and the day before that.
    let date: String
    let excerpt: String
    let picture: URL?
    let isRead: Bool
    /// How long its episode is, or "Episode". Nil when it has none.
    let episode: String?

    var id: String { post.id }

    init(_ item: ReaderItem, feed: String, now: Date = Date(), locale: Locale = .current, timeZone: TimeZone = .current)
    {
        post = PostID(item)
        title = Self.title(item, feed: feed)
        excerpt = item.title.isEmpty || item.summary == item.title ? "" : item.summary
        self.feed = feed
        boostedBy = item.boostedBy
        date = Self.date(item.published, now: now, locale: locale, timeZone: timeZone)
        picture = SavedRow.webURL(item.image)
        isRead = item.read
        episode = Episode(item, feed: feed).map { $0.seconds > 0 ? PlayTime.length($0.seconds) : "Episode" }
    }

    /// A short post has no title, and is called by its first words.
    static func title(_ item: ReaderItem, feed: String) -> String {
        [item.title, item.summary, item.author, feed, item.url].first { !$0.isEmpty } ?? "Post"
    }

    static func date(_ published: String, now: Date, locale: Locale = .current, timeZone: TimeZone = .current) -> String
    {
        guard let date = try? Date(published, strategy: .iso8601) else { return "" }
        var calendar = Calendar.current
        calendar.timeZone = timeZone
        guard calendar.isDate(date, inSameDayAs: now) else {
            return SavedRow.day(published, now: now, locale: locale, timeZone: timeZone)
        }
        return date.formatted(Date.FormatStyle(date: .omitted, time: .shortened, locale: locale, timeZone: timeZone))
    }
}

/// What an open post shows.
enum PostText {
    static let wordsPerMinute = 230
    /// A post with less is probably the start of a longer page.
    static let shortText = 120

    /// The post's own text. The one in a Hacker News feed is only links.
    static func body(_ post: ReaderItem) -> String {
        let text = post.content.isEmpty ? post.summary : post.content
        return text.hasPrefix("Article URL:") ? "" : text
    }

    /// A post that is a picture with next to no text, such as a comic. Its page has nothing more to read.
    static func isPicture(_ segments: [CopySegment]) -> Bool {
        var (hasPicture, words) = (false, 0)
        for segment in segments {
            switch segment {
            case .picture: hasPicture = true
            case .text(let text): words += Self.words(text.string)
            case .table: return false
            }
        }
        return hasPicture && words < 12
    }

    static func words(_ text: String) -> Int { text.split(whereSeparator: \.isWhitespace).count }

    static func minutes(_ text: String) -> String {
        let words = words(text)
        guard words > shortText else { return "" }
        return "\(max(1, Int((Double(words) / Double(wordsPerMinute)).rounded()))) min"
    }

    /// The address of the post's Hacker News discussion.
    static func discussion(_ post: ReaderItem) -> URL? {
        [post.comments, post.url].compactMap(SavedRow.webURL).first {
            $0.host() == "news.ycombinator.com" && $0.path() == "/item"
        }
    }

    /// The page that the post is about, when it is not the discussion itself. Bluesky's has nothing more than the post.
    static func page(_ post: ReaderItem) -> URL? {
        guard let url = SavedRow.webURL(post.url), !["news.ycombinator.com", "bsky.app"].contains(url.host()) else {
            return nil
        }
        return url
    }
}
