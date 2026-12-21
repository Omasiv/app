import OmasivKit
import SwiftUI

/// An episode's cover, or a symbol until there is one.
struct CoverView: View {
    let url: URL?
    let size: CGFloat
    @State private var image: CGImage?

    var body: some View {
        RoundedRectangle(cornerRadius: min(16, max(6, size * 0.12)))
            .fill(Palette.line)
            .overlay {
                if let image {
                    Image(decorative: image, scale: 1).resizable().scaledToFill()
                } else {
                    Image(systemName: "headphones").font(.system(size: size * 0.4)).foregroundStyle(Palette.muted)
                }
            }
            .frame(width: size, height: size)
            .clipShape(RoundedRectangle(cornerRadius: min(16, max(6, size * 0.12))))
            .accessibilityHidden(true)
            .task(id: url) {
                image = nil
                guard let url else { return }
                let found =
                    size > 100
                    ? try? await CopyPictures.shared.picture(url).image
                    : try? await CopyPictures.shared.thumbnail(url)
                if !Task.isCancelled { image = found }
            }
    }
}

private struct PlayButton: View {
    let player: EpisodePlayer
    var font = Font.title3

    var body: some View {
        Button {
            player.toggle()
        } label: {
            Group {
                if player.state == .waiting {
                    ProgressView().controlSize(.small)
                } else {
                    Image(systemName: player.isPlaying ? "pause.fill" : "play.fill").font(font)
                }
            }
            .frame(width: 36, height: 36)
            .contentShape(Rectangle())
        }
        .accessibilityLabel(player.isPlaying ? "Pause" : "Play")
        .help(player.isPlaying ? "Pause" : "Play")
    }
}

private struct SkipButton: View {
    let player: EpisodePlayer
    let seconds: Double
    var font = Font.body

    var body: some View {
        let words = seconds < 0 ? "Back \(Int(-seconds)) seconds" : "Forward \(Int(seconds)) seconds"
        Button {
            player.skip(seconds)
        } label: {
            Image(systemName: seconds < 0 ? "gobackward.\(Int(-seconds))" : "goforward.\(Int(seconds))").font(font)
                .frame(width: 36, height: 36)
                .contentShape(Rectangle())
        }
        .accessibilityLabel(words)
        .help(words)
    }
}

/// The small player: what plays, and the controls that are used most. The words open the whole player.
struct MiniPlayer: View {
    let player: EpisodePlayer
    /// There is room for both skips, as on the Mac and the iPad.
    let isWide: Bool
    let onOpen: () -> Void

    var body: some View {
        if let episode = player.episode {
            HStack(spacing: isWide ? 4 : 2) {
                Button(action: onOpen) {
                    HStack(spacing: 10) {
                        CoverView(url: episode.cover, size: isWide ? 36 : 30)
                        VStack(alignment: .leading, spacing: 1) {
                            Text(episode.title).font(.subheadline.weight(.semibold)).foregroundStyle(Palette.text)
                            Text(details(episode)).font(.caption).monospacedDigit()
                                .foregroundStyle(player.problem == nil ? Palette.muted : Palette.red)
                        }
                        .lineLimit(1)
                        Spacer(minLength: 0)
                    }
                    .contentShape(Rectangle())
                }
                .accessibilityHint("Opens the player")
                if isWide { SkipButton(player: player, seconds: -EpisodePlayer.back) }
                PlayButton(player: player)
                SkipButton(player: player, seconds: EpisodePlayer.forward)
            }
            .buttonStyle(.plain)
            .foregroundStyle(Palette.text)
        }
    }

    private func details(_ episode: Episode) -> String {
        if player.problem != nil { return "It can't be played" }
        let left = player.length > 0 ? "\(PlayTime.clock(player.length - player.time)) left" : ""
        return [episode.show, left].filter { !$0.isEmpty }.joined(separator: " · ")
    }
}

