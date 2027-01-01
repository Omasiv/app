import OmasivInbox
import SwiftUI
import WidgetKit

/// One tap to the Scratchpad, ready to type.
struct ScratchpadWidget: Widget {
    private var families: [WidgetFamily] {
        #if os(iOS)
            [.systemSmall, .accessoryCircular, .accessoryRectangular]
        #else
            [.systemSmall]
        #endif
    }

    var body: some WidgetConfiguration {
        StaticConfiguration(kind: WidgetKind.scratchpad, provider: SummaryProvider()) { ScratchpadWidgetView(entry: $0) }
            .configurationDisplayName("Scratchpad")
            .description("Opens your Scratchpad, ready to type.")
            .supportedFamilies(families)
    }
}

private struct ScratchpadWidgetView: View {
    let entry: SummaryEntry
    @Environment(\.widgetFamily) private var family

    var body: some View {
        WidgetPage(summary: entry.summary) { colours in
            switch family {
            #if os(iOS)
                case .accessoryCircular:
                    ZStack {
                        AccessoryWidgetBackground()
                        Image(systemName: "square.and.pencil").font(.title2).widgetAccentable()
                    }
                case .accessoryRectangular:
                    HStack(spacing: 8) {
                        Image(systemName: "square.and.pencil").font(.title3).widgetAccentable()
                        VStack(alignment: .leading) {
                            Text("Scratchpad").font(.headline)
                            Text("Write…").foregroundStyle(.secondary)
                        }
                        Spacer(minLength: 0)
                    }
            #endif
            default:
                VStack(alignment: .leading, spacing: 4) {
                    Image(systemName: "square.and.pencil").font(.title).foregroundStyle(colours.accent).widgetAccentable()
                    Spacer(minLength: 0)
                    Text("Scratchpad").font(.headline).foregroundStyle(colours.text)
                    Text("Write…").font(.subheadline).foregroundStyle(colours.muted)
                }
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .leading)
            }
        }
        .widgetURL(WidgetLink.scratchpad.url())
        .accessibilityElement(children: .ignore)
        .accessibilityLabel("Write in the Scratchpad")
    }
}

/// The latest drafts and notes.
struct WritingWidget: Widget {
    var body: some WidgetConfiguration {
        StaticConfiguration(kind: WidgetKind.writing, provider: SummaryProvider()) { WritingWidgetView(entry: $0) }
            .configurationDisplayName("Continue Writing")
            .description("Your latest drafts and notes.")
            .supportedFamilies([.systemMedium, .systemLarge])
    }
}

private struct WritingWidgetView: View {
    let entry: SummaryEntry
    @Environment(\.widgetFamily) private var family

    private var items: [WidgetSummary.Item] { Array((entry.summary?.writing ?? []).prefix(family == .systemLarge ? 6 : 2)) }

    var body: some View {
        WidgetPage(summary: entry.summary) { colours in
            VStack(alignment: .leading, spacing: 10) {
                WidgetHeader(title: "Continue Writing", link: nil, colours: colours) {
                    Link(destination: WidgetLink.newNote.url()) {
                        Image(systemName: "plus").font(.headline).foregroundStyle(colours.accent).widgetAccentable()
                    }
                    .accessibilityLabel("New note")
                }
                if let missing = WidgetNote.missing(entry.summary) {
                    WidgetNote(text: missing, colours: colours)
                } else if items.isEmpty {
                    WidgetNote(text: "Your latest drafts and notes show here.", colours: colours)
                } else {
                    ForEach(items) { item in
                        Link(destination: WidgetLink.item(item.id).url()) {
                            VStack(alignment: .leading, spacing: 1) {
                                Text(item.title).font(.subheadline.weight(.medium)).foregroundStyle(colours.text)
                                Text(WidgetTime.line(item.detail, item.changed, now: entry.date))
                                    .font(.caption).foregroundStyle(colours.muted)
                            }
                            .lineLimit(1)
                            .privacySensitive()
                            .frame(maxWidth: .infinity, alignment: .leading)
                        }
                    }
                    Spacer(minLength: 0)
                }
            }
        }
    }
}
