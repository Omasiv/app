#if os(macOS)
    import AppKit
    import Carbon.HIToolbox
    import OmasivSync

    /// Holds one key for the whole system. It needs no permission (ADR 0261).
    @MainActor
    final class SystemHotKeys: HotKeys {
        /// One for the app, as the system calls a function that can't hold anything.
        static let shared = SystemHotKeys()

        var onPress: () -> Void = {}
        private var held: EventHotKeyRef?
        private var isListening = false

        private init() {}

        func hold(_ key: CaptureKey) throws(HotKeyRefusal) {
            letGo()
            guard !Self.isSystems(key) else { throw .system }
            listen()
            let id = EventHotKeyID(signature: 0x4F4D_4356, id: 1)
            // Exclusive, because only then does the system tell of another app that holds it.
            let status = RegisterEventHotKey(
                key.code, key.modifiers, id, GetApplicationEventTarget(), OptionBits(kEventHotKeyExclusive), &held)
            guard status == noErr, held != nil else {
                held = nil
                throw .taken
            }
        }

        func letGo() {
            if let held { UnregisterEventHotKey(held) }
            held = nil
        }

        private func listen() {
            guard !isListening else { return }
            var pressed = EventTypeSpec(eventClass: OSType(kEventClassKeyboard), eventKind: UInt32(kEventHotKeyPressed))
            let status = InstallEventHandler(
                GetApplicationEventTarget(),
                { _, _, _ in
                    // The system calls it on the main thread.
                    MainActor.assumeIsolated { SystemHotKeys.shared.onPress() }
                    return noErr
                }, 1, &pressed, nil, nil)
            isListening = status == noErr
        }

        /// Whether it is one of the shortcuts in the system's keyboard settings.
        private static func isSystems(_ key: CaptureKey) -> Bool {
            var list: Unmanaged<CFArray>?
            guard CopySymbolicHotKeys(&list) == noErr, let all = list?.takeRetainedValue() as? [[String: Any]] else {
                return false
            }
            return all.contains {
                $0[kHISymbolicHotKeyEnabled] as? Bool == true
                    && $0[kHISymbolicHotKeyCode] as? UInt32 == key.code
                    && $0[kHISymbolicHotKeyModifiers] as? UInt32 == key.modifiers
            }
        }
    }

    extension CaptureKey {
        /// The key that was pressed, with what is on it without the held keys.
        init?(_ event: NSEvent) {
            guard
                let label = Self.label(
                    code: Int(event.keyCode), characters: event.characters(byApplyingModifiers: []) ?? "")
            else { return nil }
            let held: [(NSEvent.ModifierFlags, Int)] = [
                (.control, controlKey), (.option, optionKey), (.shift, shiftKey), (.command, cmdKey),
            ]
            let modifiers = held.filter { event.modifierFlags.contains($0.0) }.reduce(0) { $0 | $1.1 }
            self.init(code: UInt32(event.keyCode), modifiers: UInt32(modifiers), label: label)
        }
    }
#endif
