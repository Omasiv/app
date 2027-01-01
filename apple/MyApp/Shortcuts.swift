import AppIntents
import OmasivUI

// The actions for the Shortcuts app, Siri, Spotlight and the Action button (ADR 0283). They only call the model.

struct AddToScratchpad: AppIntent {
    static let title: LocalizedStringResource = "Add to Scratchpad"
    static let description = IntentDescription("Adds text to the end of your Scratchpad.")

    @Parameter(title: "Text", inputOptions: String.IntentInputOptions(multiline: true), requestValueDialog: "What do you want to add?")
    var text: String

    static var parameterSummary: some ParameterSummary { Summary("Add \(\.$text) to the Scratchpad") }

    @MainActor
    func perform() async throws -> some IntentResult & ProvidesDialog {
        let captured = try await RunningApp.model().capture(text, as: .scratchpad)
        return .result(dialog: captured.dialog("Added to your Scratchpad."))
    }
}

struct NewNote: AppIntent {
    static let title: LocalizedStringResource = "New Note"
    static let description = IntentDescription("Makes a note in your Library. Its first line is its title.")

    @Parameter(title: "Text", inputOptions: String.IntentInputOptions(multiline: true), requestValueDialog: "What should the note say?")
    var text: String

    static var parameterSummary: some ParameterSummary { Summary("Make a note of \(\.$text)") }

    @MainActor
    func perform() async throws -> some IntentResult & ProvidesDialog {
        let captured = try await RunningApp.model().capture(text, as: .note)
        return .result(dialog: captured.dialog("Your note is in the Library."))
    }
}

struct SaveLink: AppIntent {
    static let title: LocalizedStringResource = "Save Link"
    static let description = IntentDescription("Saves a link to your Library with a copy of its page.")

    @Parameter(title: "Link", requestValueDialog: "Which link?")
    var link: URL
    @Parameter(title: "Note", default: "")
    var note: String

    static var parameterSummary: some ParameterSummary { Summary("Save \(\.$link) to the Library") { \.$note } }

    @MainActor
    func perform() async throws -> some IntentResult & ProvidesDialog {
        let captured = try await RunningApp.model().capture(link, note: note)
        return .result(dialog: captured.dialog("The link is in your Library."))
    }
}

struct NewPost: AppIntent {
    static let title: LocalizedStringResource = "New Post"
    static let description = IntentDescription("Opens Omasiv with a new post.")
    static let openAppWhenRun = true

    @Parameter(title: "Collection", requestValueDialog: "A post in which collection?")
    var collection: CollectionEntity

    static var parameterSummary: some ParameterSummary { Summary("Start a post in \(\.$collection)") }

    @MainActor
    func perform() async throws -> some IntentResult {
        try RunningApp.model().startPost(in: collection.collection)
        return .result()
    }
}

struct OpenItem: OpenIntent {
    static let title: LocalizedStringResource = "Open"
    static let description = IntentDescription("Opens a note, link, map, site or post.")

    @Parameter(title: "Item", requestValueDialog: "What do you want to open?")
    var target: ItemEntity

    static var parameterSummary: some ParameterSummary { Summary("Open \(\.$target)") }

    @MainActor
    func perform() async throws -> some IntentResult {
        try RunningApp.model().open(systemItem: target.id)
        return .result()
    }
}

extension AppModel.Captured {
    func dialog(_ saved: IntentDialog) -> IntentDialog {
        switch self {
        case .saved: saved
        case .waits: "Omasiv has it, and adds it to your Library as soon as it can."
        }
    }
}

// MARK: What the actions choose from

struct ItemEntity: AppEntity {
    static let typeDisplayRepresentation: TypeDisplayRepresentation = "Item"
    static let defaultQuery = ItemQuery()
    let item: SystemItem

    var id: String { item.id }
    var displayRepresentation: DisplayRepresentation {
        DisplayRepresentation(title: "\(item.title)", subtitle: "\(item.detail)", image: .init(systemName: item.symbol))
    }
}

struct ItemQuery: EntityStringQuery {
    @MainActor
    func entities(for ids: [String]) async throws -> [ItemEntity] {
        try await RunningApp.model().systemItems(ids).map(ItemEntity.init)
    }

    @MainActor
    func entities(matching words: String) async throws -> [ItemEntity] {
        try await RunningApp.model().systemItems(matching: words).map(ItemEntity.init)
    }

    @MainActor
    func suggestedEntities() async throws -> [ItemEntity] { try await entities(matching: "") }
}

struct CollectionEntity: AppEntity {
    static let typeDisplayRepresentation: TypeDisplayRepresentation = "Collection"
    static let defaultQuery = CollectionQuery()
    let collection: SystemCollection

    var id: String { collection.id }
    var displayRepresentation: DisplayRepresentation {
        DisplayRepresentation(title: "\(collection.title)", subtitle: "\(collection.site)")
    }
}

struct CollectionQuery: EntityQuery {
    @MainActor
    func entities(for ids: [String]) async throws -> [CollectionEntity] {
        try await suggestedEntities().filter { ids.contains($0.id) }
    }

    @MainActor
    func suggestedEntities() async throws -> [CollectionEntity] {
        try await RunningApp.model().systemCollections().map(CollectionEntity.init)
    }
}

// MARK: What Siri and Spotlight offer without any setup

struct OmasivShortcuts: AppShortcutsProvider {
    static var appShortcuts: [AppShortcut] {
        AppShortcut(
            intent: AddToScratchpad(),
            phrases: ["Add to Scratchpad in \(.applicationName)", "Capture in \(.applicationName)"],
            shortTitle: "Add to Scratchpad", systemImageName: "square.and.pencil")
        AppShortcut(
            intent: NewNote(), phrases: ["New note in \(.applicationName)", "Make a note in \(.applicationName)"],
            shortTitle: "New Note", systemImageName: "note.text")
        AppShortcut(
            intent: SaveLink(), phrases: ["Save a link in \(.applicationName)", "Save a link to \(.applicationName)"],
            shortTitle: "Save Link", systemImageName: "bookmark")
        AppShortcut(
            intent: NewPost(), phrases: ["New post in \(.applicationName)", "Start a post in \(.applicationName)"],
            shortTitle: "New Post", systemImageName: "doc.badge.plus")
        AppShortcut(
            intent: OpenItem(), phrases: ["Open something in \(.applicationName)"],
            shortTitle: "Open", systemImageName: "arrow.up.forward.app")
    }
}
