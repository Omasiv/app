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

    #if os(iOS)
        /// The player over the tabs of the phone and the Duo, where the system puts one.
        func playerAccessory(_ player: EpisodePlayer) -> some View { modifier(PlayerAccessory(player: player)) }
    #endif
}

private struct PlayerPill: ViewModifier {
    let player: EpisodePlayer
    let lead: CGFloat
    @State private var isOpen = false
    @State private var isTyping = false
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    func body(content: Content) -> some View {
        content
            .safeAreaInset(edge: .bottom, spacing: 0) {
                if player.episode != nil, !isTyping {
                    MiniPlayer(player: player, isWide: true) { isOpen = true }
                        .padding(.leading, 10)
                        .padding(.trailing, 8)
                        .padding(.vertical, 6)
                        .modifier(GlassCapsule())
                        .popover(isPresented: $isOpen) {
                            PlayerPanel(player: player)
                                .frame(width: 320)
                                .frame(height: player.queue.isEmpty ? 540 : 640)
                                .background(Palette.page)
                        }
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

#if os(iOS)
    private struct PlayerAccessory: ViewModifier {
        let player: EpisodePlayer
        @State private var isOpen = false

        func body(content: Content) -> some View {
            bar(content)
                .sheet(isPresented: $isOpen) {
                    PlayerPanel(player: player)
                        .frame(maxWidth: 420)
                        .frame(maxWidth: .infinity)
                        .background(Palette.page.ignoresSafeArea())
                        .presentationDetents([.height(560), .large])
                        .presentationDragIndicator(.visible)
                }
        }

        @ViewBuilder
        private func bar(_ content: Content) -> some View {
            if #available(iOS 26.1, *) {
                content.tabViewBottomAccessory(isEnabled: player.episode != nil) {
                    MiniPlayer(player: player, isWide: false) { isOpen = true }.padding(.horizontal, 12)
                }
            } else {
                // Above the tabs, which are 49 points high.
                content.overlay(alignment: .bottom) {
                    if player.episode != nil {
                        MiniPlayer(player: player, isWide: false) { isOpen = true }
                            .padding(.horizontal, 12)
                            .padding(.vertical, 6)
                            .modifier(GlassCapsule())
                            .padding(.horizontal, 16)
                            .padding(.bottom, 57)
                    }
                }
                .ignoresSafeArea(.keyboard, edges: .bottom)
            }
        }
    }
#endif