extension View {
    /// The Mac's keyboard focus ring follows the round button.
    @ViewBuilder
    fileprivate func roundFocus() -> some View {
        #if os(macOS)
            contentShape(.focusEffect, Circle())
        #else
            self
        #endif
    }
}

/// The big flat button that plays, in the whole player and on an episode's card: the symbol alone, as the other controls.
private struct RoundPlayButton: View {
    let words: String
    let isPlaying: Bool
    let isWaiting: Bool
    let size: CGFloat
    let action: () -> Void

    var body: some View {
        Button(action: action) {
            Group {
                if isWaiting {
                    ProgressView().controlSize(.small)
                } else {
                    Image(systemName: isPlaying ? "pause.fill" : "play.fill")
                        // Large in the whole player; on a card, the size of the button beside it.
                        .font(size > 56 ? .system(size: 36) : .title3)
                        .contentTransition(.symbolEffect(.replace))
                }
            }
            .foregroundStyle(Palette.text)
            .frame(width: size, height: size)
            .contentShape(Circle())
            .roundFocus()
        }
        .buttonStyle(.plain)
        .accessibilityLabel(words)
        .help(words)
    }
}

/// A control without a face, as the speed and the sleep timer: the size of a finger, and the focus ring of a round button.
private struct PlainControl: ViewModifier {
    func body(content: Content) -> some View {
        content
            .foregroundStyle(Palette.text)
            .frame(width: 44, height: 44)
            .contentShape(Circle())
            .roundFocus()
    }
}

/// The position in the episode: a slim bar that is dragged or pressed.
private struct Scrubber: View {
    let player: EpisodePlayer
    /// Where the user drags to. The system empties it when they let go, and also when a scroll takes over.
    @GestureState private var dragged: Double?

    private var length: Double { player.length }
    private var time: Double { dragged ?? player.time }

    var body: some View {
        VStack(spacing: 4) {
            GeometryReader { proxy in
                let share = length > 0 ? min(1, max(0, time / length)) : 0
                Capsule().fill(Palette.text.opacity(0.14))
                    .overlay(alignment: .leading) {
                        Rectangle().fill(Palette.accent).frame(width: proxy.size.width * share)
                    }
                    .clipShape(Capsule())
                    .frame(height: dragged == nil ? 6 : 10)
                    .frame(maxHeight: .infinity)
                    .contentShape(Rectangle())
                    .gesture(
                        DragGesture(minimumDistance: 0)
                            .updating($dragged) { value, dragged, _ in
                                dragged = place(value.location.x, proxy.size.width)
                            }
                            .onEnded { player.seek(place($0.location.x, proxy.size.width)) },
                        isEnabled: length > 0)
            }
            .frame(height: 24)
            .environment(\.layoutDirection, .leftToRight)
            .animation(.snappy(duration: 0.15), value: dragged == nil)
            HStack {
                Text(PlayTime.clock(time))
                Spacer()
                if length > 0 { Text("-" + PlayTime.clock(length - time)) }
            }
            .font(.caption).monospacedDigit().foregroundStyle(Palette.muted)
        }
        .accessibilityElement()
        .accessibilityLabel("Position")
        .accessibilityValue(
            length > 0 ? "\(PlayTime.clock(time)) of \(PlayTime.clock(length))" : PlayTime.clock(time)
        )
        .accessibilityAdjustableAction { direction in
            player.skip(direction == .increment ? EpisodePlayer.forward : -EpisodePlayer.back)
        }
    }

    private func place(_ x: CGFloat, _ width: CGFloat) -> Double {
        width > 0 ? min(1, max(0, x / width)) * length : 0
    }
}

