#if os(macOS)
    import AppKit
    import OmasivEditor
    import OmasivKit
    import SwiftUI
    import Testing

    @testable import OmasivUI

    @MainActor @Observable private final class OpenPage {
        var path: String?
        var text = "Intro\n\n# One\nsync one\n\n# Two\nsync two\n"
        let panel = PostPanel(
            site: Site(name: "blog", url: "https://example.com/a/blog.git"), editor: MarkdownEditorController())
    }

    /// A post opened over its list, beside its sidebar, as `SitesHome` has them.
    private struct Window: View {
        @Bindable var page: OpenPage

        var body: some View {
            NavigationSplitView {
                PostSidebar(panel: page.panel)
            } detail: {
                NavigationStack {
                    Text("The list").navigationDestination(item: $page.path) { _ in
                        MarkdownEditor(
                            text: $page.text, theme: .app(.shared, size: .large), controller: page.panel.editor, bar: .window)
                    }
                }
            }
        }
    }

    /// In a sidebar, a list whose selection changes makes the system close the page beside it.
    @Suite("The sidebar leaves the post open", .serialized)
    @MainActor
    struct SidebarKeepsThePostTests {
        private func opened(_ view: PostPanel.View) async throws -> (OpenPage, NSWindow) {
            let page = OpenPage()
            let text = page.text
            let entry = Entry(
                ref: EntryRef(collection: "posts", path: "a.md"), slug: "a", fieldsJSON: "{}", keys: [], body: text,
                format: "md", source: "published", base: "b", readOnly: false, readOnlyReason: "", pending: "", locked: [])
            page.panel.draft = PostDraft(entry: entry, fields: []) { _, _, _, _, _ in
                Saved(draft: "d", rev: "b", changed: true, path: "")
            }
            page.panel.view = view
            // Never on a screen.
            let window = NSWindow(
                contentRect: CGRect(x: -4000, y: -4000, width: 1000, height: 600), styleMask: [.titled, .resizable],
                backing: .buffered, defer: false)
            window.isReleasedWhenClosed = false
            window.contentViewController = NSHostingController(rootView: Window(page: page))
            window.setContentSize(CGSize(width: 1000, height: 600))
            window.orderBack(nil)
            try await settle()
            page.path = "a.md"
            try await settle()
            return (page, window)
        }

        private func settle() async throws { try await Task.sleep(for: .milliseconds(500)) }

        @Test func whileFinding() async throws {
            let (page, window) = try await opened(.find)
            defer { window.close() }
            let search = page.panel.editor.search
            search.query = "sync"
            try await settle()
            #expect(search.matches.count == 2 && search.current == 0)
            #expect(page.path == "a.md")
            search.move(by: 1)
            try await settle()
            #expect(search.current == 1 && page.path == "a.md")
            search.query = "nothing"
            try await settle()
            #expect(page.path == "a.md")
        }

        @Test func whileReadingTheOutline() async throws {
            let (page, window) = try await opened(.outline)
            defer { window.close() }
            for line in [4, 7, 1] {
                page.panel.editor.reveal(line: line)
                try await settle()
                #expect(page.panel.editor.cursorLine == line)
                #expect(page.path == "a.md", "line \(line)")
            }
        }
    }
#endif
