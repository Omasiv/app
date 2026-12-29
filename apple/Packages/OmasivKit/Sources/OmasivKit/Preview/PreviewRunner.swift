#if os(macOS)
    import Foundation

    /// Runs a site's generator for the live preview (ADR 0267). The core says what to run; how it is started depends on how
    /// the app was distributed (ADR 0101).
    public protocol PreviewRunner: Sendable {
        /// The needs that are not met: a program that is not installed, and every step the core found missing.
        func missing(_ needs: [PreviewNeed], in folder: URL) async -> [PreviewNeed]
        /// Starts the command in the folder, and returns once its server answers. "{port}" becomes a free port.
        func start(_ command: [String], in folder: URL) async throws -> any PreviewServer
        /// Ends the server in the folder before it returns, also one that is still starting: the app quits.
        nonisolated func endNow(in folder: URL)
    }

    /// A generator that is serving a site.
    public protocol PreviewServer: AnyObject, Sendable {
        var address: URL { get }
        /// The end of what it printed.
        var log: String { get }
        /// Ends it and everything it started.
        func stop()
        /// Returns once it has ended, by itself or not.
        func ended() async
    }

    /// Why a generator did not start, with what it printed.
    public struct PreviewStartError: LocalizedError, Sendable {
        public let message: String
        public let log: String

        public init(message: String, log: String) {
            self.message = message
            self.log = log
        }

        public var errorDescription: String? { message }
    }

    /// Starts the generator as a process of the app's own. A sandboxed app can't.
    public actor LocalPreviewRunner: PreviewRunner {
        private let home: URL
        private let timeout: Duration
        private let readPath: @Sendable () async -> String
        private var path: String?

        public init() {
            self.init(home: FileManager.default.homeDirectoryForCurrentUser, timeout: .seconds(90)) {
                await TerminalPath.read()
            }
        }

        init(home: URL, timeout: Duration, readPath: @escaping @Sendable () async -> String) {
            self.home = home
            self.timeout = timeout
            self.readPath = readPath
        }

        public func missing(_ needs: [PreviewNeed], in folder: URL) async -> [PreviewNeed] {
            // Read again each time: the user may have just installed what was missing.
            path = nil
            let path = await path(for: folder)
            return needs.filter { $0.program.isEmpty || Self.find($0.program, on: path) == nil }
        }

        public func start(_ command: [String], in folder: URL) async throws -> any PreviewServer {
            LeftServer.end(in: folder)
            let path = await path(for: folder)
            guard let name = command.first, let program = Self.find(name, on: path) else {
                throw PreviewStartError(message: "\(command.first ?? "The generator") is not installed.", log: "")
            }
            let port = try Self.freePort()
            var environment = ProcessInfo.processInfo.environment.filter { !$0.key.hasPrefix("DYLD_") }
            environment["PATH"] = path
            let server = try LocalServer(
                program: program,
                arguments: command.dropFirst().map { $0.replacingOccurrences(of: "{port}", with: String(port)) },
                environment: environment, folder: folder, port: port)
            do {
                try await Self.waitUntilServing(server, timeout: timeout)
            } catch {
                server.stop()
                throw error
            }
            return server
        }

        public nonisolated func endNow(in folder: URL) { LeftServer.end(in: folder) }

        static func waitUntilServing(_ server: some StartedServer, timeout: Duration) async throws {
            let end = ContinuousClock.now + timeout
            while !answers(port: server.address.port ?? 0) {
                if server.hasEnded {
                    // The last of what it printed is still on its way.
                    try await Task.sleep(for: .milliseconds(100))
                    throw PreviewStartError(message: "The site's generator stopped before the site was ready.", log: server.log)
                }
                if ContinuousClock.now > end {
                    throw PreviewStartError(message: "The site's generator took too long to start.", log: server.log)
                }
                try await Task.sleep(for: .milliseconds(150))
            }
        }

        /// The user's PATH, with the Node version the site asks for first.
        private func path(for folder: URL) async -> String {
            let users: String
            if let path {
                users = path
            } else {
                users = await readPath()
                path = users
            }
            guard let node = NodeVersions.folder(for: folder, home: home) else { return users }
            return node.path + ":" + users
        }

        static func find(_ program: String, on path: String) -> URL? {
            let places = program.contains("/") ? [program] : path.split(separator: ":").map { "\($0)/\(program)" }
            return places.first { FileManager.default.isExecutableFile(atPath: $0) }.map { URL(fileURLWithPath: $0) }
        }

        /// Whether something listens on a port of this computer.
        static func answers(port: Int) -> Bool {
            withSocket(port: port) { connect($0, $1, $2) == 0 } ?? false
        }

        private static func freePort() throws -> Int {
            let port = withSocket(port: 0) { socket, address, length -> Int? in
                guard bind(socket, address, length) == 0 else { return nil }
                var bound = sockaddr_in()
                var size = length
                let named = withUnsafeMutablePointer(to: &bound) {
                    $0.withMemoryRebound(to: sockaddr.self, capacity: 1) { getsockname(socket, $0, &size) }
                }
                return named == 0 ? Int(UInt16(bigEndian: bound.sin_port)) : nil
            }
            guard let port = port ?? nil else {
                throw PreviewStartError(message: "There is no free port for the preview.", log: "")
            }
            return port
        }

        private static func withSocket<T>(port: Int, _ body: (Int32, UnsafePointer<sockaddr>, socklen_t) -> T) -> T? {
            let socket = Darwin.socket(AF_INET, SOCK_STREAM, 0)
            guard socket >= 0 else { return nil }
            defer { close(socket) }
            var address = sockaddr_in()
            address.sin_len = UInt8(MemoryLayout<sockaddr_in>.size)
            address.sin_family = sa_family_t(AF_INET)
            address.sin_port = UInt16(port).bigEndian
            address.sin_addr.s_addr = inet_addr("127.0.0.1")
            return withUnsafePointer(to: &address) {
                $0.withMemoryRebound(to: sockaddr.self, capacity: 1) {
                    body(socket, $0, socklen_t(MemoryLayout<sockaddr_in>.size))
                }
            }
        }
    }

    /// A server that may not answer yet.
    protocol StartedServer: PreviewServer {
        var hasEnded: Bool { get }
    }

    /// The end of something, to wait for.
    final class Ending: @unchecked Sendable {
        private let lock = NSLock()
        private var over = false
        private var waiting: [CheckedContinuation<Void, Never>] = []

        var isOver: Bool { lock.withLock { over } }

        func wait() async {
            await withCheckedContinuation { continuation in
                let isOver = lock.withLock {
                    if !over { waiting.append(continuation) }
                    return over
                }
                if isOver { continuation.resume() }
            }
        }

        func finish() {
            let waiting = lock.withLock {
                over = true
                defer { self.waiting = [] }
                return self.waiting
            }
            for one in waiting { one.resume() }
        }
    }

    /// A generator the app started. It leads a process group of its own, so what it starts ends with it.
    final class LocalServer: StartedServer, @unchecked Sendable {
        let address: URL
        private let process = Process()
        private let folder: URL
        private let output = Tail()
        private let ending = Ending()

        init(program: URL, arguments: [String], environment: [String: String], folder: URL, port: Int) throws {
            address = URL(string: "http://127.0.0.1:\(port)")!
            self.folder = folder
            process.executableURL = program
            process.arguments = arguments
            process.environment = environment
            process.currentDirectoryURL = folder
            process.standardInput = FileHandle.nullDevice
            let pipe = Pipe()
            process.standardOutput = pipe
            process.standardError = pipe
            output.read(pipe.fileHandleForReading)
            process.terminationHandler = { [weak self] _ in self?.finish() }
            try process.run()
            LeftServer.note(process.processIdentifier, in: folder)
        }

        var log: String { output.text }

        var hasEnded: Bool { ending.isOver }

        func ended() async { await ending.wait() }

        func stop() {
            let group = process.processIdentifier
            guard killpg(group, SIGTERM) == 0 else { return }
            // What does not end when asked is made to.
            DispatchQueue.global().asyncAfter(deadline: .now() + 3) { killpg(group, SIGKILL) }
        }

        private func finish() {
            // What it started may still run, and hold the port.
            stop()
            LeftServer.forget(process.processIdentifier, in: folder)
            ending.finish()
        }
    }

    /// The end of what a process prints.
    final class Tail: @unchecked Sendable {
        private static let most = 32 << 10
        private let lock = NSLock()
        private var data = Data()

        var text: String { lock.withLock { String(decoding: data, as: UTF8.self) } }

        func read(_ handle: FileHandle) {
            handle.readabilityHandler = { [weak self] handle in
                let more = handle.availableData
                guard !more.isEmpty else {
                    handle.readabilityHandler = nil
                    return
                }
                self?.add(more)
            }
        }

        private func add(_ more: Data) {
            lock.withLock {
                data.append(more)
                if data.count > Self.most { data = Data(data.suffix(Self.most)) }
            }
        }
    }

    /// A note beside the preview's folder of the server that runs in it, so that one left by a crash is ended by the next
    /// start. A process id is used again, so the time it started must match too.
    struct LeftServer: Codable {
        let pid: Int32
        let startedAt: Int

        static func file(for folder: URL) -> URL {
            folder.deletingLastPathComponent().appendingPathComponent(folder.lastPathComponent + ".server.json")
        }

        static func note(_ pid: Int32, in folder: URL) {
            guard let startedAt = startTime(of: pid) else { return }
            // Without the note a crash leaves the server running; the preview itself still works.
            try? JSONEncoder().encode(LeftServer(pid: pid, startedAt: startedAt)).write(to: file(for: folder))
        }

        /// - Parameter pid: only if the note is about this one; a newer server may have taken its place.
        static func forget(_ pid: Int32? = nil, in folder: URL) {
            if let pid, read(in: folder)?.pid != pid { return }
            try? FileManager.default.removeItem(at: file(for: folder))
        }

        static func end(in folder: URL) {
            guard let left = read(in: folder) else { return }
            if startTime(of: left.pid) == left.startedAt { killpg(left.pid, SIGKILL) }
            forget(in: folder)
        }

        private static func read(in folder: URL) -> LeftServer? {
            (try? Data(contentsOf: file(for: folder))).flatMap { try? JSONDecoder().decode(LeftServer.self, from: $0) }
        }

        /// When a process started, in microseconds; nil when there is none.
        private static func startTime(of pid: Int32) -> Int? {
            var info = kinfo_proc()
            var size = MemoryLayout<kinfo_proc>.stride
            var name = [CTL_KERN, KERN_PROC, KERN_PROC_PID, pid]
            guard sysctl(&name, 4, &info, &size, nil, 0) == 0, size > 0 else { return nil }
            let time = info.kp_proc.p_starttime
            return time.tv_sec * 1_000_000 + Int(time.tv_usec)
        }
    }
#endif
