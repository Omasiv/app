import Foundation
import Observation
import OmasivKit
import OmasivSync

/// Decides when What's New is shown, and looks for a newer direct download (ADR 0272).
@MainActor
@Observable
final class ReleaseDesk {
    /// What the What's New sheet shows. Nil while it is closed.
    var whatsNew: WhatsNew.Entry?
    private var check: UpdateCheck?
    private var dismissed: String?
    private var skipsCheck: Bool

    /// The full version, such as 0.1.0-beta.3. Empty in a build that is not a release.
    @ObservationIgnored let version: String
    @ObservationIgnored private let reader: any ReleaseReader
    @ObservationIgnored private let entries: [WhatsNew.Entry]
    @ObservationIgnored private let isDirectDownload: Bool
    @ObservationIgnored private let settings: DeviceSettingsStore
    @ObservationIgnored private let isOnline: @Sendable () async -> Bool
    @ObservationIgnored private var isLooking = false

    static let every: TimeInterval = 24 * 3600

    init(
        reader: any ReleaseReader, version: String, isDirectDownload: Bool, file: URL,
        entries: [WhatsNew.Entry] = WhatsNew.entries, isOnline: @escaping @Sendable () async -> Bool = { true }
    ) {
        self.reader = reader
        self.entries = entries
        self.version = version
        self.isDirectDownload = isDirectDownload
        self.isOnline = isOnline
        settings = DeviceSettingsStore(file: file)
        let saved = try? settings.load()
        check = saved?.updateCheck
        dismissed = saved?.updateDismissed
        skipsCheck = saved?.skipsUpdateCheck == true
    }

    /// The Mac's direct download is the one build that nothing else updates.
    static var isDirectDownload: Bool {
        #if os(macOS)
            !AppDistribution.isSandboxed
        #else
            false
        #endif
    }

    // MARK: What's New

    /// Shows what an update brought, once the sites are there. A first install has none, and an open post is not covered: the
    /// sheet waits for another time.
    func started(hasSites: Bool, isWriting: Bool) {
        guard !version.isEmpty, whatsNew == nil else { return }
        guard hasSites else { return didShowWhatsNew() }
        let seen = (try? settings.load())?.versionSeen
        guard !isWriting, seen != version, let place = entries.firstIndex(where: { $0.version == version }) else { return }
        // They are newest first, so a version seen that is above this one is newer.
        if let last = entries.firstIndex(where: { $0.version == seen }), last < place { return }
        whatsNew = entries[place]
    }

    /// The sheet is on the screen, so it does not come again for this version.
    func didShowWhatsNew() {
        let version = version
        try? settings.change { $0.versionSeen = version }
    }

    // MARK: The update

    var canCheck: Bool { isDirectDownload && !version.isEmpty }

    /// It holds also when it can't be saved, and is then gone at the next start.
    var checksForUpdates: Bool {
        get { !skipsCheck }
        set {
            skipsCheck = !newValue
            try? settings.change { $0.skipsUpdateCheck = newValue ? nil : true }
            if newValue { Task { await look() } }
        }
    }

    /// The newer version to tell the user of.
    var update: ReleaseUpdate? {
        guard canCheck, checksForUpdates, let check, check.by == version, !check.version.isEmpty, check.version != dismissed
        else { return nil }
        return ReleaseUpdate(version: check.version, download: check.download, page: check.page)
    }

    func dismissUpdate() {
        guard let update else { return }
        dismissed = update.version
        try? settings.change { $0.updateDismissed = update.version }
    }

    /// Asks when the last time is a day ago. A failed check says nothing, and keeps what an earlier one found.
    func look(now: Date = Date()) async {
        guard canCheck, checksForUpdates, !isLooking else { return }
        let last = check.flatMap { $0.by == version ? $0 : nil }
        // A clock that was set back must not stop the checks.
        if let last, (0..<Self.every).contains(now.timeIntervalSince(last.at)) { return }
        isLooking = true
        defer { isLooking = false }
        guard await isOnline() else { return }
        var made = last ?? UpdateCheck(by: version, at: now)
        made.at = now
        if let found = try? await reader.releaseUpdate(current: version) {
            made = UpdateCheck(by: version, at: now, version: found.version, download: found.download, page: found.page)
        }
        check = made
        try? settings.change { $0.updateCheck = made }
    }
}