/// The whole player, in a popover or a sheet.
struct PlayerPanel: View {
    let player: EpisodePlayer
    @FocusState private var isPlayFocused: Bool
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        if let episode = player.episode {
            ScrollView {
                VStack(spacing: 16) {
                    CoverView(url: episode.cover, size: 280)
                    HStack(alignment: .top, spacing: 8) {
                        VStack(alignment: .leading, spacing: 3) {
                            Text(episode.title).font(.title3.weight(.bold)).foregroundStyle(Palette.text).lineLimit(2)
                            Text(episode.show).font(.subheadline).foregroundStyle(Palette.muted).lineLimit(1)
                            if let problem = player.problem {
                                Text(problem).font(.footnote).foregroundStyle(Palette.red)
                            }
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                        more
                    }
                    Scrubber(player: player)
                    controls
                    if !player.queue.isEmpty { upNext.padding(.top, 8) }
                }
                .frame(width: 280)
                .padding(20)
                .frame(maxWidth: .infinity)
            }
            .scrollBounceBehavior(.basedOnSize)
            .defaultFocus($isPlayFocused, true)
        } else {
            Color.clear.onAppear { dismiss() }
        }
    }

    private var controls: some View {
        // As in Apple's Podcasts: speed and the sleep timer at the ends, the skips beside Play (ADR 0160).
        HStack(spacing: 0) {
            speed
            Spacer(minLength: 0)
            SkipButton(player: player, seconds: -EpisodePlayer.back, font: .title2)
            Spacer(minLength: 0)
            RoundPlayButton(
                words: player.isPlaying ? "Pause" : "Play", isPlaying: player.isPlaying,
                isWaiting: player.state == .waiting, size: 60
            ) { player.toggle() }
            .focused($isPlayFocused)
            Spacer(minLength: 0)
            SkipButton(player: player, seconds: EpisodePlayer.forward, font: .title2)
            Spacer(minLength: 0)
            sleep
        }
        .buttonStyle(.plain)
        .foregroundStyle(Palette.text)
    }

    /// The sleep timer (ADR 0160): the minutes left while it counts, else a moon.
    private var sleep: some View {
        Menu {
            Button("Off") { player.setSleep(nil) }
            ForEach(EpisodePlayer.sleepMinutes, id: \.self) { minutes in
                Button("\(minutes) minutes") { player.setSleep(.after(Double(minutes) * 60)) }
            }
            Button("End of episode") { player.setSleep(.endOfEpisode) }
        } label: {
            Group {
                if let left = PlayTime.sleep(player.sleep) {
                    Text(left).font(.subheadline.weight(.semibold)).monospacedDigit().foregroundStyle(Palette.accent)
                } else if player.sleep == .endOfEpisode {
                    Image(systemName: "moon.zzz.fill").foregroundStyle(Palette.accent)
                } else {
                    Image(systemName: "moon.zzz")
                }
            }
            .font(.title3)
            .modifier(PlainControl())
        }
        .menuStyle(.button)
        .menuIndicator(.hidden)
        .fixedSize()
        .accessibilityLabel(PlayTime.sleepWords(player.sleep))
        .help("Sleep timer")
    }

    /// What is done less often, beside the title. Stopping closes the player, so it is not beside Play.
    private var more: some View {
        Menu {
            Button("Stop and close player", systemImage: "xmark", role: .destructive) {
                dismiss()
                player.close()
            }
        } label: {
            Image(systemName: "ellipsis").font(.title3).modifier(PlainControl())
        }
        .menuStyle(.button)
        .menuIndicator(.hidden)
        .fixedSize()
        .buttonStyle(.plain)
        .accessibilityLabel("More")
        .help("More")
    }

    private var speed: some View {
        Menu {
            Picker("Speed", selection: Binding(get: { player.speed }, set: { player.setSpeed($0) })) {
                ForEach(EpisodePlayer.speeds, id: \.self) { Text(PlayTime.speed($0)).tag($0) }
            }
            .pickerStyle(.inline)
        } label: {
            Text(PlayTime.speed(player.speed))
                .font(.headline).monospacedDigit()
                .modifier(PlainControl())
        }
        .menuStyle(.button)
        .menuIndicator(.hidden)
        .fixedSize()
        .accessibilityLabel("Speed: \(PlayTime.speed(player.speed))")
        .help("Speed")
    }

