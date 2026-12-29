#if os(macOS)
    import Foundation
    @testable import OmasivKit
    import Testing

    @testable import OmasivUI

    /// A runner that starts nothing.
    private final class FakeRunner: PreviewRunner, PreviewSetup, @unchecked Sendable {
        let script = URL(fileURLWithPath: "/scripts/preview.sh")
        let text = PreviewScript.text
        private let lock = NSLock()
        private var installed = true
        var isSetUp: Bool {
            get { lock.withLock { installed } }
            set { lock.withLock { installed = newValue } }
        }
        @MainActor var taken: [String] = []
        @MainActor var stepProblem: PreviewStartError?
        @MainActor var wasCancelled = false

        @MainActor
        func take(_ step: PreviewNeed, in folder: URL) async throws {
            taken.append(step.command)
            do {
                while isSlow { try await Task.sleep(for: .milliseconds(5)) }
            } catch {
                wasCancelled = true
                throw error
            }
            if let stepProblem { throw stepProblem }
            missing = []
        }

        func install(at url: URL) throws {
            guard url == script else { throw PreviewStartError(message: "Elsewhere.", log: "") }
            isSetUp = true
        }

        @MainActor var missing: [PreviewNeed] = []
        @MainActor var problem: PreviewStartError?
        @MainActor var servers: [FakeServer] = []
        @MainActor var commands: [[String]] = []
        /// Keeps a start from finishing.
        @MainActor var isSlow = false

        func missing(_ needs: [PreviewNeed], in folder: URL) async -> [PreviewNeed] { await missing }

        @MainActor
        func start(_ command: [String], in folder: URL) async throws -> any PreviewServer {
            commands.append(command)
            while isSlow { try await Task.sleep(for: .milliseconds(5)) }
            if let problem { throw problem }
            let server = FakeServer(port: 4000 + servers.count)
            servers.append(server)
            return server
        }

        nonisolated func endNow(in folder: URL) {}
    }

    private final class FakeServer: PreviewServer, @unchecked Sendable {
        let address: URL
        let log = "the log"
        private let lock = NSLock()
        private var isOver = false
        var isStopped: Bool { lock.withLock { isOver } }

        init(port: Int) { address = URL(string: "http://127.0.0.1:\(port)")! }
        func stop() { lock.withLock { isOver = true } }
        func ended() async { while !isStopped { try? await Task.sleep(for: .milliseconds(5)) } }
    }

    @Suite("The live preview")
    @MainActor
    struct SitePreviewTests {
        private let runner = FakeRunner()
        private let root = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        private let blog = Site(id: UUID(), name: "Blog", url: "https://example.com/blog.git")
        private let shop = Site(id: UUID(), name: "Shop", url: "https://example.com/shop.git")

        private final class Asked { var paths: [String] = [] }
        private let asked = Asked()

        private func folder(_ site: Site) -> URL { root.appendingPathComponent(site.id.uuidString) }

        /// A preview whose sites have been allowed, unless said otherwise.
        private func preview(allowed: Bool = true, supported: Bool = true) throws -> SitePreview {
            if allowed {
                for site in [blog, shop] {
                    try FileManager.default.createDirectory(at: folder(site), withIntermediateDirectories: true)
                }
            }
            return SitePreview(runner: runner, folder: { [root] in root.appendingPathComponent($0.id.uuidString) }) {
                [asked] _, _, path in
                asked.paths.append(path)
                return PreviewPlan(
                    generator: supported ? "astro" : "", supported: supported, argv: ["node"], needs: [], limits: [],
                    page: path.isEmpty ? "" : "/\(path)/")
            }
        }

        private func post(_ site: Site, _ path: String) -> SitePreview.Post {
            SitePreview.Post(site: site, collection: "posts", path: path)
        }

        private func until(_ what: @MainActor () -> Bool) async throws {
            for _ in 0..<400 where !what() { try await Task.sleep(for: .milliseconds(5)) }
            #expect(what())
        }

        @Test func nothingRunsUntilTheWindowIsOpen() async throws {
            let preview = try preview()
            preview.show(post(blog, "a"))
            try await Task.sleep(for: .milliseconds(50))
            #expect(asked.paths.isEmpty && runner.commands.isEmpty)
            preview.open()
            try await until { preview.state == .ready }
            #expect(preview.address?.absoluteString == "http://127.0.0.1:4000/a/")
        }

        @Test func aSiteIsRunOnlyOnceItIsAllowed() async throws {
            let preview = try preview(allowed: false)
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .asks }
            // Typing goes on while it asks.
            preview.show(post(blog, "a"))
            try await Task.sleep(for: .milliseconds(50))
            #expect(asked.paths.isEmpty && runner.commands.isEmpty)
            preview.allow()
            try await until { preview.state == .ready }
        }

        /// The App Store build: the script comes first, then the question about the site.
        @Test func theScriptIsSavedBeforeAnythingElse() async throws {
            runner.isSetUp = false
            let preview = try preview(allowed: false)
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .needsScript }
            preview.show(post(blog, "a"))
            try await Task.sleep(for: .milliseconds(50))
            #expect(asked.paths.isEmpty && runner.commands.isEmpty)
            preview.saveScript(at: runner.script)
            try await until { preview.state == .asks }
            preview.allow()
            try await until { preview.state == .ready }
        }

        /// The user can read all of the script before saving it. It is shown as a log is, which looks for errors.
        @Test func theScriptIsShownWhole() throws {
            let log = PreviewScriptSheet.log(of: runner)
            #expect(log.lines.joined(separator: "\n") + "\n" == PreviewScript.text)
            #expect(DeployHistory.firstError(log.lines) == nil)
            #expect(log.lines.map(DeployHistory.clean) == log.lines)
        }

        @Test func aScriptSavedElsewhereIsAskedForAgain() async throws {
            runner.isSetUp = false
            let preview = try preview()
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .needsScript }
            preview.saveScript(at: URL(fileURLWithPath: "/desktop/preview.sh"))
            #expect(preview.state == .failed("Elsewhere.", log: ""))
            preview.retry()
            try await until { preview.state == .needsScript }
        }

        private let packages = PreviewNeed(name: "Site packages", program: "", command: "pnpm install", url: "")

        private func previewThatLacksPackages() async throws -> SitePreview {
            runner.missing = [packages]
            let preview = try preview()
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .missing([packages]) }
            return preview
        }

        @Test func thePackagesAreInstalledAndThePreviewStarts() async throws {
            let preview = try await previewThatLacksPackages()
            runner.isSlow = true
            preview.install(packages)
            #expect(preview.state == .installing)
            // Typing goes on, and a second click does nothing.
            preview.show(post(blog, "a"))
            preview.install(packages)
            try await Task.sleep(for: .milliseconds(50))
            #expect(preview.state == .installing)
            runner.isSlow = false
            try await until { preview.state == .ready }
            #expect(runner.taken == ["pnpm install"])
        }

        @Test func anInstallThatFailsShowsItsLog() async throws {
            let preview = try await previewThatLacksPackages()
            runner.stepProblem = PreviewStartError(message: "It failed.", log: "no network")
            preview.install(packages)
            try await until { preview.state == .failed("It failed.", log: "no network") }
            preview.retry()
            try await until { preview.state == .missing([packages]) }
        }

        @Test func closingTheWindowEndsTheInstall() async throws {
            let preview = try await previewThatLacksPackages()
            runner.isSlow = true
            preview.install(packages)
            try await until { runner.taken.count == 1 }
            preview.close()
            try await until { runner.wasCancelled }
            #expect(preview.state == .idle)
        }

        /// Or it would write in the folder again.
        @Test func removingTheSiteWaitsForTheInstall() async throws {
            let preview = try await previewThatLacksPackages()
            runner.isSlow = true
            preview.install(packages)
            try await until { runner.taken.count == 1 }
            try await preview.remove(blog)
            #expect(runner.wasCancelled)
            #expect(!FileManager.default.fileExists(atPath: folder(blog).path))
        }

        @Test func anotherPostIsShownByTheSameServer() async throws {
            let preview = try preview()
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .ready }
            preview.show(post(blog, "b"))
            try await until { preview.address?.path() == "/b/" }
            #expect(runner.servers.count == 1)
            #expect(!runner.servers[0].isStopped)
        }

        @Test func aPostOfAnotherSiteStopsTheFirstSitesServer() async throws {
            let preview = try preview()
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .ready }
            preview.show(post(shop, "s"))
            try await until { preview.address?.absoluteString == "http://127.0.0.1:4001/s/" }
            #expect(runner.servers[0].isStopped)
            #expect(!runner.servers[1].isStopped)
        }

        @Test func closingTheWindowStopsTheServer() async throws {
            let preview = try preview()
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .ready }
            preview.close()
            #expect(runner.servers[0].isStopped)
            #expect(preview.state == .idle)
            preview.open()
            try await until { preview.state == .ready }
            #expect(runner.servers.count == 2)
        }

        @Test func closingWhileItStartsLeavesNothingRunning() async throws {
            let preview = try preview()
            runner.isSlow = true
            preview.show(post(blog, "a"))
            preview.open()
            try await until { runner.commands.count == 1 }
            preview.close()
            runner.isSlow = false
            try await Task.sleep(for: .milliseconds(80))
            #expect(runner.servers.filter { !$0.isStopped }.isEmpty)
            #expect(preview.state == .idle)
        }

        @Test func whatIsMissingIsListedAndCheckedAgain() async throws {
            let preview = try preview()
            let node = PreviewNeed(name: "Node.js", program: "node", command: "brew install node", url: "")
            runner.missing = [node]
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .missing([node]) }
            // A save does not start it; the user does.
            runner.missing = []
            preview.show(post(blog, "a"))
            try await Task.sleep(for: .milliseconds(50))
            #expect(preview.state == .missing([node]))
            preview.retry()
            try await until { preview.state == .ready }
        }

        @Test func aFailureShowsTheLogAndCanBeTriedAgain() async throws {
            let preview = try preview()
            runner.problem = PreviewStartError(message: "It stopped.", log: "no config")
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .failed("It stopped.", log: "no config") }
            runner.problem = nil
            preview.retry()
            try await until { preview.state == .ready }
        }

        @Test func aServerThatEndsByItselfIsAFailure() async throws {
            let preview = try preview()
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .ready }
            runner.servers[0].stop()
            try await until { preview.state == .failed(SitePreview.endedByItself, log: "the log") }
            #expect(preview.address == nil)
        }

        @Test func aSiteWithoutAPreviewSaysSo() async throws {
            let preview = try preview(supported: false)
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .unavailable }
            #expect(runner.commands.isEmpty)
        }

        @Test func removingASiteStopsItsServerAndDeletesItsFolder() async throws {
            let preview = try preview()
            preview.show(post(blog, "a"))
            preview.open()
            try await until { preview.state == .ready }
            try await preview.remove(blog)
            #expect(runner.servers[0].isStopped)
            #expect(!FileManager.default.fileExists(atPath: folder(blog).path))
            #expect(FileManager.default.fileExists(atPath: folder(shop).path))
            #expect(preview.state == .idle)
        }

        @Test func theFootSaysWhatThePreviewLacks() {
            func notes(_ limits: [PreviewLimit], page: String = "/a/", post: SitePreview.Post) -> [String] {
                SitePreview.notes(
                    PreviewPlan(generator: "eleventy", supported: true, argv: [], needs: [], limits: limits, page: page),
                    post: post)
            }
            #expect(notes([], post: post(blog, "a")).isEmpty)
            #expect(notes([PreviewLimit(kind: "submodule", paths: ["themes/t"])], post: post(blog, "a"))
                == ["The submodule themes/t is not in the preview."])
            #expect(notes([PreviewLimit(kind: "link", paths: ["a", "b"])], post: post(blog, "a"))
                == ["2 symbolic links are not in the preview."])
            #expect(notes([PreviewLimit(kind: "network", paths: [])], post: post(blog, "a"))
                == ["Other devices on your network can open this preview."])
            #expect(notes([], page: "", post: post(blog, "")).first?.contains("once it is saved") == true)
            #expect(notes([], page: "", post: post(blog, "a")).first?.contains("front page") == true)
            // A single file has no page of its own to miss.
            #expect(notes([], page: "", post: SitePreview.Post(site: blog, collection: "", path: "nav.yml")).isEmpty)
        }

        @Test func onlyThePreviewsOwnPagesStayInTheWindow() throws {
            for (address, isOwn) in [
                ("http://127.0.0.1:4000/a/", true), ("http://localhost:4000/a/", true), ("about:blank", true),
                ("https://example.com/", false), ("http://127.0.0.1.example.com/", false), ("mailto:a@example.com", false),
            ] {
                let url = try #require(URL(string: address))
                #expect(PreviewWeb.isOwn(url) == isOwn, "\(address)")
            }
        }
    }
#endif
