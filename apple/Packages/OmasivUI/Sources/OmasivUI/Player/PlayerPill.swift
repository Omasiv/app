import SwiftUI

/// Where the open item is on its page, for what floats over it and not over the list.
@MainActor
@Observable
final class OpenPane {
    /// The space that the list takes at the leading side.
    var lead: CGFloat = 0
}

extension View {
    /// The player's pill at the foot of a page. The page ends above it (ADR 0154).
    /// - Parameter lead: the space at the leading side that it keeps away from.
    func playerPill(_ player: EpisodePlayer, lead: CGFloat) -> some View {
        modifier(PlayerPill(player: player, lead: lead))
    }

    /// The full player over the whole window, when the pill opens it (ADR 0162): an overlay on the Mac, a full-screen cover
    /// on the iPad.
    func fullPlayer(_ player: EpisodePlayer) -> some View { modifier(FullPlayer(player: player)) }

    #if os(iOS)
        /// The player over the tabs of the phone and the Duo, where the system puts one.
        func playerAccessory(_ player: EpisodePlayer) -> some View { modifier(PlayerAccessory(player: player)) }
    #endif
}

private struct PlayerPill: ViewModifier {
    let player: EpisodePlayer
    let lead: CGFloat
    @State private var isTyping = false
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    func body(content: Content) -> some View {
        content
            .safeAreaInset(edge: .bottom, spacing: 0) {
                if player.episode != nil, !isTyping {
                    MiniPlayer(player: player, isWide: true) { player.isFullScreen = true }
                        .padding(.leading, 10)
                        .padding(.trailing, 8)
                        .padding(.vertical, 6)
                        .modifier(GlassCapsule())
                        #if os(iOS)
                            // The iPad and the open Duo float this pill too, and are touched.
                            .modifier(SwipeToClose(player: player))
                        #endif
                        .frame(maxWidth: 460)
                        .padding(.horizontal, 16)
                        .padding(.vertical, 12)
                        .frame(maxWidth: .infinity)
                        .padding(.leading, lead)
                        .transition(reduceMotion ? .opacity : .move(edge: .bottom).combined(with: .opacity))
                }
            }
            .animation(.snappy, value: player.episode == nil)
            #if os(iOS)
                // The keyboard would lift it over what is typed.
                .onReceive(NotificationCenter.default.publisher(for: UIResponder.keyboardWillShowNotification)) { _ in
                    isTyping = true
                }
                .onReceive(NotificationCenter.default.publisher(for: UIResponder.keyboardWillHideNotification)) { _ in
                    isTyping = false
                }
            #endif
    }
}

private struct FullPlayer: ViewModifier {
    @Bindable var player: EpisodePlayer
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    private var isOpen: Bool { player.isFullScreen && player.episode != nil }
    private func close() { player.isFullScreen = false }

    func body(content: Content) -> some View {
        #if os(macOS)
            content
                .overlay {
                    if isOpen {
                        PlayerPanel(player: player, onClose: close)
                            .ignoresSafeArea()
                            .transition(reduceMotion ? .opacity : .opacity.combined(with: .scale(scale: 0.98)))
                    }
                }
                .toolbar(isOpen ? .hidden : .automatic, for: .windowToolbar)
                .animation(.snappy(duration: 0.3), value: isOpen)
        #else
            content.fullScreenCover(isPresented: Binding(get: { isOpen }, set: { if !$0 { close() } })) {
                PlayerPanel(player: player, onClose: close)
            }
        #endif
    }
}

#if os(iOS)
    private struct PlayerAccessory: ViewModifier {
        let player: EpisodePlayer
        @State private var isOpen = false

        func body(content: Content) -> some View {
            // The same full player as on the Mac and the iPad (ADR 0162).
            bar(content)
                .fullScreenCover(isPresented: $isOpen) {
                    PlayerPanel(player: player) { isOpen = false }
                }
        }

        @ViewBuilder
        private func bar(_ content: Content) -> some View {
            if #available(iOS 26.1, *) {
                content.tabViewBottomAccessory(isEnabled: player.episode != nil) {
                    MiniPlayer(player: player, isWide: false) { isOpen = true }.padding(.horizontal, 12)
                        .modifier(SwipeToClose(player: player))
                }
            } else {
                // Above the tabs, which are 49 points high.
                content.overlay(alignment: .bottom) {
                    if player.episode != nil {
                        MiniPlayer(player: player, isWide: false) { isOpen = true }
                            .padding(.horizontal, 12)
                            .padding(.vertical, 6)
                            .modifier(GlassCapsule())
                            .modifier(SwipeToClose(player: player))
                            .padding(.horizontal, 16)
                            .padding(.bottom, 57)
                    }
                }
                .ignoresSafeArea(.keyboard, edges: .bottom)
            }
        }
    }
#endif

/// Swiping a pill to the left closes the player; the place is kept. It follows the finger, and springs back when it was not
/// swiped far enough. What it uncovers says "Close", which grows on the way and is firm, with a tap felt, from where letting
/// go closes it. Only a swipe that is more across than up or down counts, as the system scrolls the tab bar with the others.
struct SwipeToClose: ViewModifier {
    let player: EpisodePlayer
    @State private var offset: CGFloat = 0
    @State private var width: CGFloat = 1

    /// Whether a swipe this far, on a pill this wide, closes it: a third of the way.
    static func closes(_ dx: CGFloat, width: CGFloat) -> Bool { width > 0 && -dx > width / 3 }

    private var willClose: Bool { Self.closes(offset, width: width) }
    /// How far to closing, from 0 to 1.
    private var share: Double { min(1, Double(-offset / max(width / 3, 1))) }

    func body(content: Content) -> some View {
        content
            .offset(x: offset)
            .opacity(1 - min(0.6, Double(-offset / max(width, 1))))
            .background(alignment: .trailing) {
                if offset < 0 {
                    Label("Close", systemImage: willClose ? "xmark.circle.fill" : "xmark.circle")
                        .labelStyle(.iconOnly)
                        .font(.title2)
                        .foregroundStyle(willClose ? Palette.text : Palette.muted)
                        .scaleEffect(0.6 + 0.4 * share)
                        .opacity(share)
                        .padding(.trailing, 18)
                        .accessibilityHidden(true)
                }
            }
            .sensoryFeedback(.impact(weight: .light), trigger: willClose) { _, new in new }
            .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { width = $0 }
            // Once it moves 20 points it is a swipe, and the pill's buttons let go of the touch; so letting go does not also
            // open the player. A tap never moves that far, and reaches them.
            .highPriorityGesture(
                DragGesture(minimumDistance: 20)
                    .onChanged { value in
                        guard abs(value.translation.width) > abs(value.translation.height) else { return }
                        offset = min(0, value.translation.width)
                    }
                    .onEnded { _ in
                        if willClose {
                            withAnimation(.snappy(duration: 0.2)) { offset = -width }
                            player.close()
                        }
                        withAnimation(.snappy) { offset = 0 }
                    })
            .accessibilityAction(named: "Close player") { player.close() }
    }
}
