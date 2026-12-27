#if os(iOS)
    import BackgroundTasks
    import Foundation

    /// The Outbox's time in the background on the iPhone and the iPad: one continued processing task for a whole run, which
    /// the system shows as a Live Activity (ADR 0253). When the system refuses it, posts go out while the app is open.
    @MainActor
    final class OutboxTask: OutboxBackground {
        static let shared = OutboxTask()

        var onEnd: (() -> Void)?
        /// Asked for, and not finished.
        private var isWanted = false
        private var isRegistered = false
        /// The running `BGContinuedProcessingTask`, which only OS 26 has.
        private var task: BGTask?
        private var progress = OutboxProgress()

        private static let title = "Sending cross-posts"
        /// Listed in Info.plist under BGTaskSchedulerPermittedIdentifiers.
        private static let identifier = (Bundle.main.bundleIdentifier ?? "com.omasiv.app") + ".outbox"
        /// A post counts for this much, so that waiting moves the progress.
        private static let units = 100.0

        func begin(_ progress: OutboxProgress) {
            self.progress = progress
            guard #available(iOS 26, *), !isWanted, register() else { return }
            let request = BGContinuedProcessingTaskRequest(
                identifier: Self.identifier, title: Self.title, subtitle: progress.subtitle)
            request.strategy = .fail
            isWanted = (try? BGTaskScheduler.shared.submit(request)) != nil
        }

        func update(_ progress: OutboxProgress) {
            let moved = progress.subtitle != self.progress.subtitle
            self.progress = progress
            guard #available(iOS 26, *), let task = task as? BGContinuedProcessingTask else { return }
            show(on: task)
            if moved { task.updateTitle(Self.title, subtitle: progress.subtitle) }
        }

        func finish() {
            isWanted = false
            task?.setTaskCompleted(success: true)
            task = nil
        }

        @available(iOS 26, *)
        private func show(on task: BGContinuedProcessingTask) {
            task.progress.totalUnitCount = Int64(Double(max(progress.total, 1)) * Self.units)
            task.progress.completedUnitCount = Int64(progress.fraction * Double(task.progress.totalUnitCount))
        }

        /// The system stops the app when an identifier is registered twice.
        @available(iOS 26, *)
        private func register() -> Bool {
            if isRegistered { return true }
            isRegistered = BGTaskScheduler.shared.register(forTaskWithIdentifier: Self.identifier, using: .main) { task in
                MainActor.assumeIsolated { OutboxTask.shared.run(task) }
            }
            return isRegistered
        }

        private func run(_ task: BGTask) {
            // The run ended before the system started the task.
            guard isWanted, #available(iOS 26, *), let task = task as? BGContinuedProcessingTask else {
                task.setTaskCompleted(success: true)
                return
            }
            self.task = task
            show(on: task)
            task.expirationHandler = {
                Task { @MainActor in OutboxTask.shared.end() }
            }
        }

        /// The system or the user ended it. The queue pauses; the post being sent has the time of its own background task.
        private func end() {
            guard let task else { return }
            self.task = nil
            isWanted = false
            onEnd?()
            task.setTaskCompleted(success: false)
        }
    }
#endif
