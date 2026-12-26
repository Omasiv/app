import OmasivKit
import OmasivSync
import SwiftUI

/// A pinned collection in the sidebar and in the phone's sites list (ADR 0244), with its site: two can have the same name.
struct PinnedRow: View {
    let pin: CollectionPin
    let site: Site

    var body: some View {
        HStack(spacing: 8) {
            Label {
                Text(pin.label).lineLimit(1)
            } icon: {
                Image(systemName: CollectionIcon.symbol(pin.icon)).foregroundStyle(Palette.accent)
            }
            Spacer(minLength: 8)
            Text(site.name).font(.footnote).foregroundStyle(.secondary).lineLimit(1)
        }
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
    }
}

/// A site's pinned collections, as pills under its row in the sites list of the Mac and the iPad (ADR 0246).
struct PinnedPills: View {
    let site: Site
    let model: AppModel
    let onOpen: (CollectionPin) -> Void

    var body: some View {
        let pins = model.collectionPins.filter { $0.siteID == site.id }
        if !pins.isEmpty {
            WrappingButtons {
                ForEach(pins, id: \.id) { pin in
                    Button {
                        onOpen(pin)
                    } label: {
                        Label(pin.label, systemImage: CollectionIcon.symbol(pin.icon))
                            .labelStyle(.titleAndIcon)
                            .lineLimit(1)
                    }
                    .contextMenu { PinButton(pin: pin, model: model) }
                    .accessibilityHint("Opens the collection in \(site.name)")
                }
            }
            .pillStyle()
            // Under the site's name: past the row's margin, the badge and the space after it.
            .padding(.leading, 18 + 36 + 12)
            .padding(.trailing, 18)
            .padding(.bottom, 12)
            .frame(maxWidth: .infinity, alignment: .leading)
        }
    }
}

/// Shows on a collection's row that it is pinned (ADR 0246).
struct PinMark: View {
    let pin: CollectionPin
    let model: AppModel

    var body: some View {
        if model.isPinned(pin) {
            Image(systemName: "pin.fill")
                .font(.caption)
                .foregroundStyle(.secondary)
                .accessibilityLabel("Pinned")
                .help("Pinned")
        }
    }
}

extension View {
    /// Pin or Unpin, from a swipe, a right click or a long press.
    func pinActions(_ pin: CollectionPin, in model: AppModel) -> some View {
        contextMenu { PinButton(pin: pin, model: model) }
            .swipeActions(edge: .leading) { PinButton(pin: pin, model: model).tint(Palette.accentFill) }
    }
}

private struct PinButton: View {
    let pin: CollectionPin
    let model: AppModel

    var body: some View {
        let isPinned = model.isPinned(pin)
        Button(isPinned ? "Unpin" : "Pin", systemImage: isPinned ? "pin.slash" : "pin") {
            withAnimation { model.togglePin(pin) }
        }
    }
}
