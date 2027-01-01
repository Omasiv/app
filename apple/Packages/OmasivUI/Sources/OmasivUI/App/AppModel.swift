import Foundation
import OSLog
import Observation
import OmasivInbox
import OmasivKit
import OmasivSync

/// The app's state: the accounts and sites on this device, kept in step with the user's other devices through iCloud
/// (ADR 0099), and the calls that change them.
@MainActor
@Observable
public final class AppModel {
    public private(set) var sites: [Site] = []
    /// A note about the sign-in sync that did not finish. It is information, not a failure: the sites still sync (ADR 0121).
    public private(set) var signInNote: String?
    public private(set) var accounts: [SyncedAccount] = []
    /// The deploy tokens the user has added, by host and then label (ADR 0126).
    public private(set) var deployTokens: [SyncedDeployToken] = []
    /// The accounts on the services a site can use (ADR 0128).
    public private(set) var services: [SyncedServiceAccount] = []
    /// Posts whose Standard.site record is waiting after a publish, by site and path, with why (ADR 0207). Kept on
    /// this device across restarts (ADR 0209): the post's Standard.site card says so, and writes it again.
    var recordsWaiting: [String: String] = [:] {
        didSet { if loaded { writeRecordsWaiting() } }
    }
    /// A page on screen has edits not yet saved (ADR 0213): leaving it asks first. Set by `.leaveGuard`.
    var unsavedEdits = false
    /// The check of each site's links to other sites (ADR 0231). Kept here, so that one goes on when its page closes.
    @ObservationIgnored private var linkChecks: [UUID: SiteLinkCheck] = [:]

    func linkCheck(for site: Site) -> SiteLinkCheck {
        if let found = linkChecks[site.id] { return found }
        let made = SiteLinkCheck(
            file: shellFolder.appendingPathComponent("link-checks", isDirectory: true)
                .appendingPathComponent("\(site.id.uuidString).json"),
            read: { [client] in try await client.siteLinks(site, results: $0, ignored: $1) },
            ask: { [client] in try await client.checkLinks($0) }, isOnline: isOnline)
        linkChecks[site.id] = made
        return made
    }

    /// The collections pinned on this device, also those of sites that are not on it now (ADR 0244).
    private(set) var collectionPins: [CollectionPin] = []
    /// A post of another site to go to: the copy just made there (ADR 0230). The main screen opens it and clears this.
    var postToOpen: PostToOpen?
    /// Where Spotlight or a shortcut leads (ADR 0283, 0284). The main screen goes there and clears this.
    var systemPlace: SystemPlace?
    /// What the system's search has of the user's writing.
    let spotlight: SpotlightDesk
    /// What the widgets show (ADR 0285).
    let widgets: WidgetDesk
    /// The Reader's read marks on the user's other devices (ADR 0286).
    let readMarks: ReadMarksDesk
    @ObservationIgnored var lastLink: (url: URL, at: Date)?
    /// A widget asked for the Scratchpad: it opens with the cursor in its text, and clears this.
    var startsWriting = false
    /// Where the Library and the Reader are on this device (ADR 0131). Filled by readRepositories().
    var repositories: [AccountRepository: RepositoryStatus] = [:]
    /// Where the user last chose to keep them, on this device or another.
    private(set) var repositoryChoices: [SyncedRepository] = []
    /// What is running now for each, such as "Downloading".
    var repositoryWork: [AccountRepository: String] = [:]
    var repositoryProblems: [AccountRepository: String] = [:]
    /// The files changed on two devices, for the user to choose from. Nothing is sent until they have.
    var repositoryConflicts: [AccountRepository: SyncState] = [:]
    /// Another device sent changes since this one last synced, as the remote said when last asked (ADR 0169).
    var repositoryIncoming: [AccountRepository: Bool] = [:]
    /// When the remote was last asked, so that it is asked at most every few minutes.
    var repositoryChecked: [AccountRepository: Date] = [:]
    /// The links saved in the Library, newest first (ADR 0132). Nil until they have been read.
    var savedItems: [SavedItemSummary]?
    /// Why the saved links could not be read, or why one that was being saved was not.
    var savedProblem: String?
    /// The links whose pages are being read now.
    var savingLinks = 0
    /// Links from other apps that are not in the Library yet, newest first (ADR 0139).
    var waitingItems: [SharedItem] = []
    @ObservationIgnored var isTakingItems = false
    let shareInbox: ShareInbox?
    /// Files that other apps shared to a site (ADR 0262).
    let fileShares: FileShares
    let isOnline: @Sendable () async -> Bool
    /// The notes in the Library with their text, newest first (ADR 0135). Nil until they have been read.
    var notes: [Note]?
    /// The Library's pictures, newest first (ADR 0167). Nil until read.
    var libraryPictures: [LibraryPicture]?
    var scratchpad: Note?
    /// The files among the notes that are not notes.
    var noteProblems: [NoteDiagnostic] = []
    /// The notes that are open, and the ones whose text could not be saved.
    var noteSessions: [NoteSession] = []
    @ObservationIgnored var hasReadDrafts = false
    /// The maps in the Library, newest first (ADR 0141). Nil until they have been read.
    var maps: [MapSummary]?
    /// The posts made from ideas since the app started, by where they were started from: a page that is built again, as
    /// when the Duo is opened, opens the post and does not start another (ADR 0251).
    @ObservationIgnored var startedPosts: [IdeaDraft: String] = [:]
    private var mapFilters: [String: MapFilter] = [:]
    /// The small map in a map's corner, on the Mac and the iPad.
    private(set) var showsMinimap = true
    /// The Bluesky account the user chose to answer with in the Reader, on this device (ADR 0254).
    private(set) var answersAs = ""
    /// The folders among the maps that are not maps.
    var mapProblems: [MapDiagnostic] = []
    /// Goes up whenever the saved links were read, so that an open one is read again.
    var savedRevision = 0
    /// Said on the accounts page after signing in to another account than the one meant (ADR 0125).
    private(set) var accountNote: String?
    /// Each site's counts, from its overview on this device. Filled by refreshHealth().
    public var health: [UUID: SiteHealth] { healthReader.health }
    /// Each site's last deploy on the publish branch. A page that shows it uses `readsDeploys` to have it read.
    public var deploy: [UUID: DeployHealth] { healthReader.deploy }
    /// Reads the list's counts and deploys (see SiteHealthReader).
    private var healthReader: SiteHealthReader!

    /// Reads each site's overview from this device, and with includeDeploy also each deploy host's last build (ADR 0103).
    public func refreshHealth(includeDeploy: Bool = false) async {
        await healthReader.refresh(sites: sites, includeDeploy: includeDeploy)
        healthRefreshes += 1
    }

    /// Asks the deploy hosts for what is not known or is some minutes old (ADR 0238).
    func readDeploys(of sites: [Site]) async { await healthReader.readDeploys(of: sites) }

    #if os(macOS)
        /// The live preview (ADR 0267); nil where the app can't run one.
        let sitePreview: SitePreview?
    #endif

    /// Counts the sites list's refreshes, so an open Health or Deploys page reads again with it (ADR 0176).
    public private(set) var healthRefreshes = 0

    /// This device's saves, publishes and syncs, oldest first (ADR 0104), each under its site's current id.
    public private(set) var activity: [ActivityEvent] = []
    /// The events as the log holds them. An event from before ADR 0109 has its site's old, random id.
    private var loggedActivity: [ActivityEvent] = [] {
        didSet { activity = withCurrentSiteIDs(loggedActivity) }
    }
    /// False until the state has been read and merged with iCloud.
    public private(set) var loaded = false {
        didSet {
            guard loaded else { return }
            for one in waitingForLoad { one.resume() }
            waitingForLoad = []
        }
    }
    @ObservationIgnored private var waitingForLoad: [CheckedContinuation<Void, Never>] = []

