import Foundation
import OmasivKit

/// A post as the list shows it.
struct PostRow: Equatable, Identifiable {
    let post: PostID
    let title: String
    /// The feed, and when it was published.
    let details: String
    let excerpt: String
    let picture: URL?
    let isRead: Bool

    var id: String { post.id }

    init(_ item: ReaderItem, feed: String, now: Date = Date(), locale: Locale = .current, timeZone: TimeZone = .current)
    {
        post = PostID(item)
        title = Self.title(item, feed: feed)
        excerpt = item.title.isEmpty || item.summary == item.title ? "" : item.summary
        details = [feed, Self.time(item.published, now: now, locale: locale, timeZone: timeZone)]
            .filter { !$0.isEmpty }.joined(separator: " · ")
        picture = SavedRow.webURL(item.image)
        isRead = item.read
    }

    /// A short post has no title, and is called by its first words.
    static func title(_ item: ReaderItem, feed: String) -> String {
        [item.title, item.summary, item.author, feed, item.url].first { !$0.isEmpty } ?? "Post"
    }

    /// How long ago, for a post of today. The list has the day of the others.
    static func time(_ published: String, now: Date, locale: Locale = .current, timeZone: TimeZone = .current) -> String
    {
        guard let date = try? Date(published, strategy: .iso8601) else { return "" }
        var calendar = Calendar.current
        calendar.timeZone = timeZone
        guard calendar.isDate(date, inSameDayAs: now), date <= now else {
            return date.formatted(
                Date.FormatStyle(date: .omitted, time: .shortened, locale: locale, timeZone: timeZone))
        }
        if now.timeIntervalSince(date) < 60 { return "Now" }
        return Date.RelativeFormatStyle(presentation: .numeric, unitsStyle: .narrow, locale: locale)
            .format(date.addingTimeInterval(Date().timeIntervalSince(now)))
    }

    struct Day: Equatable, Identifiable {
        let title: String
        var rows: [PostRow]
        var id: String { title }
    }

    /// The posts by day, in the order of the list. A post dated after today is under today.
    static func days(
        _ posts: [ReaderItem], now: Date = Date(), locale: Locale = .current, timeZone: TimeZone = .current,
        feed: (String) -> String
    ) -> [Day] {
        var days: [Day] = []
        for item in posts {
            let row = PostRow(item, feed: feed(item.sourceId), now: now, locale: locale, timeZone: timeZone)
            let isLater = (try? Date(item.published, strategy: .iso8601)).map { $0 > now } ?? false
            let day = isLater ? "Today" : SavedRow.day(item.published, now: now, locale: locale, timeZone: timeZone)
            let title = day.isEmpty ? "No date" : day
            if let index = days.firstIndex(where: { $0.title == title }) {
                days[index].rows.append(row)
            } else {
                days.append(Day(title: title, rows: [row]))
            }
        }
        return days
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

    /// The page that the post is about, when it is not the discussion itself.
    static func page(_ post: ReaderItem) -> URL? {
        guard let url = SavedRow.webURL(post.url), url.host() != "news.ycombinator.com" else { return nil }
        return url
    }
}
