#if os(macOS)
    import OmasivInbox
    import OmasivKit

    /// The capture window (ADR 0261).
    extension AppModel: CaptureHost {
        /// Takes the user's key, which then works while the app runs, also without a window.
        public func startCapturing() { capture.start(CapturePanel(model: self)) }

        @discardableResult
        func addToScratchpad(_ text: String) throws -> Task<Void, Never> {
            guard let item = SharedItem(.scratchpad, of: SharedContent(text: text)) else { return Task {} }
            return try addToInbox(item)
        }
    }
#endif
