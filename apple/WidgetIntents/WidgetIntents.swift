import AppIntents
import OmasivInbox

// Built into the app and the widgets' extension (ADR 0285): the app reads which lists the placed widgets show, and the system
// runs a control's intent in the app.

/// The names by which the system knows the widgets and the controls. They must not change.
nonisolated enum WidgetKind {
    static let scratchpad = "Scratchpad"
    static let writing = "Writing"
    static let reader = "Reader"
    static let scratchpadControl = "ScratchpadControl"
    static let newNoteControl = "NewNoteControl"
}

/// What a Reader widget shows.
struct ReaderWidgetIntent: WidgetConfigurationIntent {
    static let title: LocalizedStringResource = "Reader"
    static let description = IntentDescription("Choose the posts to show.")

    /// Nil is everything.
    @Parameter(title: "Show")
    var list: ReaderListEntity?

    var listID: String { list?.id ?? WidgetSummary.List.everything }
}

/// Everything, a folder or a feed.
nonisolated struct ReaderListEntity: AppEntity {
    static let typeDisplayRepresentation: TypeDisplayRepresentation = "Posts"
    static let defaultQuery = ReaderListQuery()
    let id: String
    let title: String

    var displayRepresentation: DisplayRepresentation { DisplayRepresentation(title: "\(title)") }
}

nonisolated struct ReaderListQuery: EntityStringQuery {
    private var all: [ReaderListEntity] {
        let lists = WidgetStore.shared()?.read()?.lists ?? []
        let found = lists.map { ReaderListEntity(id: $0.id, title: $0.title) }
        return found.isEmpty ? [ReaderListEntity(id: WidgetSummary.List.everything, title: "Everything")] : found
    }

    /// A list that is gone, or that can't be read now, keeps its place: the widget would show everything otherwise.
    func entities(for ids: [String]) async throws -> [ReaderListEntity] {
        let all = all
        return ids.map { id in all.first { $0.id == id } ?? ReaderListEntity(id: id, title: "Not available") }
    }

    func entities(matching words: String) async throws -> [ReaderListEntity] {
        all.filter { $0.title.localizedStandardContains(words) }
    }

    func suggestedEntities() async throws -> [ReaderListEntity] { all }
}

/// For the control. The Shortcuts app has its own actions (ADR 0283).
struct OpenScratchpad: AppIntent {
    static let title: LocalizedStringResource = "Open Scratchpad"
    static let isDiscoverable = false
    static let openAppWhenRun = true

    @MainActor
    func perform() async throws -> some IntentResult {
        WidgetLink.open(.scratchpad)
        return .result()
    }
}

struct StartNote: AppIntent {
    static let title: LocalizedStringResource = "Start a Note"
    static let isDiscoverable = false
    static let openAppWhenRun = true

    @MainActor
    func perform() async throws -> some IntentResult {
        WidgetLink.open(.newNote)
        return .result()
    }
}
