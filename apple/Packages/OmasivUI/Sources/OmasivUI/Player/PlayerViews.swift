import AVFoundation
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
                // The floating pill closes the player at its end. The place is kept.
                if isWide {
                    Button { player.close() } label: {
                        Image(systemName: "xmark").font(.footnote.weight(.semibold)).foregroundStyle(Palette.muted)
                            .frame(width: 36, height: 36)
                            .contentShape(Rectangle())
                    }
                    .accessibilityLabel("Stop and close the player")
                    .help("Stop and close the player")
                }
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

/// Hides the full player's buttons three seconds after the last move, as a video player does, and shows them when that
/// stops applying.
private struct HidesWhenStill: ViewModifier {
    let hides: Bool
    @Binding var isHidden: Bool
    let lastMove: Date

    func body(content: Content) -> some View {
        content
            .task(id: TaskKey(hides: hides, lastMove: lastMove)) {
                guard hides else {
                    if isHidden { withAnimation(.easeOut(duration: 0.2)) { isHidden = false } }
                    return
                }
                try? await Task.sleep(for: .seconds(3))
                guard !Task.isCancelled else { return }
                withAnimation(.easeIn(duration: 0.4)) { isHidden = true }
            }
    }

    private struct TaskKey: Equatable {
        let hides: Bool
        let lastMove: Date
    }
}

/// What the right side of the full player shows (ADR 0162).
enum PlayerSide: String, Identifiable, CaseIterable {
    case chapters, upNext
    var id: String { rawValue }
    var title: String { self == .chapters ? "Chapters" : "Up next" }
}

#if os(iOS)
    /// The bar over the full player shows the backdrop through it.
    private struct ClearNavigationBar: ViewModifier {
        func body(content: Content) -> some View {
            if #available(iOS 18, *) {
                content.toolbarBackgroundVisibility(.hidden, for: .navigationBar)
            } else {
                content.toolbarBackground(.hidden, for: .navigationBar)
            }
        }
    }
#endif

/// A floating round control in glass, in the full player. Material before glass is there.
private struct GlassCircle: ViewModifier {
    func body(content: Content) -> some View {
        if #available(anyAppleOS 26, *) {
            content.glassEffect(.regular.interactive(), in: .circle)
        } else {
            content.background(.regularMaterial, in: Circle())
        }
    }
}

/// The position in the episode: a slim bar that is dragged or pressed.
struct Scrubber: View {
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
                        Rectangle().fill(Palette.text).frame(width: proxy.size.width * share)
                    }
                    .clipShape(Capsule())
                    // A gap where each chapter starts (ADR 0161).
                    .mask(alignment: .leading) {
                        HStack(spacing: 2) {
                            ForEach(Array(Self.parts(player.chapters, length, proxy.size.width).enumerated()), id: \.offset) {
                                Rectangle().frame(width: $0.element)
                            }
                        }
                    }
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

    /// The widths of the bar's parts, one a chapter, with 2 points between them. One part without chapters.
    static func parts(_ chapters: [ReaderChapter], _ length: Double, _ width: CGFloat) -> [CGFloat] {
        let starts = chapters.map(\.start).filter { $0 > 0 && $0 < length }
        guard length > 0, !starts.isEmpty else { return [width] }
        let edges = [0] + starts + [length]
        return zip(edges, edges.dropFirst()).map { max(0, CGFloat(($1 - $0) / length) * width - 2) }
    }

    private func place(_ x: CGFloat, _ width: CGFloat) -> Double {
        width > 0 ? min(1, max(0, x / width)) * length : 0
    }
}

/// The whole player, in a popover or a sheet.
struct PlayerPanel: View {
    let player: EpisodePlayer
    /// Closes the full player.
    var onClose: (() -> Void)?
    /// The chapters and up next beside the player, or under it on a narrow screen (ADR 0162).
    @State private var isListing = false
    /// A video's buttons hide with Apple's controls; a move or a tap brings them back.
    @State private var isBarHidden = false
    @State private var lastMove = Date.now

    /// Over a video that plays, the buttons hide after a while with nothing moved. Not while paused or listing.
    private var hidesBar: Bool { player.picture != nil && player.isPlaying && !isListing }

