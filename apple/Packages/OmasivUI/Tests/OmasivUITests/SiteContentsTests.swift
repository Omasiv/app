#if os(macOS)
    import Foundation
    import OmasivKit
    import OmasivSync
    import Testing

    @testable import OmasivUI

    /// The sidebar reads a site's collections again when `siteContents` changes for it.
    @Suite("A site's contents that arrive while it is open")
    @MainActor
    struct SiteContentsTests {
        private let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)

        private func makeModel() -> AppModel {
            AppModel(
                dataDir: dir.appendingPathComponent("data", isDirectory: true), credentials: MemoryCredentialStore(),
                signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
                cloud: MemoryStateBacking(), namespace: "test")
        }

        private func git(_ args: String..., at folder: URL) throws {
            let process = Process()
            process.executableURL = URL(fileURLWithPath: "/usr/bin/git")
            process.arguments =
                ["-c", "user.name=T", "-c", "user.email=t@example.com", "-c", "commit.gpgsign=false"] + args
            process.currentDirectoryURL = folder
            process.standardOutput = FileHandle.nullDevice
            process.standardError = FileHandle.nullDevice
            try process.run()
            process.waitUntilExit()
            #expect(process.terminationStatus == 0, "git \(args)")
        }

        private func write(_ path: String, _ text: String, in folder: URL) throws {
            let file = folder.appendingPathComponent(path)
            try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
            try Data(text.utf8).write(to: file)
        }

        /// A site with one collection, in a repository on this Mac.
        private func repository() throws -> URL {
            let folder = dir.appendingPathComponent("origin", isDirectory: true)
            try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
            try write("omasiv.yml", "version: 1\ncollections:\n  - name: posts\n    path: posts\n    fields:\n      - { name: title, type: string }\n", in: folder)
            try write("posts/one.md", "---\ntitle: One\n---\nText.\n", in: folder)
            try git("init", "-q", "-b", "main", at: folder)
            try git("add", ".", at: folder)
            try git("commit", "-q", "-m", "Start", at: folder)
            return folder
        }

        @Test func gettingASiteThatCameFromAnotherDeviceSaysThatItsContentsAreHere() async throws {
            let model = makeModel()
            let site = Site(name: "blog", url: try repository().absoluteString)
            await #expect(throws: (any Error).self) { try await model.client.collections(site) }
            #expect(model.siteContents[site.id] == nil)
            try await model.download(site)
            #expect(model.siteContents[site.id] == 1)
            #expect(try await model.client.collections(site).map(\.name) == ["posts"])
        }

        @Test func aDownloadThatFailsSaysNothing() async {
            let model = makeModel()
            let site = Site(name: "blog", url: dir.appendingPathComponent("nothing").absoluteString)
            await #expect(throws: (any Error).self) { try await model.download(site) }
            #expect(model.siteContents.isEmpty)
        }

        @Test func aSyncThatBringsACollectionSaysSo() async throws {
            let model = makeModel()
            let origin = try repository()
            let site = Site(name: "blog", url: origin.absoluteString)
            try await model.download(site)
            try write(
                "omasiv.yml",
                "version: 1\ncollections:\n  - name: posts\n    path: posts\n    fields:\n      - { name: title, type: string }\n  - name: notes\n    path: notes\n    fields:\n      - { name: title, type: string }\n", in: origin)
            try git("commit", "-q", "-a", "-m", "Notes", at: origin)
            await model.syncSite(site)
            #expect(model.siteSyncs[site.id]?.problem == nil)
            #expect(model.siteContents[site.id] == 2)
            #expect(try await model.client.collections(site).map(\.name) == ["posts", "notes"])
        }
    }
#endif