    /// Waits until the sites have been read.
    func untilLoaded() async {
        if !loaded { await withCheckedContinuation { waitingForLoad.append($0) } }
    }
    public private(set) var problem: String?
    /// True when this device's own list could not be read. A failed iCloud sync does not set it.
    public private(set) var stateUnreadable = false
    /// The sites being fetched now, so every screen can hold back a second fetch (ADR 0123).
    public internal(set) var fetching: Set<UUID> = []
    /// Each site's sync, as its button shows it (ADR 0220).
    var siteSyncs: [UUID: SiteSync] = [:]
    /// True while the sites list syncs every site (ADR 0239).
    var isSyncingSites = false
    /// When each site's host was last asked from the sites list whether it has something new.
    @ObservationIgnored var siteChecked: [UUID: Date] = [:]
    /// The posts open for editing, saved before their site syncs.
    @ObservationIgnored var openPosts: [OpenPost] = []
    /// How often each site's contents changed under an open page: a download, a sync, or its collections' settings. The
    /// sidebar reads the site again when its number changes.
    var siteContents: [UUID: Int] = [:]

    public let credentials: CredentialStore
    public let signIn: SignInClient
    public let client: SiteClient
    var state = DeviceState()
    private let deviceStore: DeviceStateStore
    private let namespace: String
    /// The key-value store the state used before CloudKit (ADR 0122). Read once, to bring the list over.
    private let legacyKeyValues: KeyValueBacking?
    /// Whether this device syncs through iCloud (ADR 0110). Off until the device has decided.
    public private(set) var iCloudSync = false
    /// When this device last merged with iCloud. Nil while sync is off or before the first merge (ADR 0112).
    public private(set) var lastSynced: Date?
    /// True while a sync with iCloud is running, so the settings page can show progress (ADR 0122).
    public private(set) var isSyncing = false
    /// The first merge with iCloud since the app started is running. The saved sites may already show.
    private var isOpening = false
    /// The accounts whose own sign-in has been found on this device, so it is not looked for again (ADR 0125).
    private var ownSignIns: Set<UUID> = []
    /// The hosts whose old deploy token has its record, so it is not looked for again (ADR 0126).
    private var movedDeployTokens: Set<DeployHost> = []
    private let deployHosts: any DeployHostReader
    let serviceReader: any ServiceReader
    let repositoryKeeper: any RepositoryKeeper
    let savedKeeper: any SavedItemKeeper
    let noteKeeper: any NoteKeeper
    /// The pictures of notes, from the Library (ADR 0166).
    @ObservationIgnored private(set) lazy var notePictures = NotePictures.store(noteKeeper)
    let mapKeeper: any MapKeeper
    let conversationKeeper: any ConversationKeeper
    let myPostsKeeper: any MyPostsKeeper
    /// What the user's own accounts posted (ADR 0255).
    @ObservationIgnored private(set) lazy var myPosts: MyPostsModel = {
        let file = settingsFile
        let filter = (try? DeviceSettingsStore(file: file).load())?.myPosts ?? MyPostsFilter()
        return MyPostsModel(app: self, filter: filter) { new in
            try? DeviceSettingsStore(file: file).change { $0.myPosts = new == MyPostsFilter() ? nil : new }
        }
    }()
    /// The post the editor asks My Posts to show.
    var myPostToOpen: MyPostSubject?
    /// The site whose Deploys a notification asks for, where they are a page of its overview.
    var deploysToOpen: UUID?
    /// One call at a time uses an account (ADR 0254).
    let accountQueue = AccountQueue()
    /// The replies that are written and not sent (ADR 0278).
    @ObservationIgnored private(set) lazy var replyDrafts = ReplyDrafts(
        folder: shellFolder.appendingPathComponent("reply-drafts", isDirectory: true))
    /// The posts in the lists of people the user follows, which can be liked and answered there (ADR 0279).
    @ObservationIgnored var listedPosts: [ConversationPlace: ConversationModel] = [:]
    /// The Reader's feeds and posts (ADR 0148).
    let reader: ReaderModel
    /// Sends the cross-posts (ADR 0253).
    let outbox: OutboxRunner
    /// What the user is notified of (ADR 0259).
    let notifications: NotificationDesk
    /// What an update brought, and whether there is a newer one (ADR 0272).
    let releases: ReleaseDesk
    #if os(macOS)
        /// What is written over other apps, for the Scratchpad (ADR 0261).
        let capture: CaptureDesk
    #endif
    /// Plays the episodes of podcasts (ADR 0154).
    let player: EpisodePlayer
    /// The sites' icons on this device (ADR 0193).
    let siteIcons: SiteIconStore
    /// The service accounts whose secret is being saved, so that an old removal does not delete it (ADR 0128).
    var savingServices: Set<UUID> = []
    /// Whether this device's sign-ins have moved to iCloud Keychain since the app started or sync was turned on.
    private var sharesSignIns = false
    /// True from when the user turns sync on until the sign-ins have been moved, so that only then a failure is shown.
    private var saysWhenSignInsStay = false
    /// The theme and the palette (ADR 0127).
    public let appearance: Appearance
    private let dataDir: URL
    private let githubAppSlug: String

