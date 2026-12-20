import OmasivKit
import SwiftUI

extension EnvironmentValues {
    /// The page shows its own buttons, because the window's would go to the Duo's side rail, away from what they act on
    /// (ADR 0137).
    @Entry var hasButtonsInPage = false
}

/// The panel that a list is on when the open item is beside it.
struct ListPanel<Header: View, Content: View>: View {
    /// The panel fills the screen's corners, with the same gap at each outer side, and its corners follow the device's.
    let isAtScreenEdge: Bool
    @ViewBuilder let header: Header
    @ViewBuilder let content: Content

    private static var gap: CGFloat { 10 }
    private static var radius: CGFloat { 20 }

    var body: some View {
        VStack(spacing: 0) {
            VStack(spacing: 12) { header }
                .padding(.horizontal, isAtScreenEdge ? 18 : 14)
                .padding(.top, isAtScreenEdge ? 18 : 14)
                .padding(.bottom, 8)
            content
        }
        .background(Palette.sunk)
        .clipShape(shape)
        .padding(.leading, Self.gap)
        .padding(.vertical, Self.gap)
        // Only the device's own margins. The keyboard still makes the panel shorter.
        .ignoresSafeArea(.container, edges: isAtScreenEdge ? [.top, .bottom, .leading] : [])
    }

    private var shape: AnyShape {
        if isAtScreenEdge, #available(anyAppleOS 26, *) {
            return AnyShape(
                ConcentricRectangle(
                    topLeadingCorner: .concentric(minimum: .fixed(Self.radius)),
                    topTrailingCorner: .fixed(Self.radius),
                    bottomLeadingCorner: .concentric(minimum: .fixed(Self.radius)),
                    bottomTrailingCorner: .fixed(Self.radius)))
        }
        return AnyShape(RoundedRectangle(cornerRadius: Self.radius))
    }
}

/// The search field of a list on a panel. The system's would go over the open item.
struct PanelSearchField: View {
    let prompt: String
    @Binding var text: String

    var body: some View {
        HStack(spacing: 8) {
            Image(systemName: "magnifyingglass").foregroundStyle(Palette.muted).accessibilityHidden(true)
            TextField("Search", text: $text, prompt: Text(prompt).foregroundStyle(Palette.muted))
                .labelsHidden()
                .textFieldStyle(.plain)
                .foregroundStyle(Palette.text)
                .submitLabel(.search)
                .autocorrectionDisabled()
            if !text.isEmpty {
                Button {
                    text = ""
                } label: {
                    Image(systemName: "xmark.circle.fill").foregroundStyle(Palette.muted).contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Clear the search")
            }
        }
        .padding(.horizontal, 12)
        #if os(macOS)
            .padding(.vertical, 6)
        #else
            .frame(minHeight: 40)
        #endif
        .background(Palette.page, in: Capsule())
    }
}

/// A page's own buttons, as symbols in one glass capsule.
struct PageButtons<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        HStack(spacing: 0) { content }
            .labelStyle(.iconOnly)
            .menuStyle(.button)
            .buttonStyle(PageButtonStyle())
            .menuIndicator(.hidden)
            .modifier(GlassCapsule())
            .fixedSize()
    }
}

private struct PageButtonStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .foregroundStyle(Palette.text)
            .frame(width: 44, height: 44)
            .contentShape(Rectangle())
            .opacity(configuration.isPressed ? 0.6 : 1)
    }
}

/// What the Library says about its sync, at the foot of the list. It is the sync button too.
struct LibrarySync: Equatable {
    let title: String
    /// Nothing can be sent while this is false: there is no repository behind the Library, or a sync is running.
    let canSync: Bool
    let isWorking: Bool

    init?(_ status: RepositoryStatus?, work: String?) {
        guard let status, status.isSet else { return nil }
        isWorking = work != nil
        canSync = status.isLinked && work == nil
        if let work {
            title = work
        } else if !status.isLinked {
            title = "On this device only"
        } else {
            switch status.pending {
            case 0: title = "Sync"
            case 1: title = "1 change to sync"
            default: title = "\(status.pending) changes to sync"
            }
        }
    }
}

struct LibrarySyncLine: View {
    let sync: LibrarySync
    let onSync: () -> Void

    var body: some View {
        Group {
            if sync.canSync {
                Button(action: onSync) {
                    Label(sync.title, systemImage: "arrow.triangle.2.circlepath")
                }
                .pillStyle()
                .help("Sync the Library")
            } else {
                HStack(spacing: 8) {
                    if sync.isWorking { ProgressView().controlSize(.small) }
                    Text(sync.title).foregroundStyle(Palette.muted)
                }
                .padding(.horizontal, 14)
                .padding(.vertical, 8)
                .modifier(GlassCapsule())
                .accessibilityElement(children: .combine)
            }
        }
        .font(.subheadline)
        .padding(.horizontal, 14)
        .padding(.vertical, 10)
        .frame(maxWidth: .infinity, alignment: .leading)
    }
}
