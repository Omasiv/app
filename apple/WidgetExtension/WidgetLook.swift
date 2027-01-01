import OmasivInbox
import SwiftUI
import WidgetKit

/// What a widget shows at one time.
struct SummaryEntry: TimelineEntry {
    let date: Date
    /// Nil before the app has left anything.
    let summary: WidgetSummary?
    /// The list of a Reader widget.
    var list = WidgetSummary.List.everything

    /// How often a widget is drawn again by itself, for the "2h ago" in it. The app has it drawn when something changes.
    static let redraw: TimeInterval = 30 * 60

    static func now(isPreview: Bool, list: String = WidgetSummary.List.everything) -> SummaryEntry {
        var summary = WidgetStore.shared()?.read()
        // The gallery shows what the widget is for, also before there is something of the user's.
        if isPreview, summary?.lists.isEmpty != false || summary?.writing.isEmpty != false { summary = .sample(summary?.look) }
        return SummaryEntry(date: Date(), summary: summary, list: list)
    }
}

/// For the widgets with nothing to set.
struct SummaryProvider: TimelineProvider {
    func placeholder(in context: Context) -> SummaryEntry { SummaryEntry(date: Date(), summary: .sample()) }

    func getSnapshot(in context: Context, completion: @escaping (SummaryEntry) -> Void) {
        completion(.now(isPreview: context.isPreview))
    }

    func getTimeline(in context: Context, completion: @escaping (Timeline<SummaryEntry>) -> Void) {
        let entry = SummaryEntry.now(isPreview: false)
        completion(Timeline(entries: [entry], policy: .after(entry.date.addingTimeInterval(SummaryEntry.redraw))))
    }
}

/// The app's colours in a widget. In a tinted or a clear one the system has its own.
struct WidgetColours {
    private let look: WidgetSummary.Look
    private let isDark: Bool
    private let isOwn: Bool

    init(_ look: WidgetSummary.Look, _ scheme: ColorScheme, _ mode: WidgetRenderingMode) {
        (self.look, isDark, isOwn) = (look, scheme == .dark, mode == .fullColor)
    }

    var page: Color { colour(look.page) }
    var text: Color { isOwn ? colour(look.text) : .primary }
    var muted: Color { isOwn ? colour(look.muted) : .secondary }
    var accent: Color { isOwn ? colour(look.accent) : .primary }

    private func colour(_ shade: WidgetSummary.Shade) -> Color {
        let hex = isDark ? shade.dark : shade.light
        return Color(
            .sRGB, red: Double((hex >> 16) & 0xff) / 255, green: Double((hex >> 8) & 0xff) / 255,
            blue: Double(hex & 0xff) / 255)
    }
}

/// A widget's page with the app's colours.
struct WidgetPage<Content: View>: View {
    let summary: WidgetSummary?
    @ViewBuilder let content: (WidgetColours) -> Content
    @Environment(\.colorScheme) private var scheme
    @Environment(\.widgetRenderingMode) private var mode

    var body: some View {
        let colours = WidgetColours(summary?.look ?? .standard, scheme, mode)
        content(colours).containerBackground(for: .widget) { colours.page }
    }
}

/// The title of a widget, and what is at its end.
struct WidgetHeader<End: View>: View {
    let title: String
    let link: WidgetLink?
    let colours: WidgetColours
    @ViewBuilder let end: End

    var body: some View {
        HStack(spacing: 6) {
            if let link { Link(destination: link.url()) { name } } else { name }
            Spacer(minLength: 0)
            end
        }
    }

    private var name: some View {
        Text(title).font(.headline).foregroundStyle(colours.text).lineLimit(1)
    }
}

/// Why a widget has nothing to show.
struct WidgetNote: View {
    let text: String
    let colours: WidgetColours

    var body: some View {
        Text(text)
            .font(.subheadline)
            .foregroundStyle(colours.muted)
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    /// Nil when the app has left something.
    static func missing(_ summary: WidgetSummary?) -> String? {
        guard let summary else { return "Open Omasiv once to fill this." }
        return summary.isOn ? nil : "Widgets are off in Omasiv\u{2019}s Settings."
    }
}

enum WidgetTime {
    /// "2h ago". Empty without a date.
    static func ago(_ date: Date?, now: Date) -> String {
        guard let date else { return "" }
        guard now.timeIntervalSince(date) >= 60 else { return "now" }
        return date.formatted(.relative(presentation: .numeric, unitsStyle: .narrow))
    }

    static func line(_ words: String, _ date: Date?, now: Date) -> String {
        [words, ago(date, now: now)].filter { !$0.isEmpty }.joined(separator: " · ")
    }
}

extension WidgetSummary {
    /// For the gallery, and while a widget is loading.
    static func sample(_ look: Look? = nil) -> WidgetSummary {
        let now = Date()
        func post(_ id: String, _ title: String, _ source: String, hours: Double) -> Post {
            Post(id: id, feed: "", title: title, source: source, published: now.addingTimeInterval(-hours * 3600))
        }
        func item(_ id: String, _ title: String, _ detail: String, hours: Double) -> Item {
            Item(id: id, title: title, detail: detail, changed: now.addingTimeInterval(-hours * 3600))
        }
        return WidgetSummary(
            look: look ?? .standard,
            writing: [
                item("1", "Owning your data again", "Draft · Writing", hours: 2), item("2", "Ideas for the garden", "Note", hours: 5),
                item("3", "A week without a feed", "Draft · Notes", hours: 26), item("4", "Books to read", "Note", hours: 50),
            ],
            lists: [
                List(
                    id: List.everything, title: "Everything", unread: 12,
                    posts: [
                        post("1", "The quiet return of the personal site", "Small Web", hours: 1),
                        post("2", "How a letterpress works", "Field Notes", hours: 3),
                        post("3", "Notes on a slow morning", "Daybook", hours: 6), post("4", "Maps for walkers", "Long Way", hours: 9),
                    ])
            ])
    }
}