    private func moved() {
        lastMove = .now
        if isBarHidden { withAnimation(.easeOut(duration: 0.2)) { isBarHidden = false } }
    }
    /// What the full player's right side shows.
    @State private var side = PlayerSide.chapters
    @FocusState private var isPlayFocused: Bool
    @Environment(\.dismiss) private var dismiss
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.creaseX) private var creaseX

    private func leave() {
        if let onClose { onClose() } else { dismiss() }
    }

    var body: some View {
        if let episode = player.episode {
            full(episode)
        } else {
            Color.clear.onAppear { leave() }
        }
    }

    // MARK: The full player (ADR 0162)

    private func full(_ episode: Episode) -> some View {
        #if os(iOS)
            // The system places the bar's buttons: at the top of a phone, and in the side rail of the Duo.
            NavigationStack {
                stage(episode)
                    .toolbar { bar }
                    .toolbar(isBarHidden ? .hidden : .visible, for: .navigationBar)
                    .modifier(ClearNavigationBar())
                    .navigationBarTitleDisplayMode(.inline)
                    // Beside Apple's own tap, which shows and hides its controls.
                    .simultaneousGesture(
                        TapGesture().onEnded {
                            if isBarHidden { moved() } else if hidesBar { withAnimation { isBarHidden = true } }
                        })
            }
            .modifier(HidesWhenStill(hides: hidesBar, isHidden: $isBarHidden, lastMove: lastMove))
            .environment(\.colorScheme, .dark)
            // Nothing in the player is in the accent colour, the system's buttons included.
            .tint(Palette.text)
        #else
            stage(episode)
                .overlay(alignment: .top) {
                    topBar
                        .opacity(isBarHidden ? 0 : 1)
                        .allowsHitTesting(!isBarHidden)
                }
                .onContinuousHover { _ in moved() }
                .modifier(HidesWhenStill(hides: hidesBar, isHidden: $isBarHidden, lastMove: lastMove))
                .environment(\.colorScheme, .dark)
                .tint(Palette.text)
        #endif
    }

    @ViewBuilder
    private func stage(_ episode: Episode) -> some View {
        if let picture = player.picture {
            videoStage(episode, picture: picture)
        } else {
            audioStage(episode)
        }
    }

    /// A video fills the window in Apple's own player, letterboxed on black, and the list opens over it at the side
    /// (ADR 0165). Upright on a phone the video is at the top, with the title and the list under it.
    private func videoStage(_ episode: Episode, picture: AVPlayer) -> some View {
        GeometryReader { proxy in
            let isUpright = proxy.size.height > proxy.size.width
            Group {
                if isUpright {
                    VStack(alignment: .leading, spacing: 16) {
                        SystemVideoPlayer(player: picture)
                            .aspectRatio(16 / 9, contentMode: .fit)
                            .frame(maxWidth: .infinity)
                        titleRow(episode).padding(.horizontal, 20)
                        if isListing {
                            sideSwitch.padding(.horizontal, 20)
                            ScrollView { sideList.padding(.horizontal, 20) }
                                .scrollBounceBehavior(.basedOnSize)
                        }
                        Spacer(minLength: 0)
                    }
                    .padding(.top, 8)
                } else {
                    SystemVideoPlayer(player: picture)
                        .ignoresSafeArea()
                        .overlay(alignment: .trailing) {
                            if isListing {
                                VStack(spacing: 12) {
                                    sideSwitch
                                    ScrollView { sideList }.scrollBounceBehavior(.basedOnSize)
                                }
                                .padding(16)
                                .frame(width: 340)
                                .frame(maxHeight: proxy.size.height * 0.75)
                                .background(.regularMaterial, in: RoundedRectangle(cornerRadius: 24))
                                .padding(.trailing, 20)
                                .transition(.opacity.combined(with: .move(edge: .trailing)))
                            }
                        }
                }
            }
            .frame(width: proxy.size.width, height: proxy.size.height)
            .animation(.snappy(duration: 0.3), value: isListing)
        }
        .background(Color.black.ignoresSafeArea())
    }

    private func audioStage(_ episode: Episode) -> some View {
        GeometryReader { proxy in
            let isWide = proxy.size.width >= 760
            Group {
                if isWide, isListing, layoutTarget == .duoBook {
                    creased(episode, proxy: proxy)
                } else if isWide {
                    wide(episode, size: proxy.size)
                } else {
                    narrow(episode, size: proxy.size)
                }
            }
            .frame(width: proxy.size.width, height: proxy.size.height)
            .animation(.snappy(duration: 0.3), value: isListing)
        }
        // Measured over the whole screen, past the safe area, so it reaches every edge.
        .background {
            GeometryReader { backdrop(episode, size: $0.size) }.ignoresSafeArea()
        }
        .defaultFocus($isPlayFocused, true)
    }

    /// On a half-open Duo the list is split from the player on the crease: the player in the left half, the list in the right.
    /// The crease is where the root view measured it, in the window, not the middle of the player, which the side rail makes
    /// narrower.
    private func creased(_ episode: Episode, proxy: GeometryProxy) -> some View {
        let crease =
            LayoutShape.split(.hinge).primaryWidth(
                total: proxy.size.width, minX: proxy.frame(in: .global).minX, crease: creaseX) ?? proxy.size.width / 2
        let gap: CGFloat = 32
        let cover = min(300, proxy.size.height * 0.42, crease - gap - 48)
        return HStack(spacing: 0) {
            VStack(spacing: 18) {
                artwork(episode, size: cover)
                titleRow(episode)
                Scrubber(player: player)
                controls
            }
            .frame(maxWidth: 340)
            .padding(.horizontal, 24)
            .frame(width: max(0, crease - gap / 2))
            Color.clear.frame(width: gap)
            VStack(spacing: 12) {
                sideSwitch
                ScrollView { sideList.padding(.vertical, 8) }
                    .scrollBounceBehavior(.basedOnSize)
                    .frame(maxHeight: proxy.size.height * 0.8)
            }
            .frame(maxWidth: 420)
            .padding(.horizontal, 24)
            .frame(width: max(0, proxy.size.width - crease - gap / 2))
            .transition(.opacity)
        }
        .frame(maxHeight: .infinity)
    }

    /// The player at the left, and the list beside it when it is open.
    private func wide(_ episode: Episode, size: CGSize) -> some View {
        let cover = min(340, size.height * 0.42)
        return HStack(alignment: .center, spacing: 56) {
            VStack(spacing: 18) {
                artwork(episode, size: cover)
                titleRow(episode)
                Scrubber(player: player)
                controls
            }
            .frame(width: max(cover, 340))
            if isListing {
                ScrollView { sideList.padding(.vertical, 8) }
                    .scrollBounceBehavior(.basedOnSize)
                    .frame(maxWidth: 460, maxHeight: size.height * 0.7)
                    .transition(.opacity.combined(with: .move(edge: .trailing)))
            }
        }
        .padding(.horizontal, 56)
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .overlay(alignment: .bottomTrailing) { if isListing { sideSwitch.padding(20) } }
    }

    /// As in Apple's Podcasts: the list takes the cover's place, which becomes small beside the title. The position and the
    /// controls stay at the foot.
    private func narrow(_ episode: Episode, size: CGSize) -> some View {
        VStack(spacing: 18) {
            if isListing {
                HStack(spacing: 12) {
                    CoverView(url: episode.cover, size: 56)
                    titleRow(episode)
                }
                sideSwitch
                ScrollView { sideList.padding(16) }
                    .scrollBounceBehavior(.basedOnSize)
                    .background(.ultraThinMaterial, in: RoundedRectangle(cornerRadius: 24))
                    .frame(maxHeight: .infinity)
            } else {
                Spacer(minLength: 0)
                artwork(episode, size: min(size.width - 48, size.height * 0.42, 360))
                Spacer(minLength: 0)
                titleRow(episode)
            }
            Scrubber(player: player)
            controls
        }
        .frame(maxWidth: 440)
        .padding(.horizontal, 24)
        .padding(.top, 8)
        .padding(.bottom, 20)
        .frame(maxWidth: .infinity)
    }

    private func artwork(_ episode: Episode, size: CGFloat) -> some View {
        CoverView(url: episode.cover, size: size).shadow(color: .black.opacity(0.35), radius: 24, y: 10)
    }

    private func titleRow(_ episode: Episode) -> some View {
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
    }

    #if os(iOS)
        @ToolbarContentBuilder
        private var bar: some ToolbarContent {
            ToolbarItem(placement: .cancellationAction) {
                Button("Close the player", systemImage: "xmark", action: leave)
            }
            ToolbarItemGroup(placement: .primaryAction) {
                if player.picture != nil {
                    // Apple's controls have neither; the audio player has them under the position.
                    speed
                    sleep
                }
                AirPlayButton().frame(width: 30, height: 30)
                listButton
            }
        }
    #endif

    private var listButton: some View {
        Button {
            isListing.toggle()
        } label: {
            Label("Chapters and up next", systemImage: "list.bullet")
                .foregroundStyle(Palette.text)
        }
        .accessibilityAddTraits(isListing ? .isSelected : [])
        .help(isListing ? "Hide chapters and up next" : "Chapters and up next")
    }

    /// The cover, large and blurred, darkened so the words on it can be read. It is content, not glass.
    private func backdrop(_ episode: Episode, size: CGSize) -> some View {
        ZStack {
            Color.black
            CoverView(url: episode.cover, size: 400)
                .scaleEffect(max(size.width, size.height) / 400 * 1.3)
                .blur(radius: 60)
                .opacity(0.9)
            Color.black.opacity(0.45)
        }
        .frame(width: size.width, height: size.height)
        .clipped()
        .ignoresSafeArea()
        .accessibilityHidden(true)
        .allowsHitTesting(false)
    }

    /// On the Mac: Close at the leading side, and AirPlay with the list at the trailing side, in one pill. They float, in glass.
    private var topBar: some View {
        HStack {
            Button(action: leave) {
                Image(systemName: "xmark").font(.body.weight(.semibold)).foregroundStyle(Palette.text)
                    .frame(width: 44, height: 44)
            }
            .buttonStyle(.plain)
            .modifier(GlassCircle())
            .keyboardShortcut(.cancelAction)
            .accessibilityLabel("Close the player")
            .help("Close the player")
            Spacer()
            HStack(spacing: 2) {
                if player.picture != nil {
                    // Plain, and as tall as the pill: a menu's own style draws a square that goes past it.
                    speed.buttonStyle(.plain)
                    sleep.buttonStyle(.plain)
                }
                AirPlayButton().frame(width: 44, height: 44)
                listButton
                    .labelStyle(.iconOnly)
                    .font(.body.weight(.semibold))
                    .frame(width: 44, height: 44)
                    .contentShape(Rectangle())
                    .buttonStyle(.plain)
            }
            .padding(.horizontal, 4)
            .modifier(GlassCapsule())
        }
        .padding(.horizontal, 20)
        .padding(.top, 14)
    }

    /// The sides that have something. Chapters first.
    private var sides: [PlayerSide] {
        (player.chapters.isEmpty ? [] : [.chapters]) + (player.queue.isEmpty ? [] : [.upNext])
    }

    @ViewBuilder
    private var sideList: some View {
        let shown = sides.contains(side) ? side : sides.first
        switch shown {
        case .chapters: chapterList
        case .upNext: upNext
        case nil:
            Text("No chapters, and nothing up next.").font(.subheadline).foregroundStyle(Palette.muted)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
    }

    /// Chapters or up next, as Music's switch between lyrics and the queue. Only when there are both.
    @ViewBuilder
    private var sideSwitch: some View {
        if sides.count > 1 {
            PillSegments(title: "Show", options: sides, label: \.title, selection: $side).fixedSize()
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
                    Text(left).font(.subheadline.weight(.semibold)).monospacedDigit().foregroundStyle(Palette.text)
                } else if player.sleep == .endOfEpisode {
                    Image(systemName: "moon.zzz.fill").foregroundStyle(Palette.text)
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
                leave()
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

    private var chapterList: some View {
        let current = player.chapter
        return VStack(alignment: .leading, spacing: 2) {
            Text("Chapters").font(.headline).foregroundStyle(Palette.text).accessibilityAddTraits(.isHeader)
                .padding(.bottom, 6)
            ForEach(Array(player.chapters.enumerated()), id: \.offset) { index, chapter in
                let isCurrent = index == current
                let length = player.chapterLength(index)
                Button {
                    player.playChapter(index)
                } label: {
                    HStack(spacing: 10) {
                        Group {
                            if isCurrent {
                                Image(systemName: "waveform").foregroundStyle(Palette.text)
                                    .symbolEffect(.variableColor.iterative, isActive: player.isPlaying)
                            } else {
                                Text("\(index + 1)").foregroundStyle(Palette.muted)
                            }
                        }
                        .font(.subheadline).monospacedDigit().frame(width: 24, alignment: .leading)
                        Text(chapter.title.isEmpty ? "Chapter \(index + 1)" : chapter.title)
                            .font(.subheadline).foregroundStyle(Palette.text).lineLimit(1)
                        Spacer(minLength: 8)
                        if isCurrent, let length {
                            Text("-" + PlayTime.clock(max(0, chapter.start + length - player.time)))
                        } else if let length {
                            Text(PlayTime.chapter(length))
                        }
                    }
                    .font(.subheadline).monospacedDigit().foregroundStyle(Palette.muted)
                    .padding(.vertical, 6)
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(
                    "Chapter \(index + 1), \(chapter.title)" + (length.map { ", \(PlayTime.length($0))" } ?? ""))
                .accessibilityAddTraits(isCurrent ? .isSelected : [])
            }
        }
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