    private var upNext: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack {
                Text("Up next").font(.headline).foregroundStyle(Palette.text).accessibilityAddTraits(.isHeader)
                Spacer()
                Button("Play next") { player.next() }.pillStyle()
            }
            ForEach(player.queue) { episode in
                HStack(spacing: 10) {
                    Button {
                        player.play(episode)
                    } label: {
                        HStack(spacing: 10) {
                            CoverView(url: episode.cover, size: 32)
                            VStack(alignment: .leading, spacing: 1) {
                                Text(episode.title).font(.subheadline).foregroundStyle(Palette.text)
                                Text(episode.show).font(.caption).foregroundStyle(Palette.muted)
                            }
                            .lineLimit(1)
                            Spacer(minLength: 0)
                        }
                        .contentShape(Rectangle())
                    }
                    Button {
                        player.removeFromQueue(episode)
                    } label: {
                        Image(systemName: "xmark").foregroundStyle(Palette.muted)
                            .frame(width: 32, height: 32).contentShape(Rectangle())
                    }
                    .accessibilityLabel("Remove \(episode.title) from up next")
                }
                .buttonStyle(.plain)
            }
        }
    }
}

/// The episode of an open post: its cover, how far it was played, and round buttons for the queue and to play.
struct EpisodeCard: View {
    let player: EpisodePlayer
    let episode: Episode

    private var isCurrent: Bool { player.isCurrent(episode) }
    private var isPlaying: Bool { isCurrent && player.isPlaying }
    private var time: Double { isCurrent ? player.time : player.memory.place(episode) }
    private var length: Double { isCurrent ? player.length : episode.seconds }

    var body: some View {
        HStack(spacing: 14) {
            CoverView(url: episode.cover, size: 64)
            VStack(alignment: .leading, spacing: 6) {
                Text(status).font(.subheadline.weight(.semibold)).foregroundStyle(Palette.text)
                if isCurrent, let problem = player.problem {
                    Text(problem).font(.footnote).foregroundStyle(Palette.red)
                } else if time > 0, length > 0 {
                    ProgressView(value: min(time, length), total: length)
                        .tint(Palette.accent)
                        .accessibilityHidden(true)
                    Text("\(PlayTime.clock(time)) of \(PlayTime.clock(length))")
                        .font(.caption).foregroundStyle(Palette.muted)
                } else if length > 0 {
                    Text(PlayTime.length(length)).font(.caption).foregroundStyle(Palette.muted)
                }
            }
            .monospacedDigit()
            .frame(maxWidth: .infinity, alignment: .leading)
            if !isCurrent { queueButton }
            playButton
        }
        .padding(12)
        .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 18))
    }

    private var status: String {
        if isCurrent {
            if player.problem != nil { return "It can't be played" }
            return isPlaying ? "Now playing" : "Paused"
        }
        if player.isQueued(episode) { return "Up next" }
        return time > 0 ? "Continue listening" : "Podcast episode"
    }

    private var queueButton: some View {
        let isQueued = player.isQueued(episode)
        let words = isQueued ? "Remove from up next" : "Add to up next"
        return Button {
            if isQueued { player.removeFromQueue(episode) } else { player.addToQueue(episode) }
        } label: {
            Image(systemName: isQueued ? "checkmark" : "text.badge.plus")
                .font(.body.weight(.medium))
                .foregroundStyle(isQueued ? Palette.accent : Palette.text)
                .contentTransition(.symbolEffect(.replace))
                .frame(width: 44, height: 44)
                .contentShape(Circle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel(words)
        .help(words)
    }

    private var playButton: some View {
        let words = isPlaying ? "Pause" : time > 0 ? "Continue" : "Play"
        return RoundPlayButton(
            words: words, isPlaying: isPlaying, isWaiting: isCurrent && player.state == .waiting, size: 44
        ) {
            if isCurrent { player.toggle() } else { player.play(episode) }
        }
    }
}
