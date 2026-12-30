import SwiftUI

/// The pause after an update: what the user can do now, and Continue (ADR 0272). It has the look of the onboarding.
struct WhatsNewSheet: View {
    let entry: WhatsNew.Entry
    let onShown: () -> Void
    @Environment(\.dismiss) private var dismiss
    @Environment(\.dynamicTypeSize) private var typeSize
    @State private var contentHeight: CGFloat = 0
    @State private var buttonHeight: CGFloat = 0

    var body: some View {
        // The button is below the text, not over it: on glass the text would show through.
        VStack(spacing: 0) {
            ScrollView {
                VStack(alignment: .leading, spacing: 28) {
                    VStack(alignment: .leading, spacing: 6) {
                        Text("What's New").font(.title.weight(.bold)).foregroundStyle(Palette.text)
                            .accessibilityAddTraits(.isHeader)
                        Text("Omasiv \(entry.version)").foregroundStyle(Palette.muted)
                    }
                    WhatsNewPoints(features: entry.features)
                }
                .frame(maxWidth: .infinity, alignment: .leading)
                .padding(.horizontal, 24)
                .padding(.top, 36)
                .padding(.bottom, 24)
                .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { contentHeight = $0 }
            }
            .scrollBounceBehavior(.basedOnSize)
            Button {
                dismiss()
            } label: {
                FilledPillLabel(title: "Continue", isFullWidth: true)
            }
            .prominentPillStyle()
            .keyboardShortcut(.defaultAction)
            .padding(.horizontal, 24)
            .padding(.vertical, 16)
            .onGeometryChange(for: CGFloat.self) { $0.size.height } action: { buttonHeight = $0 }
        }
        .pageBackground()
        #if os(macOS)
            .frame(width: 440, height: min(max(contentHeight + buttonHeight, 240), 560))
            .onExitCommand { dismiss() }
        #else
            .environment(\.isInGlassSheet, true)
            .presentationDetents(detents)
            .presentationDragIndicator(.visible)
        #endif
        .onAppear(perform: onShown)
    }

    #if os(iOS)
        /// As tall as what is in it. With the largest text it is full, and scrolls.
        private var detents: Set<PresentationDetent> {
            contentHeight == 0 || typeSize.isAccessibilitySize ? [.large] : [.height(contentHeight + buttonHeight)]
        }
    #endif
}

/// A version's features, as the onboarding shows its points.
struct WhatsNewPoints: View {
    let features: [WhatsNew.Feature]

    var body: some View {
        VStack(alignment: .leading, spacing: 18) {
            ForEach(features, id: \.title) { WelcomePoint(symbol: $0.symbol, title: $0.title, text: $0.detail) }
        }
    }
}

/// Every version with something new, newest first, from About.
struct WhatsNewPage: View {
    var body: some View {
        Form {
            ForEach(WhatsNew.entries) { entry in
                Section(entry.version) {
                    WhatsNewPoints(features: entry.features).padding(.vertical, 6)
                }
                .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .navigationTitle("What's New")
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
        #endif
    }
}
