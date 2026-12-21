import Foundation
import OmasivKit

/// An episode of a podcast: the audio or video file of a post. A video plays in the same player (ADR 0165).
struct Episode: Equatable, Identifiable {
    let post: PostID
    let title: String
    let show: String
    let file: URL
    let cover: URL?
    /// How long the feed says it is. 0 when it does not say.
    let seconds: Double
    /// The chapters file that the feed names (ADR 0161). Nil when it names none.
    let chapters: URL?
    /// The file has a picture, which the full player shows in the cover's place.
    let isVideo: Bool

    var id: String { post.id }

    /// Nil when the post has no audio or video.
    init?(_ item: ReaderItem, feed: String) {
        let type = item.enclosure.type
        guard type.hasPrefix("audio/") || type.hasPrefix("video/"), let file = Self.secure(item.enclosure.url)
        else { return nil }
        isVideo = type.hasPrefix("video/")
        post = PostID(item)
        title = PostRow.title(item, feed: feed)
        show = feed
        self.file = file
        cover = SavedRow.webURL(item.enclosure.image.isEmpty ? item.image : item.enclosure.image)
        seconds = Double(item.enclosure.seconds)
        chapters = SavedRow.webURL(item.enclosure.chapters)
    }

    /// The system plays only over a secure connection, and many old feeds say "http" for a server that has both.
    private static func secure(_ address: String) -> URL? {
        guard let url = SavedRow.webURL(address), var parts = URLComponents(url: url, resolvingAgainstBaseURL: true)
        else { return nil }
        if parts.scheme?.lowercased() == "http" { parts.scheme = "https" }
        return parts.url
    }
}

/// Times in the player.
enum PlayTime {
    /// "12:40" or "1:04:07".
    static func clock(_ seconds: Double) -> String {
        let all = seconds.isFinite ? max(0, Int(seconds)) : 0
        let (hours, minutes, rest) = (all / 3600, all / 60 % 60, all % 60)
        return hours > 0
            ? String(format: "%d:%02d:%02d", hours, minutes, rest) : String(format: "%d:%02d", minutes, rest)
    }

    /// "64 min", or "" when it is not known.
    static func length(_ seconds: Double) -> String {
        seconds > 0 ? "\(max(1, Int((seconds / 60).rounded()))) min" : ""
    }

    /// A chapter's length in the list: "6m", or seconds below a minute.
    static func chapter(_ seconds: Double) -> String {
        seconds < 60 ? "\(max(0, Int(seconds.rounded())))s" : "\(Int((seconds / 60).rounded()))m"
    }

    /// The sleep timer's button: the minutes left, rounded up. Nil shows the moon alone.
    static func sleep(_ timer: SleepTimer?) -> String? {
        guard case .after(let left) = timer else { return nil }
        return "\(Int((left / 60).rounded(.up)))m"
    }

    /// What the sleep timer's button says to VoiceOver.
    static func sleepWords(_ timer: SleepTimer?) -> String {
        switch timer {
        case nil: "Sleep timer: off"
        case .endOfEpisode: "Sleep timer: end of episode"
        case .after(let left): "Sleep timer: \(Int((left / 60).rounded(.up))) minutes left"
        }
    }

    static func speed(_ speed: Double) -> String { "\(speed.formatted(.number.precision(.fractionLength(0...2))))×" }
}

/// What the player keeps on this device: the speed, and the place in each episode.
struct PlayerMemory: Codable, Equatable {
    struct Place: Codable, Equatable {
        let seconds: Double
        let at: Date
    }

    static let most = 60
    var speed = 1.0
    private(set) var places: [String: Place] = [:]

    func place(_ episode: Episode) -> Double { places[episode.id]?.seconds ?? 0 }

    /// Near the start and the end there is nothing to go back to.
    mutating func keep(_ seconds: Double, of length: Double, in episode: Episode, now: Date = Date()) {
        places[episode.id] = nil
        guard seconds >= 10, length <= 0 || seconds <= length - 15 else { return }
        places[episode.id] = Place(seconds: seconds, at: now)
        if places.count > Self.most, let oldest = places.min(by: { $0.value.at < $1.value.at }) {
            places[oldest.key] = nil
        }
    }

    static func read(_ file: URL) -> PlayerMemory {
        (try? Data(contentsOf: file)).flatMap { try? JSONDecoder().decode(PlayerMemory.self, from: $0) }
            ?? PlayerMemory()
    }

    func write(_ file: URL) throws {
        try FileManager.default.createDirectory(
            at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(self).write(to: file, options: .atomic)
    }
}
