#if os(macOS)
    import Carbon.HIToolbox
    import Foundation
    import Observation
    import OmasivKit
    import OmasivSync

    /// Why a key can't be had.
    enum HotKeyRefusal: Error {
        /// The system uses it, such as for Spotlight.
        case system
        case taken
    }

    /// The system's keys that work in every app.
    @MainActor
    protocol HotKeys: AnyObject {
        var onPress: () -> Void { get set }
        /// Takes the key in place of the one that is held.
        func hold(_ key: CaptureKey) throws(HotKeyRefusal)
        func letGo()
    }

    @MainActor
    protocol CaptureWindow: AnyObject {
        /// Opens it, or gives it the keyboard when it is open.
        func show()
        func close()
    }

    @MainActor
    protocol CaptureHost: AnyObject {
        /// Keeps the text for the Scratchpad, and starts to add it.
        @discardableResult
        func addToScratchpad(_ text: String) throws -> Task<Void, Never>
    }

    /// The capture window's text and the key that opens it (ADR 0261).
    @MainActor
    @Observable
    final class CaptureDesk {
        /// What is being written. It stays until it is added, also over a quit.
        var text: String { didSet { if text != oldValue { keepSoon() } } }
        /// Why the text could not be added or kept.
        private(set) var problem: String?
        private(set) var key: CaptureKey?
        /// Why a key could not be had.
        private(set) var keyProblem: String?
        private(set) var isRecording = false
        @ObservationIgnored weak var host: (any CaptureHost)?
        @ObservationIgnored private var window: (any CaptureWindow)?
        @ObservationIgnored private let hotKeys: any HotKeys
        @ObservationIgnored private let settings: DeviceSettingsStore
        @ObservationIgnored private let file: URL
        @ObservationIgnored private var keeping: Task<Void, Never>?

        /// - Parameter folder: where the shell keeps its files on this device.
        init(hotKeys: any HotKeys, folder: URL) {
            self.hotKeys = hotKeys
            settings = DeviceSettingsStore(file: folder.appendingPathComponent("device-settings.json"))
            file = folder.appendingPathComponent("capture.txt")
            key = (try? settings.load())?.captureKey
            text = (try? String(contentsOf: file, encoding: .utf8)) ?? ""
        }

        /// Takes the user's key. From then on it opens the window.
        func start(_ window: any CaptureWindow) {
            self.window = window
            hotKeys.onPress = { [weak self] in self?.window?.show() }
            holdKey()
        }

        // MARK: The text

        var canAdd: Bool { !text.trimmed.isEmpty }

        func add() {
            guard canAdd, let host else { return }
            do {
                try host.addToScratchpad(text.trimmed)
            } catch {
                problem = AppModel.describe(error)
                return
            }
            text = ""
            close()
        }

        func close() {
            problem = nil
            keep()
            window?.close()
        }

        private func keepSoon() {
            guard keeping == nil else { return }
            keeping = Task { [weak self] in
                try? await Task.sleep(for: .milliseconds(500))
                if !Task.isCancelled { self?.keep() }
            }
        }

        /// Writes the text to this device now.
        func keep() {
            keeping?.cancel()
            keeping = nil
            do {
                if text.isEmpty {
                    if FileManager.default.fileExists(atPath: file.path) {
                        try FileManager.default.removeItem(at: file)
                    }
                    return
                }
                try FileManager.default.createDirectory(
                    at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
                try Data(text.utf8).write(to: file, options: .atomic)
            } catch {
                problem = "Your text could not be kept on this Mac: \(AppModel.describe(error))"
            }
        }

        // MARK: The key

        /// The key rests while another is recorded, so that pressing it does not open the window.
        func startRecording() {
            keyProblem = nil
            isRecording = true
            hotKeys.letGo()
        }

        func stopRecording() {
            guard isRecording else { return }
            isRecording = false
            holdKey()
        }

        func record(_ new: CaptureKey) {
            guard new.modifiers & UInt32(cmdKey | controlKey) != 0 else {
                keyProblem = "Hold ⌘ or ⌃ with the key."
                return
            }
            isRecording = false
            do {
                try hotKeys.hold(new)
                try settings.change { $0.captureKey = new }
                key = new
                keyProblem = nil
            } catch {
                holdKey()
                keyProblem = Self.words(error, new)
            }
        }

        func clear() {
            do {
                try settings.change { $0.captureKey = nil }
            } catch {
                keyProblem = AppModel.describe(error)
                return
            }
            hotKeys.letGo()
            key = nil
            keyProblem = nil
        }

        private func holdKey() {
            guard let key else { return hotKeys.letGo() }
            do {
                try hotKeys.hold(key)
            } catch {
                keyProblem = Self.words(error, key)
            }
        }

        private static func words(_ error: any Error, _ key: CaptureKey) -> String {
            switch error as? HotKeyRefusal {
            case .system: "macOS uses \(key.title) itself. Choose another key."
            case .taken: "Another app holds \(key.title). Choose another key."
            case nil: AppModel.describe(error)
            }
        }
    }

    extension CaptureKey {
        /// The key as the menus show it.
        var title: String {
            let held = [(controlKey, "⌃"), (optionKey, "⌥"), (shiftKey, "⇧"), (cmdKey, "⌘")]
            return held.filter { modifiers & UInt32($0.0) != 0 }.map(\.1).joined() + label
        }

        /// What to call a key. Nil for one with nothing to show, such as a dead key.
        static func label(code: Int, characters: String) -> String? {
            if let name = names[code] { return name }
            let text = characters.trimmed.uppercased()
            return text.isEmpty ? nil : text
        }

        private static let names: [Int: String] = {
            let functionKeys = [
                kVK_F1, kVK_F2, kVK_F3, kVK_F4, kVK_F5, kVK_F6, kVK_F7, kVK_F8, kVK_F9, kVK_F10, kVK_F11, kVK_F12,
                kVK_F13,
                kVK_F14, kVK_F15, kVK_F16, kVK_F17, kVK_F18, kVK_F19, kVK_F20,
            ]
            var names = [
                kVK_Space: "Space", kVK_Return: "↩", kVK_ANSI_KeypadEnter: "⌤", kVK_Tab: "⇥", kVK_Delete: "⌫",
                kVK_ForwardDelete: "⌦", kVK_Escape: "⎋", kVK_LeftArrow: "←", kVK_RightArrow: "→", kVK_UpArrow: "↑",
                kVK_DownArrow: "↓", kVK_Home: "↖", kVK_End: "↘", kVK_PageUp: "⇞", kVK_PageDown: "⇟",
            ]
            for (index, code) in functionKeys.enumerated() { names[code] = "F\(index + 1)" }
            return names
        }()
    }
#endif
