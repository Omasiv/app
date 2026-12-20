import Foundation

/// What a page that lists accounts with keys depends on. A change in either reads the page again.
struct KeyInputs<Record: Equatable>: Equatable {
    let records: [Record]
    let iCloudSync: Bool
}

extension AppModel {
    /// Reads the keychain again every few seconds, until no key is missing or the page closes. iCloud Keychain does not say
    /// when a key arrives. With sync off no key can arrive, and nothing is read.
    func lookForKeys(
        every interval: Duration, while isMissing: () -> Bool, read: () async -> Void
    ) async {
        while iCloudSync, !Task.isCancelled, isMissing() {
            do { try await Task.sleep(for: interval) } catch { return }
            await read()
        }
    }
}
