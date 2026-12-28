#if os(macOS)
    import AppKit
    import OmasivEditor
    import SwiftUI

    /// The small window over any app. It takes the keyboard and leaves the app under it in front, so that a full-screen app stays
    /// (ADR 0261).
    @MainActor
    final class CapturePanel: CaptureWindow {
        private weak var model: AppModel?
        private var panel: KeyPanel?
        private var quitting: (any NSObjectProtocol)?

        init(model: AppModel) {
            self.model = model
            quitting = NotificationCenter.default.addObserver(
                forName: NSApplication.willTerminateNotification, object: nil, queue: .main
            ) { [weak model] _ in
                MainActor.assumeIsolated { model?.capture.keep() }
            }
        }

        func show() {
            guard let model else { return }
            let panel = panel ?? make(model)
            self.panel = panel
            panel.makeKeyAndOrderFront(nil)
        }

        func close() {
            panel?.orderOut(nil)
            // The next one starts with its cursor at the end of the text, on the screen that is used then.
            panel?.contentViewController = nil
            panel = nil
        }

        func make(_ model: AppModel) -> KeyPanel {
            let host = NSHostingController(rootView: CaptureForm(model: model))
            host.sizingOptions = .preferredContentSize
            // The hidden title bar takes no room.
            host.safeAreaRegions = []
            let panel = KeyPanel(
                contentRect: .zero, styleMask: [.titled, .closable, .fullSizeContentView, .nonactivatingPanel],
                backing: .buffered, defer: true)
            panel.contentViewController = host
            panel.title = "Capture"
            panel.titleVisibility = .hidden
            panel.titlebarAppearsTransparent = true
            for button in [NSWindow.ButtonType.closeButton, .miniaturizeButton, .zoomButton] {
                panel.standardWindowButton(button)?.isHidden = true
            }
            panel.level = .floating
            panel.collectionBehavior = [.canJoinAllSpaces, .fullScreenAuxiliary]
            panel.hidesOnDeactivate = false
            // It also shows while the app is hidden.
            panel.canHide = false
            panel.isMovableByWindowBackground = true
            panel.isReleasedWhenClosed = false
            panel.onClose = { [weak model] in model?.capture.close() }
            panel.setContentSize(host.view.fittingSize)
            panel.center()
            return panel
        }
    }

    final class KeyPanel: NSPanel {
        var onClose: () -> Void = {}

        override var canBecomeKey: Bool { true }
        // The app's one window is its main one, also for the notifications (ADR 0259).
        override var canBecomeMain: Bool { false }
        override func cancelOperation(_ sender: Any?) { onClose() }
        /// ⌘W.
        override func performClose(_ sender: Any?) { onClose() }
    }

    /// The Scratchpad's editor for one thought.
    private struct CaptureForm: View {
        let model: AppModel
        @State private var editor = MarkdownEditorController()
        @Environment(\.dynamicTypeSize) private var typeSize

        private var desk: CaptureDesk { model.capture }

        var body: some View {
            VStack(spacing: 0) {
                MarkdownEditor(
                    text: Binding(get: { desk.text }, set: { desk.text = $0 }), prompt: "Think out loud…",
                    theme: .app(model.appearance, size: typeSize), controller: editor, bar: .top
                )
                .frame(height: 200)
                // Over the foot of the text, so that nothing moves.
                .overlay(alignment: .bottom) {
                    if let problem = desk.problem { StatusNote(text: problem, isProblem: true).padding(12) }
                }
            }
            .formSheet(
                title: "Scratchpad", onClose: { desk.close() },
                action: FormSheetAction(
                    title: "Add", isEnabled: desk.canAdd, shortcut: KeyboardShortcut(.return, modifiers: .command)
                ) { desk.add() }
            )
            .tint(Palette.accent)
            .onAppear { editor.focus() }
        }
    }
#endif
