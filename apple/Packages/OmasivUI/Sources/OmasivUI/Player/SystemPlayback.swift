import AVFoundation
import MediaPlayer

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// The system's player.
@MainActor
final class SystemPlayback: PlaybackEngine {
    var onState: (PlaybackState) -> Void = { _ in }
    var onTime: (Double, Double?) -> Void = { _, _ in }
    var onEnd: () -> Void = {}
    var onFailure: (String) -> Void = { _ in }
    var onSpeed: (Double) -> Void = { _ in }

    private let player = AVPlayer()
    var picture: AVPlayer? { player }
    private var watching: [NSKeyValueObservation] = []
    private var itemStatus: NSKeyValueObservation?
    private var notes: [any NSObjectProtocol] = []
    /// A call or another app took the sound while it played.
    private var wasInterrupted = false
    private var speed = 1.0
    /// The clock waits until the player is where it was sent, or the old time would show for a moment.
    private var seeks = 0

    init() {
        player.allowsExternalPlayback = false
        for path in [\AVPlayer.rate, \AVPlayer.defaultRate] {
            watching.append(
                player.observe(path) { [weak self] player, _ in
                    let rate = path == \AVPlayer.rate ? player.rate : player.defaultRate
                    Task { @MainActor in self?.rateChanged(rate) }
                })
        }
        watching.append(
            player.observe(\.timeControlStatus) { [weak self] player, _ in
                let state: PlaybackState =
                    switch player.timeControlStatus {
                    case .playing: .playing
                    case .waitingToPlayAtSpecifiedRate: .waiting
                    default: .paused
                    }
                Task { @MainActor in self?.onState(state) }
            })
        _ = player.addPeriodicTimeObserver(forInterval: CMTime(value: 1, timescale: 2), queue: .main) {
            [weak self] time in
            MainActor.assumeIsolated { self?.tick(time.seconds) }
        }
        notes.append(
            NotificationCenter.default.addObserver(
                forName: AVPlayerItem.didPlayToEndTimeNotification, object: nil, queue: .main
            ) { [weak self] note in
                let item = (note.object as? AVPlayerItem).map(ObjectIdentifier.init)
                MainActor.assumeIsolated {
                    guard let self, item == self.player.currentItem.map(ObjectIdentifier.init) else { return }
                    self.onEnd()
                }
            })
        #if os(iOS)
            notes.append(
                NotificationCenter.default.addObserver(
                    forName: AVAudioSession.interruptionNotification, object: nil, queue: .main
                ) { [weak self] note in
                    let began =
                        note.userInfo?[AVAudioSessionInterruptionTypeKey] as? UInt
                        == AVAudioSession.InterruptionType.began.rawValue
                    let options = note.userInfo?[AVAudioSessionInterruptionOptionKey] as? UInt ?? 0
                    let resumes = AVAudioSession.InterruptionOptions(rawValue: options).contains(.shouldResume)
                    MainActor.assumeIsolated { self?.interrupted(began: began, resumes: resumes) }
                })
        #endif
    }

    private func tick(_ seconds: Double) {
        guard seeks == 0, let item = player.currentItem, seconds.isFinite else { return }
        let length = item.duration.seconds
        onTime(seconds, length.isFinite && length > 0 ? length : nil)
    }

    private func interrupted(began: Bool, resumes: Bool) {
        if began {
            wasInterrupted = player.timeControlStatus != .paused
            player.pause()
        } else if wasInterrupted {
            wasInterrupted = false
            if resumes { play(speed: speed) }
        }
    }

    func load(_ file: URL, at seconds: Double) {
        let item = AVPlayerItem(url: file)
        // Speech stays clear when it is fast.
        item.audioTimePitchAlgorithm = .timeDomain
        itemStatus = item.observe(\.status) { [weak self] item, _ in
            guard item.status == .failed else { return }
            let words = item.error?.localizedDescription ?? "The file can't be played."
            let id = ObjectIdentifier(item)
            Task { @MainActor in
                guard let self, self.player.currentItem.map(ObjectIdentifier.init) == id else { return }
                self.onFailure(words)
            }
        }
        player.replaceCurrentItem(with: item)
        if seconds > 0 { seek(seconds) }
    }

    func play(speed: Double) {
        self.speed = speed
        #if os(iOS)
            do {
                try AVAudioSession.sharedInstance().setCategory(.playback, mode: .spokenAudio)
                try AVAudioSession.sharedInstance().setActive(true)
            } catch {
                return onFailure(error.localizedDescription)
            }
        #endif
        // Apple's video player shows this as its speed, and plays at it after a pause.
        player.defaultRate = Float(speed)
        player.playImmediately(atRate: Float(speed))
    }

