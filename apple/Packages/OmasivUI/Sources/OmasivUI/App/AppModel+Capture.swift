#if os(macOS)
    import OmasivInbox
    import OmasivKit

    /// The capture window (ADR 0261).
    extension AppModel: CaptureHost {
        /// Takes the user's key, which then works while the app runs, also without a window.
        public func startCapturing() { capture.start(CapturePanel(model: self)) }

        /// It goes through the inbox, so that it waits there when it can't be added now.
        @discardableResult
        func addToScratchpad(_ text: String) throws -> Task<Void, Never> {
            guard let shareInbox else {
                throw OmasivError(
                    code: "library", message: "This build can't capture, because it has no shared folder.")
            }
            guard let item = SharedItem(.scratchpad, of: SharedContent(text: text)) else { return Task {} }
            try shareInbox.add(item)
            return Task {
                await untilLoaded()
                await takeSharedItems()
            }
        }
    }
#endif
