#if os(macOS)
    import Foundation

    /// The PATH the user's terminal has. An app gets a short one, without Homebrew or a version manager.
    enum TerminalPath {
        static let mark = "omasiv-path"

        /// Asks the user's shell. It must be an interactive one, since version managers are often set up only for those.
        /// Homebrew's folders are added, and are all there is besides the app's own when the shell does not answer.
        static func read() async -> String {
            let environment = ProcessInfo.processInfo.environment
            let shell = environment["SHELL"] ?? "/bin/zsh"
            let said = await say(shell, "echo \(mark); /usr/bin/printenv PATH; echo \(mark)", for: .seconds(5))
            let home = FileManager.default.homeDirectoryForCurrentUser.path
            return joined([
                path(in: said), environment["PATH"],
                "/opt/homebrew/bin:/usr/local/bin:\(home)/.local/bin:\(home)/.cargo/bin",
            ])
        }

        /// The line between the marks; a shell's own files can print more round it.
        static func path(in said: String) -> String? {
            let parts = said.components(separatedBy: mark)
            guard parts.count >= 3 else { return nil }
            let path = parts[1].trimmingCharacters(in: .whitespacesAndNewlines)
            return path.isEmpty ? nil : path
        }

        static func joined(_ paths: [String?]) -> String {
            var folders: [Substring] = []
            for folder in paths.compactMap({ $0 }).flatMap({ $0.split(separator: ":") }) where !folders.contains(folder) {
                folders.append(folder)
            }
            return folders.joined(separator: ":")
        }

        /// What a shell prints for a command. It is ended when it takes too long, as when its files wait for an answer.
        private static func say(_ shell: String, _ command: String, for time: Duration) async -> String {
            let process = Process()
            process.executableURL = URL(fileURLWithPath: shell)
            process.arguments = ["-l", "-i", "-c", command]
            process.standardInput = FileHandle.nullDevice
            process.standardError = FileHandle.nullDevice
            let pipe = Pipe()
            process.standardOutput = pipe
            let output = Tail()
            output.read(pipe.fileHandleForReading)
            do { try process.run() } catch { return "" }
            let end = ContinuousClock.now + time
            // The marks, not the shell's end: something its files started can keep it waiting.
            while path(in: output.text) == nil, ContinuousClock.now < end {
                let isOver = !process.isRunning
                try? await Task.sleep(for: .milliseconds(50))
                if isOver { break }
            }
            if process.isRunning { killpg(process.processIdentifier, SIGKILL) }
            return output.text
        }
    }

    /// The Node version a site asks for, among those a version manager or Homebrew has installed.
    enum NodeVersions {
        private struct Installed {
            let version: [Int]
            let folder: URL
        }

        /// The folder with that version's `node`; nil when the site asks for none, or it is not installed.
        static func folder(
            for site: URL, home: URL, homebrew: [String] = ["/opt/homebrew/Cellar", "/usr/local/Cellar"]
        ) -> URL? {
            guard let asked = asked(by: site) else { return nil }
            let same = installed(home: home, homebrew: homebrew).filter { $0.version[0] == asked[0] }
                .sorted { $1.version.lexicographicallyPrecedes($0.version) }
            let exact = asked.count == 3 ? same.first { $0.version == asked } : nil
            return (exact ?? same.first)?.folder
        }

        /// The version in the site's own file. An alias such as "lts/*" is left to the user's PATH.
        private static func asked(by site: URL) -> [Int]? {
            for name in [".node-version", ".nvmrc", ".tool-versions"] {
                guard let text = try? String(contentsOf: site.appendingPathComponent(name), encoding: .utf8) else { continue }
                for line in text.split(whereSeparator: \.isNewline) {
                    let words = line.split(separator: " ").map(String.init)
                    guard let first = words.first, !first.hasPrefix("#") else { continue }
                    if name != ".tool-versions" { return version(first) }
                    if first == "nodejs", words.count > 1 { return version(words[1]) }
                }
            }
            return nil
        }

        /// "22", "v22.12" or "22.12.0".
        private static func version(_ text: String) -> [Int]? {
            let parts = (text.hasPrefix("v") ? text.dropFirst() : text[...]).split(separator: ".", omittingEmptySubsequences: false)
            let numbers = parts.compactMap { Int($0) }
            return numbers.count == parts.count && (1...3).contains(numbers.count) ? numbers : nil
        }

        private static func installed(home: URL, homebrew: [String]) -> [Installed] {
            let files = FileManager.default
            var found: [Installed] = []
            func look(in root: URL, bin: String = "bin") {
                for name in (try? files.contentsOfDirectory(atPath: root.path)) ?? [] {
                    let folder = root.appendingPathComponent(name).appendingPathComponent(bin, isDirectory: true)
                    // Homebrew's can end in a revision: 22.12.0_1.
                    guard let version = version(name.split(separator: "_").first.map(String.init) ?? name),
                        files.fileExists(atPath: folder.appendingPathComponent("node").path)
                    else { continue }
                    found.append(Installed(version: version, folder: folder))
                }
            }
            look(in: home.appendingPathComponent(".nvm/versions/node"))
            for fnm in [".local/share/fnm", "Library/Application Support/fnm", ".fnm"] {
                look(in: home.appendingPathComponent(fnm + "/node-versions"), bin: "installation/bin")
            }
            for manager in [".volta/tools/image/node", ".asdf/installs/nodejs", ".local/share/mise/installs/node"] {
                look(in: home.appendingPathComponent(manager))
            }
            for cellar in homebrew {
                for name in (try? files.contentsOfDirectory(atPath: cellar)) ?? []
                where name == "node" || name.hasPrefix("node@") {
                    look(in: URL(fileURLWithPath: cellar).appendingPathComponent(name))
                }
            }
            return found
        }
    }
#endif
