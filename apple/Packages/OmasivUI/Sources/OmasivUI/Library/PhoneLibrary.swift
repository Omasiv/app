import OmasivKit
import SwiftUI

/// The Library on the phone and the Duo (ADR 0168). It starts with its lists, as the Reader starts with its feeds, and a
/// list slides in over them without the tabs. It opens on its lists (ADR 0264).
struct PhoneLibrary: View {
    let model: AppModel
    @Binding var section: LibrarySection
    @State private var path: [LibrarySection] = []
    @State private var hasStarted = false
    @Environment(MenuBoard.self) private var menus: MenuBoard?

    private var isSet: Bool { model.repositories[.library]?.isSet == true }

    var body: some View {
        NavigationStack(path: $path) {
            Group {
                if isSet {
                    LibraryLists(model: model) { open($0) }
                } else {
                    // Setting up the Library is on the list's page, as before.
                    LibraryView(model: model, section: $section)
                }
            }
            .navigationDestination(for: LibrarySection.self) { shown in
                LibraryView(model: model, section: $section[showing: shown])
                    #if os(iOS)
                        .toolbar(.hidden, for: .tabBar)
                    #endif
            }
        }
        .task(id: isSet) {
            guard isSet, !hasStarted else { return }
            hasStarted = true
            // What a menu item asked for before this page was there.
            if let section = menus?.request?.section { open(section) }
        }
        // A menu item starts something in a list, which takes it once it is open (ADR 0236).
        .onChange(of: menus?.request) { _, request in
            if isSet, let section = request?.section { open(section) }
        }
    }

    private func open(_ shown: LibrarySection) {
        section = shown
        path = [shown]
    }
}

/// The Library's lists, with how many each has.
struct LibraryLists: View {
    let model: AppModel
    let onOpen: (LibrarySection) -> Void

    var body: some View {
        List {
            Section {
                ForEach(LibrarySection.allCases) { section in
                    ListHomeRow(title: section.title, symbol: section.symbol, count: count(section)) { onOpen(section) }
                }
            }
        }
        .listRowBackground(Palette.sunk)
        .scrollContentBackground(.hidden)
        .syncBubble(model: model, kind: .library)
        .background(Palette.page.ignoresSafeArea())
        .navigationTitle("Library")
        .toolbar {
            ToolbarItem(placement: .primaryAction) { RepositorySyncButton(model: model, kind: .library) }
        }
        .task {
            await model.readLibrary()
            await model.readLibraryPictures()
        }
    }

    private func count(_ section: LibrarySection) -> Int? {
        switch section {
        case .links: model.savedItems?.count
        case .notes: model.notes?.count
        case .maps: model.maps?.count
        case .media: model.libraryPictures?.count
        }
    }
}

extension LibrarySection {
    /// The list a page was opened with. Not a binding made from closures: see `SitesHome`'s.
    fileprivate subscript(showing shown: LibrarySection) -> LibrarySection {
        get { shown }
        set { self = newValue }
    }
}