    /// - Parameters:
    ///   - cloud: where the state is synced: CloudKit for the app, memory for tests (ADR 0122).
    ///   - legacyKeyValues: the iCloud key-value store the app used before CloudKit. Its list is merged once, on the first load.
    ///   - namespace: "" for the release app, "dev" for a debug build (ADR 0097, ADR 0099).
    ///   - deployHosts: who is asked about a deploy token. Nil asks the hosts themselves.
    ///   - services: who is asked about a service account, in the same way.
    ///   - repositories: who keeps the Library and the Reader. Nil keeps them with the core.
    ///   - saved: who keeps the links saved in the Library, in the same way.
    ///   - notes: who keeps its notes, in the same way.
    ///   - maps: who keeps its maps, in the same way.
    ///   - reader: who keeps the Reader's feeds and posts, in the same way.
    ///   - conversations: who reads and sends replies and likes, in the same way.
    ///   - myPosts: who reads what the user's own accounts posted, in the same way.
    ///   - crossPosts: the records of the Outbox the user's devices share. Nil keeps the Outbox on this device.
    ///   - readMarks: the records of the Reader's read marks, in the same way.
    ///   - notifier: the system's notifications. Nil sends none.
    ///   - shareInbox: where other apps' links come in. Nil takes none.
    ///   - fileInbox: where other apps' files for a site come in, in the same way.
    ///   - spotlight: the system's search. Nil gives it nothing.
    ///   - widgets: the system's widgets, and where they read what they show. Nil gives them nothing.
    ///   - isOnline: whether a page can be read now.
    public init(
        dataDir: URL, credentials: CredentialStore, signIn: SignInClient, cloud: StateBacking,
        legacyKeyValues: KeyValueBacking? = nil, namespace: String, githubAppSlug: String = "",
        deployHosts: (any DeployHostReader)? = nil, services: (any ServiceReader)? = nil,
        repositories: (any RepositoryKeeper)? = nil,
        saved: (any SavedItemKeeper)? = nil,
        notes: (any NoteKeeper)? = nil,
        maps: (any MapKeeper)? = nil,
        reader: (any ReaderKeeper)? = nil,
        conversations: (any ConversationKeeper)? = nil,
        myPosts: (any MyPostsKeeper)? = nil,
        crossPosts: (any SharedRecords)? = nil,
        readMarks: (any SharedRecords)? = nil,
        notifier: (any Notifier)? = nil,
        shareInbox: ShareInbox? = nil, fileInbox: FileInbox? = nil,
        spotlight: (any SpotlightIndex)? = nil,
        widgets: (any WidgetCentre)? = nil, widgetStore: WidgetStore? = nil,
        isOnline: @escaping @Sendable () async -> Bool = AppModel.hasNetwork,
        appearance: Appearance = .shared
    ) {
        self.appearance = appearance
        self.shareInbox = shareInbox
        self.fileShares = FileShares(inbox: fileInbox)
        self.isOnline = isOnline
        self.githubAppSlug = githubAppSlug
        self.dataDir = dataDir
        self.credentials = credentials
        self.signIn = signIn
        let client = SiteClient(dataDir: dataDir, credentials: credentials, signIn: signIn)
        self.client = client
        self.deployHosts = deployHosts ?? client
        self.serviceReader = services ?? client
        self.repositoryKeeper = repositories ?? client
        self.savedKeeper = saved ?? client
        self.noteKeeper = notes ?? client
        self.mapKeeper = maps ?? client
        self.conversationKeeper = conversations ?? client
        self.myPostsKeeper = myPosts ?? client
        #if os(iOS)
            let background: (any OutboxBackground)? = OutboxTask.shared
        #else
            let background: (any OutboxBackground)? = nil
        #endif
        self.outbox = OutboxRunner(
            keeper: client, records: crossPosts, background: background,
            device: { OutboxDevice.id(in: dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true)) })
        self.notifications = NotificationDesk(
            notifier: notifier,
            file: dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
                .appendingPathComponent("device-settings.json"))
        self.spotlight = SpotlightDesk(
            index: spotlight, folder: dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true))
        self.widgets = WidgetDesk(
            centre: widgets, store: widgetStore,
            settings: dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
                .appendingPathComponent("device-settings.json"))
        self.releases = ReleaseDesk(
            reader: client, version: AppVersion.full, isDirectDownload: ReleaseDesk.isDirectDownload,
            file: dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
                .appendingPathComponent("device-settings.json"),
            isOnline: isOnline)
        #if os(macOS)
            // The App Store build can't start a program itself (ADR 0267).
            let runner: (any PreviewRunner)? = AppDistribution.isSandboxed ? ScriptPreviewRunner() : LocalPreviewRunner()
            self.sitePreview = runner.map { runner in
                SitePreview(runner: runner, folder: { client.previewFolder(for: $0) }) {
                    try await client.preparePreview($0, collection: $1, path: $2)
                }
            }
            self.capture = CaptureDesk(
                hotKeys: SystemHotKeys.shared,
                folder: dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true))
        #endif
        let readerModel = ReaderModel(keeper: reader ?? client)
        self.reader = readerModel
        let keeper = readerModel.keeper
        self.readMarks = ReadMarksDesk(keeper: keeper, records: readMarks)
        self.player = EpisodePlayer(
            file: dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
                .appendingPathComponent("player.json"),
            chapters: { await EpisodeChapters.read($0, keeper: keeper) }
        ) { post in Task { await readerModel.setRead(post, true) } }
        self.healthReader = SiteHealthReader(client: client)
        self.siteIcons = SiteIconStore(
            folder: dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
                .appendingPathComponent("site-icons", isDirectory: true))
        self.deviceStore = DeviceStateStore(backing: cloud, namespace: namespace)
        self.namespace = namespace
        self.legacyKeyValues = legacyKeyValues
        outbox.host = self
        notifications.host = self
        self.spotlight.read = { [weak self] in await self?.systemItems() }
        self.widgets.read = { [weak self] in await self?.widgetSummary($0, old: $1) }
        self.widgets.colours = { [weak self] in self?.widgetLook ?? .standard }
        self.widgets.refresh = { [weak self] in await self?.refreshWidgetFeeds($0, signsIn: $1) ?? false }
        self.widgets.picture = { await Self.widgetPicture($0) }
        fileShares.host = self
        #if os(macOS)
            capture.host = self
        #endif
        readerModel.onMarks = { [weak self] in self?.readMarks.changed() }
        self.readMarks.isOn = { [weak self] in self?.iCloudSync == true }
        self.readMarks.onArrival = { [weak self] in
            guard let self else { return }
            if self.reader.feeds != nil { await self.reader.read(keepingRead: true) }
            self.widgets.changed(after: .zero)
        }
        readerModel.readFollowing = { [weak self] feed in try await self?.refreshFollowing(feed) ?? true }
        // Read here and not in load(), so that the first screen already has the user's look.
        if let settings = try? DeviceSettingsStore(file: settingsFile).load() {
            appearance.show(settings)
            mapFilters = settings.mapFilters ?? [:]
            showsMinimap = settings.hidesMinimap != true
            answersAs = settings.answersAs ?? ""
        }
    }

    /// What a map leaves out on this device (ADR 0252).
    func mapFilter(_ id: String) -> MapFilter { mapFilters[id] ?? MapFilter() }

    /// It shows also when it can't be saved, and is then gone at the next start.
    func setMapFilter(_ filter: MapFilter, of id: String) {
        guard filter != mapFilter(id) else { return }
        mapFilters[id] = filter.isEmpty ? nil : filter
        let all = mapFilters
        try? DeviceSettingsStore(file: settingsFile).change { $0.mapFilters = all.isEmpty ? nil : all }
    }

    func setMinimap(_ shows: Bool) {
        showsMinimap = shows
        try? DeviceSettingsStore(file: settingsFile).change { $0.hidesMinimap = shows ? nil : true }
    }

    func setAnswersAs(_ identity: String) {
        answersAs = identity
        try? DeviceSettingsStore(file: settingsFile).change { $0.answersAs = identity }
    }

    /// Changes the theme on this device (ADR 0127). Nothing changes when it cannot be saved.
    public func setTheme(_ theme: ThemeMode) throws {
        try changeAppearance { $0.theme = theme.rawValue }
    }

    /// Changes the palette on this device, as `setTheme` does the theme.
    public func setPalette(_ palette: PaletteName) throws {
        try changeAppearance { $0.palette = palette.rawValue }
    }

    /// Changes where the accent comes from (ADR 0274). The colour the user picked is kept.
    public func setAccent(_ accent: AccentChoice) throws {
        try changeAppearance { $0.accent = accent.rawValue }
    }

    /// Takes a colour the user picked, as "#rrggbb".
    public func setAccentColour(_ hex: String) throws {
        guard appearance.accent != .custom || appearance.accentColour != hex else { return }
        try changeAppearance {
            $0.accent = AccentChoice.custom.rawValue
            $0.accentColour = hex
        }
    }

    /// Changes how text is set on this device (ADR 0134), in the same way.
    public func setReading(_ reading: ReadingStyle) throws {
        try changeAppearance { $0.setReading(reading, from: appearance.reading) }
    }

    /// Puts the reading options back. The theme and the palette stay.
    public func resetReading() throws {
        try changeAppearance { $0.resetReading() }
    }

    private func changeAppearance(_ edit: (inout DeviceSettings) -> Void) throws {
        let store = DeviceSettingsStore(file: settingsFile)
        try store.change(edit)
        appearance.show(try store.load())
    }

    /// Keeps changed pins on this device at once, then sends them to the user's other devices (ADR 0245). Nothing changes
    /// when they cannot be saved.
    func keepPins(_ changed: [SyncedPin]) {
        guard !changed.isEmpty else { return }
        let before = state
        for pin in changed { state.upsert(pin) }
        do {
            try writeLocal()
        } catch {
            state = before
            problem = Self.describe(error)
            return
        }
        publish()
        Task {
            do { try await syncNow() } catch { problem = Self.describe(error) }
        }
    }

    /// Moves the pins an earlier build kept in this device's settings to the synced list, once (ADR 0245). They leave the
    /// settings only when the list is saved.
    private func movePinsFromSettings() throws {
        let store = DeviceSettingsStore(file: settingsFile)
        guard let old = (try? store.load())?.collectionPins else { return }
        let now = Date()
        for (place, pin) in old.enumerated() where !state.pins.contains(where: { $0.id == pin.id }) {
            state.upsert(SyncedPin(pin: pin, pinnedAt: now.addingTimeInterval(Double(place) / 1000), updatedAt: now))
        }
        try writeLocal()
        try store.change { $0.collectionPins = nil }
    }

    /// Reads this device's copy and shows it, then merges it with iCloud and publishes the result (ADR 0122). A list
    /// written by an earlier shell build is brought over the first time, if it exists.
    public func load() async {
        isOpening = true
        defer {
            isOpening = false
            isSyncing = false
        }
        loggedActivity = (try? activityLog.load()) ?? []
        recordsWaiting = readRecordsWaiting()
        loadICloudSetting()
        isSyncing = iCloudSync
        // With sync on, the sign-ins move after the first merge (see shareSignIns).
        if !iCloudSync { try? await credentials.setSynchronizable(false) }
        do {
            state = try readLocal() ?? migratedSites()
            stateUnreadable = false
        } catch {
            stateUnreadable = true
            problem = Self.describe(error)
            loaded = true
            return
        }
        do {
            try movePinsFromSettings()
            try migrateLegacyState()
            try await settle()
            // With no sites here, iCloud may still have some, and the onboarding is for a person with none. A site that is
            // about to move to a new id is not opened under its old one.
            loaded = !sites.isEmpty && state.migratingSiteIDs(now: Date()).moves.isEmpty
            try await syncNow()
            try await migrateSiteIDs()
            problem = nil
        } catch {
            problem = Self.describe(error)
        }
        loaded = true
        readMarks.changed(after: .zero)
        await outbox.start()
        #if os(macOS)
            notifications.startLooking()
            widgets.startLooking()
        #endif
    }

    /// Merges with iCloud and publishes, so a change made on another device shows here. The app calls it when it comes
    /// to the foreground (ADR 0109).
    public func refresh() async {
        // Until the list has been read there is nothing to merge, and saving would replace it with an empty one.
        // While the app opens, its own merge with iCloud is running.
        guard loaded, !isOpening else { return }
        guard !stateUnreadable else { return await load() }
        isSyncing = true
        defer { isSyncing = false }
        outbox.wake()
        readMarks.changed(after: .zero)
        do {
            try await syncNow()
            try await migrateSiteIDs()
            problem = nil
        } catch {
            problem = Self.describe(error)
        }
    }

    /// Moves sites whose ids are not derived from their repository (ADR 0109). Their clones follow, and the change syncs.
    private func migrateSiteIDs() async throws {
        let (migrated, moves) = state.migratingSiteIDs(now: Date())
        guard !moves.isEmpty else { return }
        for move in moves {
            moveClone(from: move.from, to: move.to)
        }
        state = migrated
        try await syncNow()
    }

    /// Moves a clone folder to its new site id, when the new folder does not exist yet. Otherwise the old clone stays.
    private func moveClone(from old: UUID, to new: UUID) {
        let fm = FileManager.default
        let source = client.folder(for: Site(id: old, name: "", url: ""))
        let target = client.folder(for: Site(id: new, name: "", url: ""))
        guard fm.fileExists(atPath: source.path), !fm.fileExists(atPath: target.path) else { return }
        try? fm.moveItem(at: source, to: target)
    }

    /// Turns iCloud sync on or off for this device (ADR 0110). Turning it on merges what iCloud holds. Turning it off
    /// keeps this device's list and stops further changes from moving; it does not change what iCloud holds.
    /// A failure to move sign-ins into iCloud Keychain does not stop the sites: it leaves a note instead (ADR 0121).
    public func setICloudSync(_ on: Bool) async throws {
        signInNote = nil
        sharesSignIns = false
        saysWhenSignInsStay = on
        if !on { try? await credentials.setSynchronizable(false) }
        try DeviceSettingsStore(file: settingsFile).change { $0.iCloudSync = on }
        iCloudSync = on
        readMarks.changed(after: .zero)
        Self.log.info("sites sync set to \(on, privacy: .public)")
        try await syncNow()
        Self.log.info("sites merged with iCloud: \(self.state.activeSites.count, privacy: .public) listed")
    }

    /// Moves this device's sign-ins to iCloud Keychain, once, after a merge. The merge comes first because it may bring
    /// the removal of an account whose key is only here: moved first, the key would go to every device and stay (ADR 0128).
    private func shareSignIns() async {
        guard iCloudSync, !sharesSignIns else { return }
        do {
            try await credentials.setSynchronizable(true)
            sharesSignIns = true
            signInNote = nil
        } catch {
            Self.log.error("sign-in sync failed: \(String(describing: error), privacy: .public)")
            if saysWhenSignInsStay {
                signInNote = "Your sign-ins are still only on this device."
            }
        }
        saysWhenSignInsStay = false
    }

    /// The note's Try Again (ADR 0270). The note stays while it can't be done.
    func shareSignInsAgain() async {
        saysWhenSignInsStay = true
        await shareSignIns()
    }

    private static let log = Logger(subsystem: "app.omasiv", category: "sync")

    /// Turns iCloud sync on for this device and merges what iCloud holds. Returns whether iCloud has any sites. The
    /// onboarding's "Restore from iCloud" calls it (ADR 0110).
    public func restoreFromICloud() async throws -> Bool {
        try await setICloudSync(true)
        return !state.activeSites.isEmpty
    }

    /// Brings the list from the key-value store into this device's state, once. A marker file records that it ran, so a
    /// later load never merges the old copy again (ADR 0122).
    private func migrateLegacyState() throws {
        guard let legacy = legacyKeyValues, !FileManager.default.fileExists(atPath: migrationMarker.path) else {
            return
        }
        if let old = try DeviceStateStore.legacyKeyValueState(in: legacy, namespace: namespace) {
            state = DeviceState.merged(state, old)
        }
        try FileManager.default.createDirectory(
            at: migrationMarker.deletingLastPathComponent(), withIntermediateDirectories: true)
        try Data().write(to: migrationMarker)
    }

    private var migrationMarker: URL { marker("cloudkit-migrated") }
    /// Written once the list shared before accounts had ids has been merged in (ADR 0125).
    private var previousListMarker: URL { marker("accounts-v2") }

    private func marker(_ name: String) -> URL {
        dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true).appendingPathComponent(name)
    }

    /// Copies each account's sign-in from where it was kept while a host had one account (ADR 0125). The old item stays:
    /// a device that has not been updated still reads it. A copy that fails is tried again on the next sync.
    private func moveSignIns() async {
        for account in state.activeAccounts where !ownSignIns.contains(account.id) {
            let key = GitCredential.key(account: account.id)
            do {
                if try await credentials.load(key: key) == nil {
                    guard let old = try await oldSignIn(of: account) else { continue }
                    try await credentials.save(old, key: key)
                    guard try await credentials.load(key: key) == old else { continue }
                }
                ownSignIns.insert(account.id)
            } catch {
                Self.log.error("a sign-in did not move: \(Self.describe(error), privacy: .public)")
            }
        }
    }

    /// The sign-in kept under the host alone, when it is this account's.
    private func oldSignIn(of account: SyncedAccount) async throws -> GitCredential? {
        guard let old = try await credentials.load(key: account.host),
            AccountIdentity.id(host: account.host, username: old.username) == account.id
        else { return nil }
        return old
    }

    /// Clones a new site and adds it to the list. The site is kept only when the clone succeeds; a partial clone is
    /// removed. The address must be https. A live address is optional; when given it must be http or https. The account is
    /// used only when it is for the address's host (ADR 0125).
    public func addSite(
        url: String, name: String, branch: String = Site.defaultBranch, prefix: String = Site.defaultPrefix,
        liveURL: String, account: UUID? = nil, progress: @escaping @Sendable (SyncProgress) -> Void
    ) async throws -> Site {
        let address = url.trimmingCharacters(in: .whitespacesAndNewlines)
        guard let parsed = URL(string: address), parsed.scheme == "https", let host = parsed.host, !host.isEmpty else {
            throw OmasivError(code: "invalid", message: "Enter an https address for the repository.")
        }
        let live = liveURL.trimmingCharacters(in: .whitespacesAndNewlines)
        if !live.isEmpty && !LiveAddress.isValid(live) {
            throw OmasivError(code: "invalid", message: "The live address must start with http:// or https://.")
        }
        let publishBranch = branch.trimmingCharacters(in: .whitespacesAndNewlines)
        guard Self.isValidRef(publishBranch) else {
            throw OmasivError(code: "invalid", message: "Enter the branch the site publishes from, such as main.")
        }
        let draftFolder = prefix.trimmingCharacters(in: .whitespacesAndNewlines)
        guard Self.isValidRef(draftFolder), !draftFolder.hasPrefix("/"), !draftFolder.hasSuffix("/") else {
            throw OmasivError(code: "invalid", message: "Enter the folder for drafts, such as omasiv.")
        }
        let given = name.trimmingCharacters(in: .whitespacesAndNewlines)
        var synced = SyncedSite(
            id: SiteIdentity.id(url: address, branch: publishBranch, prefix: draftFolder),
            name: given.isEmpty ? Self.defaultName(for: parsed) : given, url: address,
            liveURL: live.isEmpty ? nil : live, branch: publishBranch, prefix: draftFolder, updatedAt: Date())
        synced.accountID = state.accountID(for: synced)
        if let account, let chosen = accounts.first(where: { $0.id == account }), chosen.host == host.lowercased() {
            synced.accountID = account
        }
        let site = Self.site(synced, account: synced.accountID)
        // The id is derived from the repository (ADR 0109), so the same repository is the same site: it is not added twice.
        if state.activeSites.contains(where: { $0.id == site.id }) {
            throw OmasivError(code: "exists", message: "\(site.name) is already on this device.")
        }
        // A clone that was already here is never deleted: only a copy this attempt made is removed on failure.
        let hadCopy = client.hasClone(site)
        do {
            try await client.clone(site, progress: progress)
        } catch {
            record(.sync, .add, site: site, ok: false, message: Self.describe(error))
            if !hadCopy { try? FileManager.default.removeItem(at: client.folder(for: site)) }
            throw error
        }
        record(.sync, .add, site: site, ok: true, message: "Added \(site.name)")
        synced.updatedAt = Date()
        state.upsert(synced)
        try await keepChange()
        if let live = site.liveURL { Task { await fetchIconQuietly(for: site.id, liveURL: live) } }
        return site
    }

    /// Keeps the live site's first small icon that can be drawn (ADR 0194). Any failure leaves the letter badge, without a
    /// word: the General page can fetch or choose one.
    func fetchIconQuietly(for id: UUID, liveURL: String) async {
        guard siteIcons.image(for: id) == nil,
            let found = try? await client.siteIcons(liveURL: liveURL),
            let data = SiteIconStore.firstSmall(found),
            state.activeSites.contains(where: { $0.id == id })
        else { return }
        try? siteIcons.keep(data, for: id)
    }

    /// Sets the project a site deploys to and the token that reads it (ADR 0126). A nil host clears the deploy. The token
    /// must be one for the host.
    public func setDeploy(
        for site: Site, host: DeployHost?, token: UUID?, project: String, projectName: String
    ) async throws {
        let project = project.trimmingCharacters(in: .whitespacesAndNewlines)
        if let host {
            guard let token, deployTokens.contains(where: { $0.id == token && $0.host == host.rawValue }) else {
                throw OmasivError(code: "invalid", message: "Choose a token for \(host.title).")
            }
            guard !project.isEmpty, !host.needsProjectAgain(project) else {
                throw OmasivError(code: "invalid", message: "Choose a project on \(host.title).")
            }
        }
        guard var current = state.activeSites.first(where: { $0.id == site.id }) else { return }
        current.deployHost = host?.rawValue
        current.deployTokenID = host == nil ? nil : token
        current.deployProject = host == nil ? nil : project
        current.deployProjectName = host == nil || projectName.isEmpty ? nil : projectName
        current.updatedAt = Date()
        state.upsert(current)
        try await keepChange()
        healthReader.forgetDeploy(site.id)
    }

    /// Whether this device has the token itself. One that came from another device may not be here yet.
    public func hasDeployToken(_ token: SyncedDeployToken) async -> Bool {
        (try? await credentials.load(key: GitCredential.key(deployToken: token.id))) != nil
    }

    /// Checks a token with its host and keeps it (ADR 0126). A token for the same accounts as a saved one replaces it, and
    /// keeps its name unless a new one is given.
    /// - Parameter accountID: the Cloudflare account ID the user typed, or "".
    @discardableResult
    public func addDeployToken(
        _ host: DeployHost, token: String, accountID: String, label: String
    ) async throws -> SyncedDeployToken {
        let token = try Self.entered(token, for: host)
        let accountID = accountID.trimmingCharacters(in: .whitespacesAndNewlines)
        let label = label.trimmingCharacters(in: .whitespacesAndNewlines)
        let accounts = try await accounts(of: token, on: host, accountID: accountID)
        // A token from before the records may be for these accounts too, so it is asked first.
        for saved in deployTokens where saved.host == host.rawValue && saved.accounts.isEmpty {
            await learnAccounts(of: saved)
        }
        var record =
            deployTokens.first { $0.host == host.rawValue && Set($0.accounts.map(\.id)) == Set(accounts.map(\.id)) }
            ?? SyncedDeployToken(
                host: host.rawValue, label: accounts.map(\.name).joined(separator: ", "), updatedAt: Date())
        if !label.isEmpty { record.label = label }
        record.accounts = accounts
        record.accountID = accountID
        try await keep(token, as: record)
        return record
    }

    /// Replaces a token with a new one for the same account. Its sites stay as they are.
    public func replaceDeployToken(_ token: String, for saved: SyncedDeployToken) async throws {
        guard let host = DeployHost(rawValue: saved.host),
            let current = deployTokens.first(where: { $0.id == saved.id })
        else { return }
        let token = try Self.entered(token, for: host)
        let accounts = try await accounts(of: token, on: host, accountID: current.accountID)
        if current.accounts.isEmpty { await learnAccounts(of: current) }
        // Read again, because the token may have been removed while its host answered.
        guard var record = deployTokens.first(where: { $0.id == saved.id }) else {
            throw OmasivError(code: "invalid", message: "This token was removed. Add it as a new token instead.")
        }
        let known = Set(record.accounts.map(\.id))
        guard known.isEmpty || !known.isDisjoint(with: accounts.map(\.id)) else {
            throw OmasivError(
                code: "invalid", message: "This token is for another account. Add it as a new token instead.")
        }
        record.accounts = accounts
        try await keep(token, as: record)
    }

    /// Removes a token from this device, and from the other devices that sync. Its sites keep their project, and show no
    /// deploy status until another token is chosen. When the token cannot be removed it stays listed.
    public func removeDeployToken(_ token: SyncedDeployToken) async throws {
        guard var record = deployTokens.first(where: { $0.id == token.id }) else { return }
        if let old = Self.legacyKey(of: record) { try await credentials.remove(key: old) }
        try await credentials.remove(key: GitCredential.key(deployToken: record.id))
        nameOnlyDeployToken(on: record.host)
        record.removed = true
        record.updatedAt = Date()
        state.upsert(record)
        try await keepChange()
        forgetDeploys(on: record.host)
    }

    /// Whether removing a token here removes it from the user's other devices, as `isSignInShared` says for an account.
    func isDeployTokenShared(_ token: SyncedDeployToken) async -> Bool {
        do {
            if try await credentials.isShared(key: GitCredential.key(deployToken: token.id)) { return true }
            guard let old = Self.legacyKey(of: token) else { return false }
            return try await credentials.isShared(key: old)
        } catch {
            return true
        }
    }

    /// The projects a token can read.
    public func deployProjects(for token: SyncedDeployToken) async throws -> [DeployProject] {
        guard let host = DeployHost(rawValue: token.host) else { return [] }
        guard let secret = try await credentials.load(key: GitCredential.key(deployToken: token.id)) else {
            throw OmasivError(code: "invalid", message: "This device has no token for \(host.title).")
        }
        let projects = try await deployHosts.deployProjects(host, token: secret.token, accountID: token.accountID)
        if token.accounts.isEmpty { await learnAccounts(of: token) }
        return projects
    }

    private static func entered(_ token: String, for host: DeployHost) throws -> String {
        let token = token.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !token.isEmpty else { throw OmasivError(code: "invalid", message: "Enter the \(host.title) token.") }
        return token
    }

    private func accounts(
        of token: String, on host: DeployHost, accountID: String
    ) async throws -> [DeployAccountRef] {
        try await deployHosts.deployAccounts(host, token: token, accountID: accountID)
            .map { DeployAccountRef(id: $0.id, name: $0.name) }
    }

    /// Fills in the accounts of a token that was saved before they were recorded. Nothing changes when the host cannot say.
    private func learnAccounts(of token: SyncedDeployToken) async {
        guard let host = DeployHost(rawValue: token.host),
            let secret = try? await credentials.load(key: GitCredential.key(deployToken: token.id)),
            let accounts = try? await accounts(of: secret.token, on: host, accountID: token.accountID),
            var record = deployTokens.first(where: { $0.id == token.id }), record.accounts.isEmpty
        else { return }
        // The time stays, so that this does not win over a removal or a change made on another device.
        record.accounts = accounts
        state.upsert(record)
        do {
            try await keepChange()
        } catch {
            Self.log.error("a deploy token's accounts were not saved: \(Self.describe(error), privacy: .public)")
        }
    }

    /// Saves a checked token and then its record, so that a listed token is one that was saved.
    private func keep(_ token: String, as record: SyncedDeployToken) async throws {
        var record = record
        try await credentials.save(
            GitCredential(provider: "deploy", username: "", token: token),
            key: GitCredential.key(deployToken: record.id))
        nameOnlyDeployToken(on: record.host, besides: record.id)
        record.updatedAt = Date()
        state.upsert(record)
        try await keepChange()
        forgetDeploys(on: record.host)
    }

    /// When a host has one token, writes it down on the sites that use it without naming it, as `nameOnlyAccount` does.
    private func nameOnlyDeployToken(on host: String, besides other: UUID? = nil) {
        let here = state.activeDeployTokens.filter { $0.host == host }
        guard here.count == 1, here[0].id != other else { return }
        state = state.namingDeployTokens(on: host, as: here[0].id, now: Date())
    }

    private func forgetDeploys(on host: String) {
        for site in sites where site.deployHost == host { healthReader.forgetDeploy(site.id) }
    }

    /// Where the token was kept while its host could have only one. Nil for a token added since.
    private static func legacyKey(of token: SyncedDeployToken) -> String? {
        guard let host = DeployHost(rawValue: token.host), token.id == SyncedDeployToken.legacyID(host: token.host)
        else { return nil }
        return host.legacyCredentialKey
    }

    /// Gives each token saved before ADR 0126 a record and its own key. The old item stays: a device that has not been
    /// updated still reads it. A removed token is not brought back, and a copy that fails is tried again on the next sync.
    private func moveDeployTokens() async {
        for host in DeployHost.allCases where !movedDeployTokens.contains(host) {
            let id = SyncedDeployToken.legacyID(host: host.rawValue)
            let record = state.deployTokens.first { $0.id == id }
            guard record?.removed != true else { continue }
            let key = GitCredential.key(deployToken: id)
            do {
                guard let old = try await credentials.load(key: host.legacyCredentialKey) else { continue }
                if try await credentials.load(key: key) == nil {
                    try await credentials.save(old, key: key)
                    guard try await credentials.load(key: key) == old else { continue }
                }
            } catch {
                Self.log.error("a deploy token did not move: \(Self.describe(error), privacy: .public)")
                continue
            }
            if !state.deployTokens.contains(where: { $0.id == id }) {
                nameOnlyDeployToken(on: host.rawValue)
                // The earliest time, so that any change or removal made on another device wins.
                state.upsert(
                    SyncedDeployToken(
                        id: id, host: host.rawValue, label: host.title, updatedAt: Date(timeIntervalSince1970: 0)))
            }
            movedDeployTokens.insert(host)
        }
    }

    /// Fetches one site from a list's menu or swipe action. A failure shows as the model's problem, as a fetch from the
    /// site's own page does (ADR 0119).
    public func fetchSite(_ site: Site) async {
        problem = nil
        do {
            try await fetch(site)
        } catch {
            problem = Self.describe(error)
        }
    }

    /// Removes a site: its clone folder on this device is deleted, then the removal is recorded so it reaches the other
    /// devices that sync (ADR 0119, 0120). If the folder cannot be deleted the site stays listed and the problem shows.
    /// The caller confirms first: unpublished commits and drafts in the clone are lost.
    public func removeSite(_ site: Site) async {
        guard let current = state.sites.first(where: { $0.id == site.id && !$0.removed }) else { return }
        problem = nil
        let folder = client.folder(for: site)
        do {
            if FileManager.default.fileExists(atPath: folder.path) {
                try FileManager.default.removeItem(at: folder)
            }
        } catch {
            problem = Self.describe(error)
            return
        }
        #if os(macOS)
            do { try await sitePreview?.remove(site) } catch { problem = Self.describe(error) }
        #endif
        siteIcons.remove(for: site.id)
        linkChecks.removeValue(forKey: site.id)?.forget()
        var removed = current
        removed.removed = true
        removed.updatedAt = Date()
        state.upsert(removed)
        for pin in unpinned(state.activePins.filter { $0.pin.siteID == site.id }) { state.upsert(pin) }
        await outbox.removeSite(site.id)
        record(.sync, .remove, site: site, ok: true, message: "Removed \(site.name) from this device")
        do {
            try await syncNow()
        } catch {
            problem = Self.describe(error)
        }
    }

    /// Fetches the site's latest commits from its host, and logs the result (ADR 0104).
    public func fetch(_ site: Site, progress: @escaping @Sendable (SyncProgress) -> Void = { _ in }) async throws {
        fetching.insert(site.id)
        defer { fetching.remove(site.id) }
        do {
            try await client.fetch(site, progress: progress)
        } catch {
            record(.sync, .fetch, site: site, ok: false, message: Self.describe(error))
            throw error
        }
        record(.sync, .fetch, site: site, ok: true, message: "Fetched \(site.name)")
        await outbox.releaseLinks(site.id)
    }

    private var activityLog: ActivityLog {
        ActivityLog(
            file:
                dataDir
                .appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
                .appendingPathComponent("activity.json"))
    }

    /// Adds a save, publish or sync to the device's log. A log that cannot be written is kept in memory for this run.
    func record(_ kind: ActivityKind, _ action: ActivityAction, site: Site, ok: Bool, message: String, dest: String? = nil,
        address: String? = nil
    ) {
        let event = ActivityEvent(
            kind: kind, siteID: site.id, siteName: site.name, ok: ok, message: message, action: action,
            dest: dest, address: address)
        if let kept = try? activityLog.append(event) {
            loggedActivity = kept
        } else {
            loggedActivity.append(event)
        }
    }

    /// Keeps a sign-in, and records its account on the list that syncs to the user's other devices. An account that was here
    /// before keeps its label and author. A second account on a host does not change what the sites there use (ADR 0125).
    @discardableResult
    public func saveCredential(_ credential: GitCredential, host: String) async throws -> SyncedAccount {
        var account = SyncedAccount(
            host: host.lowercased(), provider: credential.provider, username: credential.username, updatedAt: Date())
        try await client.saveCredential(credential, for: account.id)
        if let known = state.accounts.first(where: { $0.id == account.id }) {
            account.label = known.label
            account.authorName = known.authorName
            account.authorEmail = known.authorEmail
        }
        nameOnlyAccount(on: account.host, besides: account.id)
        state.upsert(account)
        try await keepChange()
        // A sign-in made here is the fix the note asks for, so the note goes (ADR 0121).
        signInNote = nil
        return account
    }

    /// When a host has one account, writes it down on the sites that use it without naming it. Call it before the host's
    /// accounts change, so that the sites keep what they use.
    private func nameOnlyAccount(on host: String, besides other: UUID? = nil) {
        let here = state.activeAccounts.filter { $0.host == host }
        guard here.count == 1, here[0].id != other else { return }
        state = state.namingAccounts(on: host, as: here[0].id, now: Date())
    }

    /// Replaces the token of an account that is already here, e.g. after it expired. Its sites stay as they are.
    public func replaceToken(_ token: String, for account: SyncedAccount) async throws {
        let token = token.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !token.isEmpty else { throw OmasivError(code: "invalid", message: "Enter the new access token.") }
        try await client.saveCredential(
            GitCredential(provider: account.provider, username: account.username, token: token), for: account.id)
    }

    /// Removes an account's sign-in from this device, and from the other devices that sync. Its sites stay, and signing in
    /// to it again reconnects them (ADR 0125). When the sign-in cannot be removed the account stays listed.
    public func signOut(_ account: SyncedAccount) async throws {
        guard var current = state.activeAccounts.first(where: { $0.id == account.id }) else { return }
        if try await oldSignIn(of: current) != nil { try await credentials.remove(key: current.host) }
        try await client.removeCredential(for: current.id)
        ownSignIns.remove(current.id)
        nameOnlyAccount(on: current.host)
        current.removed = true
        current.updatedAt = Date()
        state.upsert(current)
        try await keepChange()
    }

    /// Changes an account's label and the author of the commits made with it. An empty author is left to the app.
    public func updateIdentity(
        _ account: SyncedAccount, label: String, authorName: String, authorEmail: String
    ) async throws {
        let label = label.trimmingCharacters(in: .whitespacesAndNewlines)
        let email = authorEmail.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !label.isEmpty else { throw OmasivError(code: "invalid", message: "Enter a label for the account.") }
        guard email.isEmpty || (email.contains("@") && !email.contains(where: \.isWhitespace)) else {
            throw OmasivError(code: "invalid", message: "\(email) is not an email address.")
        }
        guard var current = state.activeAccounts.first(where: { $0.id == account.id }) else { return }
        current.label = label
        current.authorName = authorName.trimmingCharacters(in: .whitespacesAndNewlines)
        current.authorEmail = email
        current.updatedAt = Date()
        state.upsert(current)
        try await keepChange()
    }

    /// Chooses the account a site signs in with. It must be one on the site's host.
    /// Renames a site and sets its live address (ADR 0192). The name may not be empty; the live address is optional and,
    /// when given, http or https, as when the site was added. Synced to the other devices like the rest of the site.
    public func setDetails(name: String, liveURL: String, for site: Site) async throws {
        let given = name.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !given.isEmpty else {
            throw OmasivError(code: "invalid", message: "Give the site a name.")
        }
        let live = liveURL.trimmingCharacters(in: .whitespacesAndNewlines)
        if !live.isEmpty && !LiveAddress.isValid(live) {
            throw OmasivError(code: "invalid", message: "The live address must start with http:// or https://.")
        }
        guard var current = state.activeSites.first(where: { $0.id == site.id }) else { return }
        guard current.name != given || (current.liveURL ?? "") != live else { return }
        current.name = given
        current.liveURL = live.isEmpty ? nil : live
        current.updatedAt = Date()
        state.upsert(current)
        try await keepChange()
    }

    public func setAccount(_ id: UUID, for site: Site) async throws {
        guard let account = accounts.first(where: { $0.id == id }), account.host == site.host else {
            throw OmasivError(code: "invalid", message: "Choose an account on \(site.host).")
        }
        guard var current = state.activeSites.first(where: { $0.id == site.id }) else { return }
        current.accountID = id
        current.updatedAt = Date()
        state.upsert(current)
        try await keepChange()
    }

    /// Whether signing out of an account here signs the user's other devices out too. A sign-in that was shared stays shared
    /// when sync is turned off (ADR 0110). When the keychain cannot say, the answer is yes, so that the user is warned.
    func isSignInShared(_ account: SyncedAccount) async -> Bool {
        do {
            if try await credentials.isShared(key: GitCredential.key(account: account.id)) { return true }
            guard try await oldSignIn(of: account) != nil else { return false }
            return try await credentials.isShared(key: account.host)
        } catch {
            return true
        }
    }

    /// Whether this device has a sign-in for an account. One that came from another device may have none here yet.
    public func hasSignIn(_ account: SyncedAccount) async -> Bool {
        (try? await credentials.load(key: GitCredential.key(account: account.id))) != nil
    }

    /// Keeps a note for the accounts page when the user signed in to another account than the one they meant to renew.
    func noteSignIn(wanted: SyncedAccount, got: SyncedAccount) {
        accountNote = GitAccounts.noteAfterSignIn(wanted: wanted, got: got)
    }

    func dismissAccountNote() {
        accountNote = nil
    }

    /// The user closed the sign-in note.
    public func dismissSignInNote() {
        signInNote = nil
    }

    #if DEBUG
        /// Debug builds only. Removes every site from this device and from the synced list, and deletes the clones. Sign-ins
        /// stay. The removal is recorded as a tombstone, so it reaches the other devices too.
        public func resetDevData() async throws {
            for var site in state.activeSites {
                site.removed = true
                site.updatedAt = Date()
                state.upsert(site)
            }
            try await syncNow()
            let shell = dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
            try? FileManager.default.removeItem(at: shell.appendingPathComponent("clones", isDirectory: true))
            try? FileManager.default.removeItem(at: shell.appendingPathComponent("sites.json"))
        }
    #endif

    /// The repositories an account can reach. Fails with "auth" when this device has no sign-in for it.
    public func repositories(for account: SyncedAccount) async throws -> RepoList {
        guard let credential = try await client.credential(for: account.id) else {
            throw OmasivError(code: "auth", message: "Sign in to \(account.host) first.")
        }
        return try await RepositoryList.load(
            host: account.host, token: credential.token, githubAppSlug: githubAppSlug)
    }

    // MARK: - State

    /// Writes this device's copy and publishes the list, then merges with iCloud when this device syncs (ADR 0110). The
    /// device's copy comes first, so its sites work without a network or an iCloud account.
    private func syncNow() async throws {
        try await settle()
        guard iCloudSync else { return }
        let firstSync = !FileManager.default.fileExists(atPath: previousListMarker.path)
        let synced =
            firstSync
            ? try await deviceStore.syncWithPrevious(local: state) : try await deviceStore.sync(local: state)
        // The user may have changed something while iCloud answered.
        state = DeviceState.mergedKeepingChoices(state, synced)
        lastSynced = Date()
        await moveDeployTokens()
        try writeLocal()
        if firstSync { try Data().write(to: previousListMarker) }
        publish()
        await moveSignIns()
        await deleteRemovedSecrets()
        await shareSignIns()
    }

    /// Writes this device's copy and publishes it, with the sign-ins its sites use. It needs no network.
    private func settle() async throws {
        await moveDeployTokens()
        try writeLocal()
        publish()
        await moveSignIns()
    }

    /// Keeps a change the user made. It has succeeded once it is on this device, so an iCloud failure is the model's
    /// problem rather than an error: the next sync sends the change.
    func keepChange() async throws {
        try writeLocal()
        publish()
        do {
            try await syncNow()
        } catch {
            problem = Self.describe(error)
        }
    }

    /// The folder for the app's own files on this device.
    var shellFolder: URL { dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true) }

    private var settingsFile: URL { shellFolder.appendingPathComponent("device-settings.json") }

    /// Reads the sync setting. A device that already keeps its state (from before this setting) is set to on, so
    /// it keeps syncing; the file is written once so the setting is then the user's choice.
    private func loadICloudSetting() {
        let store = DeviceSettingsStore(file: settingsFile)
        var settings = (try? store.load()) ?? DeviceSettings()
        if settings.iCloudSync == nil {
            settings.iCloudSync = FileManager.default.fileExists(atPath: localFile.path)
            try? store.save(settings)
        }
        iCloudSync = settings.iCloudSync ?? false
    }

    /// Gives events logged under a retired site id the id derived from that site's repository (ADR 0109). The list keeps
    /// the retired records, so the log file itself does not need to change.
    private func withCurrentSiteIDs(_ events: [ActivityEvent]) -> [ActivityEvent] {
        let current = Dictionary(
            state.sites.map { ($0.id, SiteIdentity.id(url: $0.url, branch: $0.branch, prefix: $0.prefix)) },
            uniquingKeysWith: { first, _ in first })
        return events.map { event in
            var event = event
            event.siteID = current[event.siteID] ?? event.siteID
            return event
        }
    }

    private func publish() {
        activity = withCurrentSiteIDs(loggedActivity)
        accounts = state.activeAccounts
        deployTokens = state.activeDeployTokens
        services = state.activeServices
        repositoryChoices = state.repositories
        collectionPins = state.activePins.map(\.pin)
        sites = state.activeSites.map {
            Self.site($0, account: state.accountID(for: $0), deployToken: state.deployTokenID(for: $0))
        }
    }

    /// A site as the screens use it, with the account it signs in with and the deploy token it uses.
    private static func site(_ record: SyncedSite, account: UUID?, deployToken: UUID? = nil) -> Site {
        Site(
            id: record.id, name: record.name, url: record.url, liveURL: record.liveURL, branch: record.branch,
            prefix: record.prefix, deployHost: record.deployHost, deployProject: record.deployProject,
            deployProjectName: record.deployProjectName, deployTokenID: deployToken, accountID: account)
    }

    private var localFile: URL {
        dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true).appendingPathComponent(
            "device-state.json")
    }

    /// This device's waiting Standard.site records. Not in device-state.json, which iCloud syncs: a record waits on
    /// the device that published it.
    private var recordsWaitingFile: URL {
        dataDir.appendingPathComponent(SiteClient.shellFolder, isDirectory: true).appendingPathComponent(
            "records-waiting.json")
    }

    private func readRecordsWaiting() -> [String: String] {
        guard let data = try? Data(contentsOf: recordsWaitingFile) else { return [:] }
        return (try? JSONDecoder().decode([String: String].self, from: data)) ?? [:]
    }

    private func writeRecordsWaiting() {
        let file = recordsWaitingFile
        do {
            if recordsWaiting.isEmpty {
                if FileManager.default.fileExists(atPath: file.path) { try FileManager.default.removeItem(at: file) }
                return
            }
            try FileManager.default.createDirectory(
                at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
            try JSONEncoder().encode(recordsWaiting).write(to: file, options: .atomic)
        } catch {
            problem = Self.describe(error)
        }
    }

    private func readLocal() throws -> DeviceState? {
        guard FileManager.default.fileExists(atPath: localFile.path) else { return nil }
        return try JSONDecoder().decode(DeviceState.self, from: Data(contentsOf: localFile))
    }

    private func writeLocal() throws {
        try FileManager.default.createDirectory(
            at: localFile.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(state).write(to: localFile, options: .atomic)
    }

    /// The site list written by the first shell build. It is dated at the epoch, so anything synced from iCloud wins.
    private func migratedSites() -> DeviceState {
        let legacy = SiteStore(
            file:
                dataDir
                .appendingPathComponent(SiteClient.shellFolder, isDirectory: true)
                .appendingPathComponent("sites.json"))
        let old = (try? legacy.load()) ?? []
        let epoch = Date(timeIntervalSince1970: 0)
        return DeviceState(
            sites: old.map {
                SyncedSite(
                    id: $0.id, name: $0.name, url: $0.url, liveURL: $0.liveURL,
                    branch: $0.branch, prefix: $0.prefix, updatedAt: epoch)
            })
    }

    /// A branch or folder name the core accepts: no spaces, control characters or the characters git refuses.
    static func isValidRef(_ value: String) -> Bool {
        !value.isEmpty && value.rangeOfCharacter(from: CharacterSet(charactersIn: " \t\n~^:?*[\\")) == nil
    }

    static func defaultName(for url: URL) -> String {
        var last = url.lastPathComponent
        if last.hasSuffix(".git") { last.removeLast(4) }
        return last.isEmpty ? (url.host ?? "Site") : last
    }

    func logRemovalFailure(_ error: Error) {
        Self.log.error("a removed account's sign-in stays here: \(Self.describe(error), privacy: .public)")
    }

    nonisolated static func describe(_ error: Error) -> String {
        if let e = error as? OmasivError {
            if e.code == "conflict", e.versionsToChoose != nil {
                return "The file also changed on the site. Choose a version under “Changes to publish”."
            }
            return e.message.isEmpty ? "Something went wrong (\(e.code))." : e.message
        }
        return error.localizedDescription
    }
}
