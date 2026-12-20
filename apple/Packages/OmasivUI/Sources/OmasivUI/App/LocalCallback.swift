#if DEBUG
    import Foundation
    import Network
    import OmasivKit

    /// Waits on this device for the answer of Bluesky's development sign-in, which can't come back to an app's own address
    /// (ADR 0156). Only programs on this device can reach it, and it is not in a release build.
    @MainActor
    final class LocalCallback {
        var onAnswer: (URL) -> Void = { _ in }
        private var listener: NWListener?
        private var starting: CheckedContinuation<String, any Error>?

        /// - Returns: the address to come back to.
        func start() async throws -> String {
            let settings = NWParameters.tcp
            settings.requiredLocalEndpoint = .hostPort(host: "127.0.0.1", port: .any)
            let listener = try NWListener(using: settings)
            self.listener = listener
            listener.newConnectionHandler = { connection in
                MainActor.assumeIsolated { [weak self] in self?.read(connection) }
            }
            listener.stateUpdateHandler = { state in
                MainActor.assumeIsolated { [weak self] in self?.changed(state) }
            }
            return try await withCheckedThrowingContinuation { starting in
                self.starting = starting
                listener.start(queue: .main)
            }
        }

        func stop() {
            listener?.cancel()
            listener = nil
            resume(.failure(CancellationError()))
        }

        private func changed(_ state: NWListener.State) {
            switch state {
            case .ready:
                guard let port = listener?.port else { return }
                resume(.success("http://127.0.0.1:\(port.rawValue)\(SignInCallback.path)"))
            case .failed(let error), .waiting(let error): resume(.failure(error))
            default: break
            }
        }

        private func resume(_ result: Result<String, any Error>) {
            starting?.resume(with: result)
            starting = nil
        }

        private func read(_ connection: NWConnection) {
            connection.start(queue: .main)
            // The address is in the first line, so the first piece has all that matters.
            connection.receive(minimumIncompleteLength: 1, maximumLength: 16_384) { data, _, _, _ in
                MainActor.assumeIsolated { [weak self] in
                    let answer = Self.address(data ?? Data())
                    let page = answer == nil ? "Not found" : "You can close this page and go back to Omasiv."
                    let reply = """
                        HTTP/1.1 \(answer == nil ? "404 Not Found" : "200 OK")\r
                        Content-Type: text/plain; charset=utf-8\r
                        Content-Length: \(page.utf8.count)\r
                        Connection: close\r
                        \r
                        \(page)
                        """
                    connection.send(
                        content: Data(reply.utf8),
                        completion: .contentProcessed { _ in
                            connection.cancel()
                            MainActor.assumeIsolated { if let answer { self?.onAnswer(answer) } }
                        })
                }
            }
        }

        /// The address that a browser asks for, when it is the sign-in's.
        static func address(_ request: Data) -> URL? {
            let line = String(decoding: request.prefix { $0 != 13 }, as: UTF8.self).split(separator: " ")
            guard line.count == 3, line[0] == "GET", line[1].hasPrefix("\(SignInCallback.path)?") else { return nil }
            return URL(string: "http://127.0.0.1\(line[1])")
        }
    }
#endif
