#if os(macOS)
    import Foundation

    /// What the App Store build needs besides a runner: a script that the user saves once, and a way to install a site's
    /// packages. macOS keeps Terminal out of a sandboxed app's folders, so the user can't do that there.
    public protocol PreviewSetup: Sendable {
        /// Where the script must be.
        var script: URL { get }
        /// What is in it, for the user to read first.
        var text: String { get }
        /// Whether this version of the script is there.
        var isSetUp: Bool { get }
        /// Writes the script to the place the user chose in a save panel.
        func install(at url: URL) throws
        /// Runs a step that the core found missing, such as "pnpm install", and returns once it is done. When the task is
        /// cancelled the step is ended first.
        func take(_ step: PreviewNeed, in folder: URL) async throws
    }

    /// Starts the generator from the App Store build (ADR 0267). A sandboxed app can't start the user's programs, but the
    /// system runs a script for it, outside the sandbox, from a folder that only the user can write to.
    public struct ScriptPreviewRunner: PreviewRunner, PreviewSetup {
        /// Starts the script. What it returns is kept until the script ends.
        typealias Launch = @Sendable (
            _ script: URL, _ arguments: [String], _ input: Pipe, _ output: Pipe,
            _ done: @escaping @Sendable ((any Error)?) -> Void
        ) throws -> AnyObject

        public let script: URL
        private let timeout: Duration
        private let launch: Launch

        /// Nil when the system gives the app no folder for scripts.
        public init?() {
            guard
                let scripts = try? FileManager.default.url(
                    for: .applicationScriptsDirectory, in: .userDomainMask, appropriateFor: nil, create: false)
            else { return nil }
            self.init(scripts: scripts, timeout: .seconds(90)) { script, arguments, input, output, done in
                let task = try NSUserUnixTask(url: script)
                task.standardInput = input.fileHandleForReading
                task.standardOutput = output.fileHandleForWriting
                task.standardError = output.fileHandleForWriting
                task.execute(withArguments: arguments) { error in
                    try? output.fileHandleForWriting.close()
                    done(error)
                }
                return task
            }
        }

        init(scripts: URL, timeout: Duration, launch: @escaping Launch) {
            script = scripts.appendingPathComponent("preview.sh")
            self.timeout = timeout
            self.launch = launch
        }

        // MARK: Setup

        public var text: String { PreviewScript.text }

        public var isSetUp: Bool {
            (try? Data(contentsOf: script)) == Data(text.utf8)
                && FileManager.default.isExecutableFile(atPath: script.path)
        }

        public func install(at url: URL) throws {
            guard url.standardizedFileURL.path == script.standardizedFileURL.path else {
                throw PreviewStartError(
                    message: "The script works only in the folder that the panel opens, under the name \(script.lastPathComponent).",
                    log: "")
            }
            // In place: the panel gives access to this file, not to one beside it.
            try Data(text.utf8).write(to: url)
            try FileManager.default.setAttributes([.posixPermissions: 0o755], ofItemAtPath: url.path)
        }

        // MARK: Running

        public func missing(_ needs: [PreviewNeed], in folder: URL) async -> [PreviewNeed] {
            let programs = needs.map(\.program).filter { !$0.isEmpty }
            guard !programs.isEmpty else { return needs }
            // A script that does not start says so when the generator is started.
            guard let run = try? ScriptRun(script, ["check", node(for: folder)] + programs, launch) else {
                return needs.filter(\.program.isEmpty)
            }
            await run.ending.wait()
            // The last of what it printed may still be on its way.
            for _ in 0..<20 where !run.log.contains(PreviewScript.checked) {
                try? await Task.sleep(for: .milliseconds(50))
            }
            let lacks = Set(run.log.split(whereSeparator: \.isNewline).map(String.init))
            return needs.filter { $0.program.isEmpty || lacks.contains(PreviewScript.lacks + $0.program) }
        }

        public func start(_ command: [String], in folder: URL) async throws -> any PreviewServer {
            let port = try Self.unusedPort()
            let command = command.map { $0.replacingOccurrences(of: "{port}", with: String(port)) }
            let server = ScriptServer(
                run: try ScriptRun(script, ["run", node(for: folder), folder.path] + command, launch), port: port)
            do {
                try await LocalPreviewRunner.waitUntilServing(server, timeout: timeout)
            } catch {
                server.stop()
                throw error
            }
            return server
        }

        public func take(_ step: PreviewNeed, in folder: URL) async throws {
            let run = try ScriptRun(
                script, ["run", node(for: folder), folder.path, "/bin/sh", "-c", step.command], launch)
            await withTaskCancellationHandler { await run.ending.wait() } onCancel: { run.stop() }
            try Task.checkCancellation()
            guard run.hasFailed else { return }
            // The last of what it printed is still on its way.
            try await Task.sleep(for: .milliseconds(100))
            throw PreviewStartError(message: "The site's packages could not be installed.", log: run.log)
        }

        /// The script ends the server when the app, and so the script's input, is gone.
        public func endNow(in folder: URL) {}

        private func node(for folder: URL) -> String {
            NodeVersions.asked(by: folder).map { $0.map(String.init).joined(separator: ".") } ?? "-"
        }

        /// The sandbox lets the app connect but not listen, so it can't ask the system for a free port.
        private static func unusedPort() throws -> Int {
            for _ in 0..<20 {
                let port = Int.random(in: 49152...65535)
                if !LocalPreviewRunner.answers(port: port) { return port }
            }
            throw PreviewStartError(message: "There is no free port for the preview.", log: "")
        }
    }

    /// A generator that the script started.
    private final class ScriptServer: StartedServer {
        let address: URL
        private let run: ScriptRun

        init(run: ScriptRun, port: Int) {
            self.run = run
            address = URL(string: "http://127.0.0.1:\(port)")!
        }

        var log: String { run.log }
        var hasEnded: Bool { run.ending.isOver }
        func stop() { run.stop() }
        func ended() async { await run.ending.wait() }
    }

    /// The script while it runs. It keeps itself, the task and the pipes until the script has ended: the system refuses to
    /// start it otherwise.
    private final class ScriptRun: @unchecked Sendable {
        let ending = Ending()
        private let input = Pipe()
        private let output = Pipe()
        private let printed = Tail()
        private let lock = NSLock()
        private var task: AnyObject?
        private var problem: String?

        init(_ script: URL, _ arguments: [String], _ launch: ScriptPreviewRunner.Launch) throws {
            printed.read(output.fileHandleForReading)
            let task = try launch(script, arguments, input, output) { self.finish($0) }
            lock.withLock { if !ending.isOver { self.task = task } }
        }

        /// What it printed, or why the system did not run it.
        var log: String {
            let text = printed.text
            return text.isEmpty ? lock.withLock { problem } ?? "" : text
        }

        /// The system gives an error when a script ends with one.
        var hasFailed: Bool { lock.withLock { problem != nil } }

        /// The script ends the generator when its input closes.
        func stop() { lock.withLock { try? input.fileHandleForWriting.close() } }

        private func finish(_ error: (any Error)?) {
            lock.withLock {
                problem = error?.localizedDescription
                task = nil
                ending.finish()
            }
        }
    }

    enum PreviewScript {
        static let lacks = "omasiv-lacks "
        static let checked = "omasiv-checked"

        /// The user saves this once. A changed text is saved again, so change it only when it must.
        static let text = #"""
            #!/bin/bash
            # Omasiv's live preview. The app can't start your programs itself, so it asks macOS to run this script.
            #
            #   preview.sh check <node version or -> <program>...            prints the programs that are not installed
            #   preview.sh run <node version or -> <folder> <command>...     runs the command in the folder
            #
            # The command ends when Omasiv closes this script's input, and so also when Omasiv quits or crashes.
            # You can delete this file. The preview then asks for it again.

            action=$1
            version=$2
            shift 2
            exec 3<&0 </dev/null
            set -m

            # The PATH of your terminal: your shell is asked, for five seconds at most.
            said=$(/usr/bin/mktemp -t omasiv) || exit 1
            "${SHELL:-/bin/zsh}" -l -i -c 'echo omasiv-path; /usr/bin/printenv PATH; echo omasiv-path' >"$said" 2>/dev/null 3<&- &
            shell=$!
            disown $shell
            for ((i = 0; i < 50; i++)); do
              [ "$(/usr/bin/grep -c omasiv-path "$said")" -ge 2 ] && break
              kill -0 $shell 2>/dev/null || break
              /bin/sleep 0.1
            done
            kill -KILL -- -$shell 2>/dev/null
            path=$(/usr/bin/awk '/omasiv-path/ { n++; next } n == 1' "$said")
            /bin/rm -f "$said"
            PATH="${path:+$path:}$PATH:/opt/homebrew/bin:/usr/local/bin:$HOME/.local/bin:$HOME/.cargo/bin"

            # The Node version the site asks for, among those installed: that one, or the newest with the same first number.
            nodes() {
              local bin name
              for bin in "$HOME"/.nvm/versions/node/*/bin "$HOME"/.local/share/fnm/node-versions/*/installation/bin \
                "$HOME/Library/Application Support"/fnm/node-versions/*/installation/bin \
                "$HOME"/.fnm/node-versions/*/installation/bin "$HOME"/.volta/tools/image/node/*/bin \
                "$HOME"/.asdf/installs/nodejs/*/bin "$HOME"/.local/share/mise/installs/node/*/bin \
                /opt/homebrew/Cellar/node/*/bin /opt/homebrew/Cellar/node@*/*/bin \
                /usr/local/Cellar/node/*/bin /usr/local/Cellar/node@*/*/bin; do
                [ -x "$bin/node" ] || continue
                name=${bin%/bin}
                name=${name%/installation}
                name=${name##*/}
                name=${name#v}
                name=${name%%_*}
                case $name in "${version%%.*}" | "${version%%.*}".*) echo "$name $bin" ;; esac
              done
            }
            if [ "$version" != - ]; then
              found=$(nodes | /usr/bin/sort -t. -k1,1n -k2,2n -k3,3n)
              node=$(echo "$found" | /usr/bin/awk -v v="$version" '$1 == v' | /usr/bin/tail -1)
              [ -n "$node" ] || node=$(echo "$found" | /usr/bin/tail -1)
              [ -n "$node" ] && PATH="${node#* }:$PATH"
            fi
            export PATH

            case $action in
              check)
                for program in "$@"; do
                  command -v "$program" >/dev/null || echo "omasiv-lacks $program"
                done
                echo omasiv-checked
                ;;
              run)
                cd "$1" || exit 1
                shift
                "$@" 3<&- &
                group=$!
                { /bin/cat <&3; kill -TERM -- -$group; /bin/sleep 3; kill -KILL -- -$group; } >/dev/null 2>&1 &
                watcher=$!
                disown $watcher
                wait $group
                code=$?
                kill -KILL -- -$watcher 2>/dev/null
                # What the command started may still run, and hold the port.
                if kill -TERM -- -$group 2>/dev/null; then
                  /bin/sleep 1
                  kill -KILL -- -$group 2>/dev/null
                fi
                exit $code
                ;;
            esac

            """#
    }
#endif
