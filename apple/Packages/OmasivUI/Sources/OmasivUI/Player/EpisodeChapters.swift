import AVFoundation
import OmasivKit

/// Where an episode's chapters come from (ADR 0161): the chapters file that the feed names, else the chapters in the audio
/// file itself, which the system reads.
enum EpisodeChapters {
    static func read(_ episode: Episode, keeper: any ReaderKeeper) async -> [ReaderChapter] {
        if let url = episode.chapters, let found = try? await keeper.chapters(url.absoluteString), !found.isEmpty {
            return found
        }
        return await embedded(episode.file)
    }

    /// The chapters in an audio file. None when it has none, or can't be read.
    static func embedded(_ file: URL) async -> [ReaderChapter] {
        let asset = AVURLAsset(url: file)
        guard
            let groups = try? await asset.loadChapterMetadataGroups(
                bestMatchingPreferredLanguages: Locale.preferredLanguages)
        else { return [] }
        var found: [ReaderChapter] = []
        for group in groups {
            let start = group.timeRange.start.seconds
            guard start.isFinite, start >= 0 else { continue }
            let named = AVMetadataItem.metadataItems(from: group.items, filteredByIdentifier: .commonIdentifierTitle)
            let title = (try? await named.first?.load(.stringValue)) ?? nil
            found.append(ReaderChapter(start: start, title: title?.trimmingCharacters(in: .whitespaces) ?? ""))
        }
        return found.sorted { $0.start < $1.start }
    }
}
