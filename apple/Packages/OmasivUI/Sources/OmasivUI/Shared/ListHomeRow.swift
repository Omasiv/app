import SwiftUI

/// A row of a page of lists, such as the Reader's feeds and the Library's lists on the phone: an accent symbol, the
/// name and, when there is one, how many.
struct ListHomeRow: View {
    let title: String
    let symbol: String
    let count: Int?
    let open: () -> Void

    var body: some View {
        Button(action: open) {
            HStack(spacing: 12) {
                Image(systemName: symbol).foregroundStyle(Palette.accent).frame(width: 22)
                Text(title).foregroundStyle(Palette.text).lineLimit(1)
                Spacer(minLength: 8)
                if let count, count > 0 { Text("\(count)").monospacedDigit().foregroundStyle(Palette.muted) }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .listRowBackground(Palette.sunk)
    }
}
