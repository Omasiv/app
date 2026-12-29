#if os(macOS)
    import Foundation
    import Testing

    @testable import OmasivKit

    @Suite("The live preview's runner", .serialized)
    struct PreviewRunnerTests {
        private func folder() throws -> URL {
            let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
                .appendingPathComponent("site", isDirectory: true)
            try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
            return dir
        }

        /// A runner whose terminal's PATH is the system's, so the tests need nothing installed.
        private func runner(timeout: Duration = .seconds(20)) -> LocalPreviewRunner {
            LocalPreviewRunner(home: URL(fileURLWithPath: "/nonexistent"), timeout: timeout) { "/usr/bin:/bin" }
        }

        /// A small server in place of a generator, started by a shell that stays, as npm and bundle do.
        private let serve = [
            "/bin/sh", "-c", "echo \"in $PWD\"; /usr/bin/nc -lk 127.0.0.1 {port} & wait",
        ]

        private func isAnswering(_ address: URL) -> Bool { LocalPreviewRunner.answers(port: address.port ?? 0) }

        @Test func aServerIsStartedInTheFolderAndStoppedWithItsChildren() async throws {
            let dir = try folder()
            let server = try await runner().start(serve, in: dir)
            #expect(server.address.host() == "127.0.0.1")
            #expect(isAnswering(server.address))
            #expect(server.log.contains("/site"))
            server.stop()
            await server.ended()
            for _ in 0..<50 where isAnswering(server.address) { try await Task.sleep(for: .milliseconds(50)) }
            #expect(!isAnswering(server.address))
        }

        @Test func aServerThatEndsBeforeItAnswersFailsWithItsLog() async throws {
            let dir = try folder()
            let error = await #expect(throws: PreviewStartError.self) {
                _ = try await runner().start(["/bin/sh", "-c", "echo no config >&2; exit 3"], in: dir)
            }
            #expect(error?.log.contains("no config") == true)
        }

        @Test func aServerThatNeverAnswersIsStopped() async throws {
            let dir = try folder()
            let error = await #expect(throws: PreviewStartError.self) {
                _ = try await runner(timeout: .milliseconds(600)).start(["/bin/sh", "-c", "echo $$; sleep 30"], in: dir)
            }
            let pid = try #require(Int32(error?.log.trimmingCharacters(in: .whitespacesAndNewlines) ?? ""))
            for _ in 0..<50 where kill(pid, 0) == 0 { try await Task.sleep(for: .milliseconds(50)) }
            #expect(kill(pid, 0) != 0)
        }

        @Test func aServerLeftByACrashIsEndedByTheNextStart() async throws {
            let dir = try folder()
            let left = try await runner().start(serve, in: dir)
            // Another runner, as after a crash, knows of it only by its note beside the folder.
            let next = try await runner().start(serve, in: dir)
            for _ in 0..<50 where isAnswering(left.address) { try await Task.sleep(for: .milliseconds(50)) }
            #expect(!isAnswering(left.address))
            #expect(isAnswering(next.address))
            next.stop()
            await next.ended()
        }

        /// A process id is used again, so a note alone is no reason to end a program.
        @Test func aProgramThatIsNotTheNotedOneIsLeftAlone() async throws {
            let dir = try folder()
            let other = Process()
            other.executableURL = URL(fileURLWithPath: "/bin/sleep")
            other.arguments = ["30"]
            try other.run()
            defer { other.terminate() }
            let note = LeftServer(pid: other.processIdentifier, startedAt: 1)
            try JSONEncoder().encode(note).write(to: LeftServer.file(for: dir))
            LeftServer.end(in: dir)
            try await Task.sleep(for: .milliseconds(200))
            #expect(other.isRunning)
        }

        @Test func onlyProgramsThatAreNotInstalledAreMissing() async throws {
            let needs = [
                PreviewNeed(name: "Shell", program: "sh", command: "", url: ""),
                PreviewNeed(name: "Nothing", program: "no-such-program", command: "", url: ""),
                PreviewNeed(name: "Site packages", program: "", command: "npm install", url: ""),
            ]
            let missing = await runner().missing(needs, in: try folder())
            #expect(missing.map(\.name) == ["Nothing", "Site packages"])
        }

        // MARK: The PATH and Node

        @Test func thePathIsReadBetweenTheMarksOfAShellThatSaysMore() {
            let said = "welcome!\n\(TerminalPath.mark)\n/a/bin:/b/bin\n\(TerminalPath.mark)\nbye"
            #expect(TerminalPath.path(in: said) == "/a/bin:/b/bin")
            #expect(TerminalPath.path(in: "welcome!") == nil)
        }

        @Test func aFolderIsOnThePathOnce() {
            #expect(TerminalPath.joined(["/a:/b", nil, "/b:/c:"]) == "/a:/b:/c")
        }

        @Test func theSitesNodeVersionIsChosen() throws {
            let home = try folder()
            for version in ["v18.20.0", "v22.1.0", "v22.12.0", "v24.0.0"] {
                let bin = home.appendingPathComponent(".nvm/versions/node/\(version)/bin", isDirectory: true)
                try FileManager.default.createDirectory(at: bin, withIntermediateDirectories: true)
                try Data().write(to: bin.appendingPathComponent("node"))
            }
            let site = try folder()
            func chosen(_ file: String, _ text: String) throws -> String? {
                for old in [".node-version", ".nvmrc", ".tool-versions"] {
                    try? FileManager.default.removeItem(at: site.appendingPathComponent(old))
                }
                try Data(text.utf8).write(to: site.appendingPathComponent(file))
                return NodeVersions.folder(for: site, home: home, homebrew: [])?
                    .deletingLastPathComponent().lastPathComponent
            }
            #expect(try chosen(".nvmrc", "22\n") == "v22.12.0")
            #expect(try chosen(".nvmrc", "v22.1.0") == "v22.1.0")
            #expect(try chosen(".node-version", "# ours\n22.5") == "v22.12.0")
            #expect(try chosen(".tool-versions", "ruby 3.3.0\nnodejs 18.20.0\n") == "v18.20.0")
            // The newest of its major when that patch is not there.
            #expect(try chosen(".nvmrc", "24.9.9") == "v24.0.0")
            #expect(try chosen(".nvmrc", "20") == nil)
            #expect(try chosen(".nvmrc", "lts/*") == nil)
            try FileManager.default.removeItem(at: site.appendingPathComponent(".nvmrc"))
            #expect(NodeVersions.folder(for: site, home: home, homebrew: []) == nil)
        }
    }
#endif
