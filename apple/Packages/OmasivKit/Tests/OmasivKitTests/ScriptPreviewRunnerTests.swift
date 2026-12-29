#if os(macOS)
    import Foundation
    import Testing

    @testable import OmasivKit

    /// The script itself, started here by a process in place of `NSUserUnixTask`, which needs a sandboxed app.
    @Suite("The live preview's script", .serialized)
    struct ScriptPreviewRunnerTests {
        private let root = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)

        private func folder(_ name: String) throws -> URL {
            let dir = root.appendingPathComponent(name, isDirectory: true)
            try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
            return dir
        }

        private func runner(timeout: Duration = .seconds(20), installed: Bool = true) throws -> ScriptPreviewRunner {
            let scripts = try folder("it's scripts")
            let home = try folder("home")
            let runner = ScriptPreviewRunner(scripts: scripts, timeout: timeout) { script, arguments, input, output, done in
                let process = Process()
                process.executableURL = script
                process.arguments = arguments
                process.environment = ["HOME": home.path, "SHELL": "/bin/sh", "PATH": "/usr/bin:/bin"]
                process.standardInput = input
                process.standardOutput = output
                process.standardError = output
                // As the system does it: a script that fails is an error.
                process.terminationHandler = { done($0.terminationStatus == 0 ? nil : CocoaError(.executableLoad)) }
                try process.run()
                return process
            }
            if installed { try runner.install(at: runner.script) }
            return runner
        }

        /// A server that a shell starts and waits for, as npm and bundle do.
        private let serve = ["/bin/sh", "-c", "echo \"in $PWD\"; /usr/bin/nc -lk 127.0.0.1 {port} & wait"]

        @Test func aServerIsStartedInTheFolderAndStoppedWithItsChildren() async throws {
            let server = try await runner().start(serve, in: folder("a site"))
            #expect(try await PortCheck.isOpen(server.address))
            #expect(server.log.contains("/a site"))
            server.stop()
            await server.ended()
            #expect(try await PortCheck.isGone(server.address))
        }

        /// One that does not end when it is asked to is made to.
        @Test func aServerThatRefusesToStopIsStopped() async throws {
            let stubborn = ["/bin/sh", "-c", "trap '' TERM; /usr/bin/nc -lk 127.0.0.1 {port} & while :; do sleep 0.2; done"]
            let server = try await runner().start(stubborn, in: folder("site"))
            server.stop()
            await server.ended()
            #expect(try await PortCheck.isGone(server.address))
        }

        @Test func aServerThatEndsBeforeItAnswersFailsWithItsLog() async throws {
            let site = try folder("site")
            let error = await #expect(throws: PreviewStartError.self) {
                _ = try await runner().start(["/bin/sh", "-c", "echo no config >&2; exit 3"], in: site)
            }
            #expect(error?.log.contains("no config") == true)
        }

        @Test func onlyProgramsThatAreNotInstalledAreMissing() async throws {
            let needs = [
                PreviewNeed(name: "Shell", program: "sh", command: "", url: ""),
                PreviewNeed(name: "Nothing", program: "no-such-program", command: "", url: ""),
                PreviewNeed(name: "Site packages", program: "", command: "npm install", url: ""),
            ]
            let missing = try await runner().missing(needs, in: folder("site"))
            #expect(missing.map(\.name) == ["Nothing", "Site packages"])
        }

        @Test func theSitesNodeVersionIsChosen() async throws {
            let runner = try runner()
            for version in ["v18.20.0", "v22.1.0", "v22.12.0", "v22.9.0"] {
                let bin = try folder("home/.nvm/versions/node/\(version)/bin")
                let node = bin.appendingPathComponent("node")
                try Data("#!/bin/sh\necho chose \(version)\nexit 1\n".utf8).write(to: node)
                try FileManager.default.setAttributes([.posixPermissions: 0o755], ofItemAtPath: node.path)
            }
            for (file, text, version) in [
                (".nvmrc", "22\n", "v22.12.0"), (".nvmrc", "v22.1.0", "v22.1.0"), (".node-version", "# ours\n22.12\n", "v22.12.0"),
                (".tool-versions", "ruby 3.3.0\nnodejs 18.20.0\n", "v18.20.0"),
            ] {
                let site = try folder(UUID().uuidString)
                try Data(text.utf8).write(to: site.appendingPathComponent(file))
                let error = await #expect(throws: PreviewStartError.self) { _ = try await runner.start(["node"], in: site) }
                #expect(error?.log.contains("chose \(version)") == true, "\(file) \(text): \(error?.log ?? "")")
            }
        }

        private func step(_ command: String) -> PreviewNeed {
            PreviewNeed(name: "Site packages", program: "", command: command, url: "")
        }

        @Test func aStepIsRunInTheFolder() async throws {
            let site = try folder("it's a site")
            try await runner().take(step("test -d . && echo done > installed"), in: site)
            #expect(FileManager.default.fileExists(atPath: site.appendingPathComponent("installed").path))
        }

        @Test func aStepThatFailsSaysWhatItPrinted() async throws {
            let site = try folder("site")
            let error = await #expect(throws: PreviewStartError.self) {
                try await runner().take(step("echo no network >&2; exit 4"), in: site)
            }
            #expect(error?.log.contains("no network") == true)
        }

        /// Closing the window ends it, before the call returns.
        @Test func aCancelledStepIsEnded() async throws {
            let site = try folder("site")
            let runner = try runner()
            let need = step("echo go > began; sleep 30; echo late > ended")
            let taking = Task { try await runner.take(need, in: site) }
            let began = site.appendingPathComponent("began").path
            for _ in 0..<200 where !FileManager.default.fileExists(atPath: began) { try await Task.sleep(for: .milliseconds(50)) }
            #expect(FileManager.default.fileExists(atPath: began))
            let start = ContinuousClock.now
            taking.cancel()
            await #expect(throws: CancellationError.self) { try await taking.value }
            #expect(ContinuousClock.now - start < .seconds(10))
        }

        @Test func anOldScriptIsSavedAgain() throws {
            let runner = try runner(installed: false)
            #expect(!runner.isSetUp)
            try Data("#!/bin/bash\n".utf8).write(to: runner.script)
            #expect(!runner.isSetUp)
            try runner.install(at: runner.script)
            #expect(runner.isSetUp)
            #expect(FileManager.default.isExecutableFile(atPath: runner.script.path))
        }

        /// It runs only from the one folder, so a script saved elsewhere would do nothing.
        @Test func aScriptSavedElsewhereIsRefused() throws {
            let runner = try runner(installed: false)
            let elsewhere = try folder("desktop").appendingPathComponent(runner.script.lastPathComponent)
            #expect(throws: PreviewStartError.self) { try runner.install(at: elsewhere) }
            #expect(!FileManager.default.fileExists(atPath: elsewhere.path))
        }
    }
#endif
