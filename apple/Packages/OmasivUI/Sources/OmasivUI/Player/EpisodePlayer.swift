import AVKit
import AVFoundation
import Foundation
import OSLog
import Observation
import OmasivKit

/// What the sound does now.
enum PlaybackState: Equatable {
    case paused
    /// It is to play, and waits for the network.
    case waiting
    case playing
}

/// What plays the sound: the system's player in the app, and a stand-in in tests.
@MainActor
protocol PlaybackEngine: AnyObject {
    /// The system's player, whose picture a video shows. Nil for an engine with no picture.
    var picture: AVPlayer? { get }
    var onState: (PlaybackState) -> Void { get set }
    /// The time, and the length when it is known.
    var onTime: (Double, Double?) -> Void { get set }
    var onEnd: () -> Void { get set }
    var onFailure: (String) -> Void { get set }
    /// The speed was changed outside the app's own control, as by the menu of Apple's video player.
    var onSpeed: (Double) -> Void { get set }

    func load(_ file: URL, at seconds: Double)
    func play(speed: Double)
    func pause()
    func seek(_ seconds: Double)
    func unload()
    /// 0 is silent and 1 is as loud as the system plays it.
    func setVolume(_ volume: Float)
}

/// When the player is to stop by itself (ADR 0160).
enum SleepTimer: Equatable {
    /// After this many seconds of playing.
    case after(Double)
    /// At the end of the episode, instead of going on to what is up next.
    case endOfEpisode
}

/// The app's one player (ADR 0154). It belongs to the app, so it goes on while the user moves between pages.
@MainActor
@Observable
final class EpisodePlayer {
    /// The speeds Apple's own players offer, so the menu here and the video player's agree.
    static var speeds: [Double] {
        AVPlaybackSpeed.systemDefaultSpeeds.map { Double($0.rate) }.sorted()
    }
    static let back = 15.0
    static let forward = 30.0
    /// An episode counts as read from here, because few play the music at the end.
    static let playedShare = 0.9
    /// The sleep timer's choices, in minutes.
    static let sleepMinutes = [5, 15, 30, 45, 60]
    /// The sound fades for this many seconds before the sleep timer pauses it.
    static let sleepFade = 10.0

    private(set) var episode: Episode?
    private(set) var state = PlaybackState.paused
    private(set) var time = 0.0
    private(set) var length = 0.0
    private(set) var queue: [Episode] = []
    private(set) var problem: String?
    private(set) var sleep: SleepTimer?
    /// The episode's chapters, in order (ADR 0161). Empty while they load, and for an episode without.
    private(set) var chapters: [ReaderChapter] = []
    /// Whether the full player covers the window, on the Mac and the iPad (ADR 0162). The pill opens it.
    var isFullScreen = false
    var speed: Double { memory.speed }

    private(set) var memory: PlayerMemory
    @ObservationIgnored private let file: URL
    @ObservationIgnored private let makeEngine: () -> any PlaybackEngine
    @ObservationIgnored private var engine: (any PlaybackEngine)?
    /// What a video shows, while one is loaded (ADR 0165).
    var picture: AVPlayer? { episode?.isVideo == true ? engine?.picture : nil }
    @ObservationIgnored private var controls: SystemControls?
    @ObservationIgnored private let usesSystemControls: Bool
    @ObservationIgnored private let onPlayed: (PostID) -> Void
    /// The episode that was marked read, so that it is done once.
    @ObservationIgnored private var played: String?
    @ObservationIgnored private var keptAt = 0.0
    /// Counts the sleep timer down each second. Tests have none, and call `tick` themselves.
    @ObservationIgnored private let hasClock: Bool
    @ObservationIgnored private var clock: Task<Void, Never>?
    @ObservationIgnored private let loadChapters: @MainActor (Episode) async -> [ReaderChapter]
    @ObservationIgnored private var chapterTask: Task<Void, Never>?

    /// - Parameters:
    ///   - file: where the speed and the places are kept.
    ///   - engine: what plays. Nil is the system's player, which is made when something plays.
    ///   - chapters: reads an episode's chapters. None by default.
    ///   - onPlayed: an episode was played nearly to its end.
    init(
        file: URL, engine: (any PlaybackEngine)? = nil,
        chapters: @escaping @MainActor (Episode) async -> [ReaderChapter] = { _ in [] },
        onPlayed: @escaping (PostID) -> Void
    ) {
        self.file = file
        loadChapters = chapters
        self.onPlayed = onPlayed
        usesSystemControls = engine == nil
        hasClock = engine == nil
        makeEngine = { engine ?? SystemPlayback() }
        memory = PlayerMemory.read(file)
    }

    var isPlaying: Bool { state != .paused }
    func isCurrent(_ episode: Episode) -> Bool { self.episode?.id == episode.id }
    func isQueued(_ episode: Episode) -> Bool { queue.contains { $0.id == episode.id } }

    // MARK: Playing

    /// Plays an episode from where it was left. The one that is loaded goes on.
    func play(_ episode: Episode) {
        queue.removeAll { $0.id == episode.id }
        if isCurrent(episode), problem == nil { return play() }
        keepPlace()
        let engine = readyEngine()
        self.episode = episode
        (problem, played) = (nil, nil)
        (time, length) = (memory.place(episode), episode.seconds)
        keptAt = time
        engine.load(episode.file, at: time)
        engine.play(speed: speed)
        controls?.show(self, isNew: true)
        readChapters(of: episode)
    }

    func play() {
        guard let episode else { return }
        if problem != nil { return play(episode) }
        engine?.play(speed: speed)
    }

    func pause() {
        engine?.pause()
        keepPlace()
    }

    func toggle() { if isPlaying { pause() } else { play() } }