    /// A rate that is not the app's came from elsewhere: Apple's video player's own speed menu.
    private func rateChanged(_ rate: Float) {
        guard rate > 0, abs(Double(rate) - speed) > 0.01 else { return }
        speed = Double(rate)
        onSpeed(speed)
    }

    func setVolume(_ volume: Float) { player.volume = volume }

    func pause() {
        wasInterrupted = false
        player.pause()
    }

    func seek(_ seconds: Double) {
        seeks += 1
        player.seek(to: CMTime(seconds: seconds, preferredTimescale: 600)) { [weak self] _ in
            Task { @MainActor in self?.seeks -= 1 }
        }
    }

    func unload() {
        wasInterrupted = false
        player.pause()
        itemStatus = nil
        player.replaceCurrentItem(with: nil)
        #if os(iOS)
            // Lets the sound of another app come back.
            try? AVAudioSession.sharedInstance().setActive(false, options: .notifyOthersOnDeactivation)
        #endif
    }
}

/// The controls on the lock screen, on headphones and on the keyboard.
@MainActor
final class SystemControls {
    private var cover: (episode: String, art: MPMediaItemArtwork)?
    private let center = MPRemoteCommandCenter.shared()

    init(_ player: EpisodePlayer) {
        // The system can call these on any thread.
        func on(_ command: MPRemoteCommand, _ run: @escaping @MainActor (EpisodePlayer, Double?) -> Void) {
            command.addTarget { @Sendable [weak player] event in
                let position = (event as? MPChangePlaybackPositionCommandEvent)?.positionTime
                Task { @MainActor in
                    if let player, player.episode != nil { run(player, position) }
                }
                return .success
            }
        }
        on(center.playCommand) { player, _ in player.play() }
        on(center.pauseCommand) { player, _ in player.pause() }
        on(center.togglePlayPauseCommand) { player, _ in player.toggle() }
        center.skipBackwardCommand.preferredIntervals = [NSNumber(value: EpisodePlayer.back)]
        center.skipForwardCommand.preferredIntervals = [NSNumber(value: EpisodePlayer.forward)]
        on(center.skipBackwardCommand) { player, _ in player.skip(-EpisodePlayer.back) }
        on(center.skipForwardCommand) { player, _ in player.skip(EpisodePlayer.forward) }
        on(center.changePlaybackPositionCommand) { player, position in
            if let position { player.seek(position) }
        }
        on(center.nextTrackCommand) { player, _ in player.next() }
    }

    /// Says what plays. The system moves the time by itself from here.
    func show(_ player: EpisodePlayer, isNew: Bool = false) {
        guard let episode = player.episode else { return clear() }
        if isNew { findCover(episode, player) }
        var info: [String: Any] = [
            MPMediaItemPropertyTitle: episode.title,
            MPMediaItemPropertyArtist: episode.show,
            MPNowPlayingInfoPropertyElapsedPlaybackTime: player.time,
            MPNowPlayingInfoPropertyPlaybackRate: player.state == .playing ? player.speed : 0,
            MPNowPlayingInfoPropertyDefaultPlaybackRate: player.speed,
        ]
        if player.length > 0 { info[MPMediaItemPropertyPlaybackDuration] = player.length }
        if let cover, cover.episode == episode.id { info[MPMediaItemPropertyArtwork] = cover.art }
        MPNowPlayingInfoCenter.default().nowPlayingInfo = info
        MPNowPlayingInfoCenter.default().playbackState = player.isPlaying ? .playing : .paused
        center.nextTrackCommand.isEnabled = !player.queue.isEmpty
    }

    func clear() {
        cover = nil
        MPNowPlayingInfoCenter.default().nowPlayingInfo = nil
        MPNowPlayingInfoCenter.default().playbackState = .stopped
    }

    private func findCover(_ episode: Episode, _ player: EpisodePlayer) {
        guard let url = episode.cover else { return }
        Task { [weak self, weak player] in
            guard let image = try? await CopyPictures.shared.thumbnail(url), let self, let player,
                player.isCurrent(episode)
            else { return }
            cover = (episode.id, Self.artwork(image))
            show(player)
        }
    }

    /// The system asks for the picture on a thread of its own.
    private nonisolated static func artwork(_ image: CGImage) -> MPMediaItemArtwork {
        let size = CGSize(width: image.width, height: image.height)
        return MPMediaItemArtwork(boundsSize: size) { _ in
            #if os(macOS)
                NSImage(cgImage: image, size: size)
            #else
                UIImage(cgImage: image)
            #endif
        }
    }
}
