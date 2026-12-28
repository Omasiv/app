#if os(iOS)
    import BackgroundTasks
    import Foundation

    /// The phone's turns to look for builds and replies (ADR 0259). The system chooses when, and has one request at a time.
    @MainActor
    public enum RefreshTask {
        /// Listed in Info.plist under BGTaskSchedulerPermittedIdentifiers.
        private static let identifier = (Bundle.main.bundleIdentifier ?? "com.omasiv.app") + ".refresh"

        /// Call it once, before the launch ends: the system stops the app otherwise.
        /// - Parameter look: what a turn does. It returns when the next one should be; nil for none.
        public static func register(_ look: @escaping @MainActor () async -> Date?) {
            BGTaskScheduler.shared.register(forTaskWithIdentifier: identifier, using: .main) { task in
                MainActor.assumeIsolated { run(task, look) }
            }
        }

        /// Asks for the next turn in place of the one asked for before. Nil asks for none.
        static func ask(for date: Date?) async {
            guard let date else { return BGTaskScheduler.shared.cancel(taskRequestWithIdentifier: identifier) }
            let request = BGAppRefreshTaskRequest(identifier: identifier)
            request.earliestBeginDate = date
            // It is refused while Background App Refresh is off, which Settings says.
            if #available(iOS 27, *) {
                try? await BGTaskScheduler.shared.submitTaskRequest(request)
            } else {
                try? BGTaskScheduler.shared.submit(request)
            }
        }

        private static func run(_ task: BGTask, _ look: @escaping @MainActor () async -> Date?) {
            var isOver = false
            func finish(_ success: Bool) {
                guard !isOver else { return }
                isOver = true
                task.setTaskCompleted(success: success)
            }
            let work = Task {
                // First, so that a turn that is ended early is not the last.
                await ask(for: Date().addingTimeInterval(NotificationDesk.repliesEvery))
                let next = await look()
                guard !Task.isCancelled else { return }
                await ask(for: next)
                finish(true)
            }
            task.expirationHandler = {
                Task { @MainActor in
                    work.cancel()
                    finish(false)
                }
            }
        }
    }
#endif
