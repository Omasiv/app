#if os(macOS)
    import Foundation
    import Observation
    import OmasivKit

    /// The live preview (ADR 0267): it runs the generator of the open post's site while the preview's window is open, and
    /// follows the post. A save updates the preview's folder, and the generator's own watcher shows it.
    @MainActor @Observable
    public final class SitePreview {
        struct Post: Equatable {
            let site: Site
            /// Empty for a single file of the site (ADR 0248).
            let collection: String
            /// Empty for a new post until its first save.
            let path: String
        }

        enum State: Equatable {
            /// No post has been opened, or the window is closed.
            case idle
            /// The App Store build starts the generator through a script that the user saves once.
            case needsScript
            /// The site has not been previewed on this Mac: the user says whether its code may run.
            case asks
            case preparing
            case starting
            case missing([PreviewNeed])
            /// The App Store build installs the site's packages.
            case installing
            /// The site's generator has no preview.
            case unavailable
            case ready
            case failed(String, log: String)
        }

        static let endedByItself = "The site's generator stopped."

        private(set) var state = State.idle
        /// The post that is open in the main window, or was last.
        private(set) var post: Post?
        private(set) var plan: PreviewPlan?
        /// Why the last save is not in the preview.
        private(set) var problem: String?
        /// Goes up when the page must be read again.
        private(set) var reloads = 0
        private var server: (any PreviewServer)?

        private let runner: any PreviewRunner
        private let folder: (Site) -> URL
        private let prepare: (Site, _ collection: String, _ path: String) async throws -> PreviewPlan
        /// The site the server runs, or was asked to run.
        private var site: Site?
        private var isOpen = false
        /// Start the generator with the next turn. A save alone starts nothing that is missing or has failed.
        private var wantsStart = false
        private var isStale = false
        private var turning: Task<Void, Never>?
        private var starting: Task<Void, Never>?
        private var looking: Task<Void, Never>?
        private var installing: Task<Void, Never>?

        init(
            runner: any PreviewRunner, folder: @escaping (Site) -> URL,
            prepare: @escaping (Site, _ collection: String, _ path: String) async throws -> PreviewPlan
        ) {
            self.runner = runner
            self.folder = folder
            self.prepare = prepare
        }

        /// The page to show: the open post's, or the site's front page when its address is not known.
        var address: URL? {
            guard state == .ready, let server else { return nil }
            return URL(string: server.address.absoluteString + (plan?.page ?? "")) ?? server.address
        }

        /// What the preview lacks, for its foot.
        var notes: [String] {
            guard state == .ready, let plan, let post else { return [] }
            return (problem.map { [$0] } ?? []) + Self.notes(plan, post: post)
        }

        /// The open post, also after each save.
        func show(_ post: Post) {
            self.post = post
            update()
        }

        /// Brings the folder up to date, as after a sync.
        func update() {
            guard isOpen else { return }
            isStale = true
            guard turning == nil else { return }
            turning = Task {
                while isStale, isOpen {
                    isStale = false
                    await turn()
                }
                turning = nil
            }
        }

        func open() {
            guard !isOpen else { return }
            isOpen = true
            wantsStart = true
            update()
        }

        func close() {
            isOpen = false
            stop()
            state = .idle
        }

        /// The script the user must save once; nil where the app starts the generator itself.
        var setup: (any PreviewSetup)? { runner as? any PreviewSetup }

        /// Writes the script where the user chose to save it.
        func saveScript(at url: URL) {
            do {
                try setup?.install(at: url)
            } catch {
                state = .failed(AppModel.describe(error), log: "")
                return
            }
            retry()
        }

        /// The user lets this site's code run. That the folder exists is what remembers it.
        func allow() {
            guard let post else { return }
            do {
                try FileManager.default.createDirectory(at: folder(post.site), withIntermediateDirectories: true)
            } catch {
                state = .failed(AppModel.describe(error), log: "")
                return
            }
            retry()
        }

        func retry() {
            wantsStart = true
            state = .preparing
            update()
        }

        /// Installs the site's packages, as the user asked, and then starts the preview.
        func install(_ need: PreviewNeed) {
            guard let setup, let site, case .missing = state else { return }
            let folder = folder(site)
            state = .installing
            installing = Task {
                do {
                    try await setup.take(need, in: folder)
                    guard !Task.isCancelled else { return }
                    installing = nil
                    retry()
                } catch {
                    guard !Task.isCancelled else { return }
                    installing = nil
                    state = .failed(AppModel.describe(error), log: (error as? PreviewStartError)?.log ?? "")
                }
            }
        }

        func reload() { reloads += 1 }

        /// The app quits: nothing may be left running.
        func quit() {
            if let site { runner.endNow(in: folder(site)) }
        }

        /// The site leaves this device, with its folder and the packages in it.
        func remove(_ site: Site) async throws {
            if post?.site.id == site.id { post = nil }
            if self.site?.id == site.id {
                let old = server
                let install = installing
                stop()
                state = .idle
                // Or they could write in the folder again.
                await old?.ended()
                await install?.value
            }
            let folder = folder(site)
            try await Task.detached {
                guard FileManager.default.fileExists(atPath: folder.path) else { return }
                try FileManager.default.removeItem(at: folder)
            }.value
        }

        /// The page was not found. A new post's page is there only once the generator has built it, so it is read again a few
        /// times.
        func pageWasRead(found: Bool) {
            guard !found else {
                looking?.cancel()
                looking = nil
                return
            }
            guard looking == nil else { return }
            looking = Task {
                for _ in 0..<6 {
                    try? await Task.sleep(for: .seconds(1))
                    guard !Task.isCancelled else { return }
                    reload()
                }
                // The next page that is not found starts over.
                looking = nil
            }
        }

        // MARK: Running

        private func stop() {
            starting?.cancel()
            starting = nil
            looking?.cancel()
            looking = nil
            installing?.cancel()
            installing = nil
            server?.stop()
            server = nil
            site = nil
            plan = nil
            problem = nil
        }

        private func turn() async {
            guard let post else {
                state = .idle
                return
            }
            if post.site.id != site?.id {
                stop()
                site = post.site
                wantsStart = true
            }
            let isRunning = server != nil || starting != nil
            guard isRunning || wantsStart else { return }
            wantsStart = false
            if !isRunning, let setup, !setup.isSetUp {
                state = .needsScript
                return
            }
            guard FileManager.default.fileExists(atPath: folder(post.site).path) else {
                state = .asks
                return
            }
            if !isRunning { state = .preparing }
            do {
                let plan = try await prepare(post.site, post.collection, post.path)
                // Meanwhile the window may have closed, or a post of another site opened, whose own turn is next.
                guard isOpen, site?.id == post.site.id else { return }
                self.plan = plan
                problem = nil
                if !isRunning {
                    await start(plan, of: post.site)
                } else if server != nil {
                    state = .ready
                }
            } catch {
                guard isOpen, site?.id == post.site.id else { return }
                let why = AppModel.describe(error)
                if isRunning { problem = "The last change is not in the preview. \(why)" } else { state = .failed(why, log: "") }
            }
        }

        private func start(_ plan: PreviewPlan, of site: Site) async {
            guard plan.supported else {
                state = .unavailable
                return
            }
            let folder = folder(site)
            let missing = await runner.missing(plan.needs, in: folder)
            guard isOpen, self.site?.id == site.id else { return }
            guard missing.isEmpty else {
                state = .missing(missing)
                return
            }
            state = .starting
            // Beside the turns, so that what is typed while it starts goes in the folder too.
            starting = Task {
                do {
                    let server = try await runner.start(plan.argv, in: folder)
                    guard !Task.isCancelled else { return server.stop() }
                    starting = nil
                    self.server = server
                    state = .ready
                    watch(server)
                } catch {
                    guard !Task.isCancelled else { return }
                    starting = nil
                    state = .failed(AppModel.describe(error), log: (error as? PreviewStartError)?.log ?? "")
                }
            }
        }

        private func watch(_ server: any PreviewServer) {
            Task {
                await server.ended()
                guard self.server === server else { return }
                self.server = nil
                state = .failed(Self.endedByItself, log: server.log)
            }
        }

        // MARK: Words

        static func notes(_ plan: PreviewPlan, post: Post) -> [String] {
            var notes: [String] = []
            if plan.page.isEmpty, !post.collection.isEmpty {
                notes.append(
                    post.path.isEmpty
                        ? "The new post shows here once it is saved."
                        : "The address of this post is not known, so this is the front page. Set the page address in the collection's settings."
                )
            }
            for limit in plan.limits {
                switch limit.kind {
                case "network": notes.append("Other devices on your network can open this preview.")
                case "submodule": notes.append(leftOut(limit.paths, "submodule"))
                case "link": notes.append(leftOut(limit.paths, "symbolic link"))
                default: break
                }
            }
            return notes
        }

        private static func leftOut(_ paths: [String], _ what: String) -> String {
            paths.count == 1
                ? "The \(what) \(paths[0]) is not in the preview." : "\(paths.count) \(what)s are not in the preview."
        }
    }
#endif
