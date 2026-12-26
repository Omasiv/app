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
