import OmasivInbox
import SwiftUI
import WidgetKit

/// The newest unread posts of everything, a folder or a feed.
struct ReaderWidget: Widget {
    private var families: [WidgetFamily] {
        #if os(iOS)
            [.systemSmall, .systemMedium, .systemLarge, .accessoryCircular, .accessoryRectangular, .accessoryInline]
        #else
            [.systemSmall, .systemMedium, .systemLarge]
        #endif
    }

    var body: some WidgetConfiguration {
        AppIntentConfiguration(kind: WidgetKind.reader, intent: ReaderWidgetIntent.self, provider: ReaderProvider()) {
            ReaderWidgetView(entry: $0)
        }
        .configurationDisplayName("Reader")
        .description("New posts from your feeds.")
        .supportedFamilies(families)
    }
}

struct ReaderProvider: AppIntentTimelineProvider {
    func placeholder(in context: Context) -> SummaryEntry { SummaryEntry(date: Date(), summary: .sample()) }

    func snapshot(for intent: ReaderWidgetIntent, in context: Context) async -> SummaryEntry {
        .now(isPreview: context.isPreview, list: intent.listID)
    }

    func timeline(for intent: ReaderWidgetIntent, in context: Context) async -> Timeline<SummaryEntry> {
        let entry = SummaryEntry.now(isPreview: false, list: intent.listID)
        return Timeline(entries: [entry], policy: .after(entry.date.addingTimeInterval(SummaryEntry.redraw)))
    }
}

private struct ReaderWidgetView: View {
    let entry: SummaryEntry
    @Environment(\.widgetFamily) private var family

    private var list: WidgetSummary.List? { entry.summary?.lists.first { $0.id == entry.list } }
    private var unread: String { list?.unread.map { $0 > 999 ? "999+" : "\($0)" } ?? "" }

    /// Why there are no posts.
    private var note: String? {
        if let missing = WidgetNote.missing(entry.summary) { return missing }
        if entry.summary?.lists.isEmpty != false { return "Follow a feed in Omasiv\u{2019}s Reader." }
        guard let list else { return "This feed or folder is gone. Edit the widget to choose another." }
        guard list.posts.isEmpty else { return nil }
        return (list.unread ?? 0) > 0 ? "Open Omasiv to load these posts." : "Nothing new."
    }

    private func link(_ post: WidgetSummary.Post) -> URL { WidgetLink.post(id: post.id, feed: post.feed, list: entry.list).url() }

    var body: some View {
        WidgetPage(summary: entry.summary) { colours in
            switch family {
            #if os(iOS)
                case .accessoryCircular:
                    ZStack {
                        AccessoryWidgetBackground()
                        VStack(spacing: 0) {
                            Image(systemName: "newspaper").font(.caption)
                            Text(unread.isEmpty ? "–" : unread).font(.headline).minimumScaleFactor(0.6).lineLimit(1)
                        }
                        .widgetAccentable()
                    }
                    .accessibilityElement(children: .ignore)
                    .accessibilityLabel(count)
                case .accessoryInline:
                    Label(count, systemImage: "newspaper")
                case .accessoryRectangular:
                    VStack(alignment: .leading, spacing: 1) {
                        Label(count, systemImage: "newspaper").font(.headline).widgetAccentable()
                        Text(list?.posts.first?.title ?? note ?? "").font(.caption).lineLimit(2).privacySensitive()
                    }
                    .frame(maxWidth: .infinity, alignment: .leading)
            #endif
            case .systemSmall: small(colours)
            default: rows(colours)
            }
        }
        .widgetURL(
            family == .systemSmall ? list?.posts.first.map(link) ?? WidgetLink.list(entry.list).url() : WidgetLink.list(entry.list).url())
    }

    private var count: String { list?.unread.map { $0 == 0 ? "Nothing new" : "\($0) unread" } ?? "Reader" }

    private func number(_ colours: WidgetColours) -> some View {
        Text(unread)
            .font(.subheadline.weight(.semibold)).monospacedDigit()
            .foregroundStyle(colours.accent).widgetAccentable()
            .accessibilityLabel(unread.isEmpty ? "" : "\(unread) unread")
    }

    /// The newest post, which a tap opens.
    private func small(_ colours: WidgetColours) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            WidgetHeader(title: list?.title ?? "Reader", link: nil, colours: colours) { number(colours) }
            if let note {
                WidgetNote(text: note, colours: colours)
            } else if let post = list?.posts.first {
                Text(post.title).font(.subheadline.weight(.medium)).foregroundStyle(colours.text).lineLimit(4)
                Spacer(minLength: 0)
                Text(WidgetTime.line(post.source, post.published, now: entry.date))
                    .font(.caption).foregroundStyle(colours.muted).lineLimit(1)
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    private func rows(_ colours: WidgetColours) -> some View {
        VStack(alignment: .leading, spacing: 10) {
            WidgetHeader(title: list?.title ?? "Reader", link: .list(entry.list), colours: colours) { number(colours) }
            if let note {
                WidgetNote(text: note, colours: colours)
            } else {
                ForEach((list?.posts ?? []).prefix(family == .systemLarge ? 5 : 2)) { post in
                    Link(destination: link(post)) { row(post, colours) }
                }
                Spacer(minLength: 0)
            }
        }
    }

    private func row(_ post: WidgetSummary.Post, _ colours: WidgetColours) -> some View {
        HStack(spacing: 10) {
            VStack(alignment: .leading, spacing: 1) {
                Text(post.title).font(.subheadline.weight(.medium)).foregroundStyle(colours.text)
                    .lineLimit(family == .systemLarge ? 2 : 1)
                Text(WidgetTime.line(post.source, post.published, now: entry.date))
                    .font(.caption).foregroundStyle(colours.muted).lineLimit(1)
            }
            .frame(maxWidth: .infinity, alignment: .leading)
            if let picture = picture(post) {
                picture.resizable().scaledToFill()
                    .frame(width: 40, height: 40)
                    .clipShape(.rect(cornerRadius: 8))
                    .accessibilityHidden(true)
            }
        }
    }

    private func picture(_ post: WidgetSummary.Post) -> Image? {
        guard let name = post.picture, let file = WidgetStore.shared()?.picture(name),
            let source = CGImageSourceCreateWithURL(file as CFURL, nil), let image = CGImageSourceCreateImageAtIndex(source, 0, nil)
        else { return nil }
        return Image(decorative: image, scale: 1)
    }
}