    func seek(_ seconds: Double) {
        guard episode != nil else { return }
        time = max(0, length > 0 ? min(seconds, length) : seconds)
        engine?.seek(time)
        controls?.show(self)
    }

    func skip(_ seconds: Double) { seek(time + seconds) }

    func setSpeed(_ speed: Double) {
        memory.speed = speed
        write()
        if isPlaying { engine?.play(speed: speed) }
        controls?.show(self)
    }

    /// Apple's player chose a speed: it is kept as if chosen here, and the engine already plays at it.
    private func spedUp(_ speed: Double) {
        guard speed > 0, abs(speed - memory.speed) > 0.01 else { return }
        memory.speed = speed
        write()
        controls?.show(self)
    }

    /// Closes the player. The place is kept.
    func close() {
        setSleep(nil)
        keepPlace()
        engine?.unload()
        (episode, state, time, length, queue, problem) = (nil, .paused, 0, 0, [], nil)
        isFullScreen = false
        chapterTask?.cancel()
        chapters = []
        controls?.clear()
    }

    // MARK: Chapters

    /// The chapter that plays now: the last that starts at or before the time. Nil without chapters.
    var chapter: Int? { chapters.lastIndex { $0.start <= time } ?? (chapters.isEmpty ? nil : 0) }

    /// How long a chapter is: to the next one, or to the end when the length is known.
    func chapterLength(_ index: Int) -> Double? {
        guard chapters.indices.contains(index) else { return nil }
        let end = index + 1 < chapters.count ? chapters[index + 1].start : length
        return end > chapters[index].start ? end - chapters[index].start : nil
    }

    /// Plays from the start of a chapter.
    func playChapter(_ index: Int) {
        guard chapters.indices.contains(index) else { return }
        seek(chapters[index].start)
        if !isPlaying { play() }
    }

    private func readChapters(of episode: Episode) {
        chapterTask?.cancel()
        chapters = []
        chapterTask = Task { [weak self, loadChapters] in
            let found = await loadChapters(episode)
            guard !Task.isCancelled, let self, self.isCurrent(episode) else { return }
            self.chapters = found
        }
    }

    // MARK: Sleep timer

    /// Sets the sleep timer, or turns it off with nil. Its time counts only while the sound plays.
    func setSleep(_ timer: SleepTimer?) {
        sleep = timer
        engine?.setVolume(1)
        clock?.cancel()
        clock = nil
        guard hasClock, case .after = timer else { return }
        clock = Task { [weak self] in
            while !Task.isCancelled {
                try? await Task.sleep(for: .seconds(1))
                guard !Task.isCancelled else { return }
                self?.tick(1)
            }
        }
    }

    /// Counts seconds of playing off the sleep timer. The sound fades at the end, and then it pauses.
    func tick(_ seconds: Double) {
        guard case .after(let left) = sleep, state == .playing else { return }
        let now = max(0, left - seconds)
        if now == 0 {
            pause()
            setSleep(nil)
        } else {
            sleep = .after(now)
            if now <= Self.sleepFade { engine?.setVolume(Float(now / Self.sleepFade)) }
        }
    }

    // MARK: Up next

    func addToQueue(_ episode: Episode) {
        guard !isCurrent(episode), !isQueued(episode) else { return }
        queue.append(episode)
        controls?.show(self)
    }

    func removeFromQueue(_ episode: Episode) {
        queue.removeAll { $0.id == episode.id }
        controls?.show(self)
    }

    func next() { if let next = queue.first { play(next) } }

    // MARK: What the engine says

    private func readyEngine() -> any PlaybackEngine {
        if let engine { return engine }
        let made = makeEngine()
        made.onState = { [weak self] in self?.changed($0) }
        made.onTime = { [weak self] in self?.passed($0, of: $1) }
        made.onEnd = { [weak self] in self?.ended() }
        made.onFailure = { [weak self] in self?.failed($0) }
        made.onSpeed = { [weak self] in self?.spedUp($0) }
        engine = made
        if usesSystemControls { controls = SystemControls(self) }
        return made
    }

    private func changed(_ state: PlaybackState) {
        // The system goes on waiting for a file that failed.
        guard episode != nil, self.state != state, problem == nil || state == .paused else { return }
        self.state = state
        // The system pauses too, when headphones are taken off.
        if state == .paused { keepPlace() }
        controls?.show(self)
    }

    private func passed(_ seconds: Double, of length: Double?) {
        guard let episode else { return }
        time = seconds
        if let length, length != self.length {
            self.length = length
            controls?.show(self)
        }
        if self.length > 0, time >= self.length * Self.playedShare { markPlayed(episode) }
        if abs(time - keptAt) >= 10 { keepPlace() }
    }

    private func ended() {
        guard let episode else { return }
        markPlayed(episode)
        (time, state) = (length, .paused)
        keepPlace()
        let stops = sleep == .endOfEpisode
        if stops { setSleep(nil) }
        if queue.isEmpty || stops {
            // Play starts it again.
            time = 0
            engine?.seek(0)
            controls?.show(self)
        } else {
            next()
        }
    }

    private func failed(_ words: String) {
        guard episode != nil else { return }
        keepPlace()
        (problem, state) = (words, .paused)
        engine?.pause()
        controls?.show(self)
    }

    private func markPlayed(_ episode: Episode) {
        guard played != episode.id else { return }
        played = episode.id
        onPlayed(episode.post)
    }

    private func keepPlace() {
        guard let episode else { return }
        keptAt = time
        memory.keep(time, of: length, in: episode)
        write()
    }

    private func write() {
        do {
            try memory.write(file)
        } catch {
            // It plays all the same. Only the place is lost when the app quits.
            Logger(subsystem: "com.omasiv.app", category: "player").error(
                "The player's places could not be written: \(error.localizedDescription)")
        }
    }
}
