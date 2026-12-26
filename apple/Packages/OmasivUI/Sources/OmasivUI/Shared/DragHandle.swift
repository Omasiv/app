import SwiftUI

/// A row's handle for reordering by dragging, where the form's own reordering does not work (the Mac's grouped forms).
/// The row the handle is dropped on takes the dragged row's place. Tokens carry the list's id, so rows move only within
/// their list.
struct DragHandle<Preview: View>: View {
    let list: UUID
    let index: Int
    /// What is shown under the pointer while dragging: the row, as a card.
    @ViewBuilder let preview: () -> Preview

    var body: some View {
        Image(systemName: "line.3.horizontal")
            .foregroundStyle(Palette.muted)
            .frame(width: Self.target, height: Self.target)
            .contentShape(Rectangle())
            .onDrag {
                ReorderDrag.shared.source = ReorderDrag.Spot(list: list, index: index)
                return NSItemProvider(object: DragToken.token(list, index) as NSString)
            } preview: {
                HStack(spacing: 8) {
                    Image(systemName: "line.3.horizontal").foregroundStyle(Palette.muted)
                    preview()
                }
                .padding(.horizontal, 12)
                .padding(.vertical, 8)
                .frame(minWidth: 280, alignment: .leading)
                .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 10))
            }
            .help("Drag to reorder")
            .accessibilityLabel("Reorder")
            // The target reaches into the space round the handle, so the row keeps its height and its text its place.
            .padding([.vertical, .leading], (Self.size - Self.target) / 2)
            .padding(.trailing, Self.size == Self.target ? 0 : -3)
    }

    /// The handle's own size, and what takes the drag: a finger needs 44 points (ADR 0218).
    private static var size: CGFloat { 22 }
    private static var target: CGFloat {
        #if os(macOS)
            22
        #else
            44
        #endif
    }
}

/// The text a dragged row carries, and moving rows.
enum DragToken {
    static func token(_ list: UUID, _ index: Int) -> String { "\(list.uuidString)#\(index)" }

    /// The index a token carries, when it is from list.
    static func index(_ token: String, in list: UUID) -> Int? {
        let parts = token.split(separator: "#")
        guard parts.count == 2, parts[0] == list.uuidString else { return nil }
        return Int(parts[1])
    }

    /// Moves the element at from to to's place.
    static func move<T>(_ items: inout [T], from: Int, to: Int) {
        guard items.indices.contains(from), items.indices.contains(to), from != to else { return }
        items.insert(items.remove(at: from), at: to)
    }
}

/// The row being dragged, so the row under the pointer can mark the side it will land on.
@MainActor @Observable
final class ReorderDrag {
    struct Spot: Equatable {
        let list: UUID
        let index: Int
    }

    static let shared = ReorderDrag()
    var source: Spot?

    /// Where the landing line goes on the row at index: below it when the dragged row comes from above, above it when
    /// from below; nil on the dragged row itself or for a row of another list.
    static func edge(source: Spot?, list: UUID, index: Int) -> VerticalEdge? {
        guard let source, source.list == list, source.index != index else { return nil }
        return source.index < index ? .bottom : .top
    }
}

extension View {
    /// Takes a dragged row of list here, at index, and moves it with move. While a row of the list is over it, a line
    /// marks where it will land.
    func reorderDrop(list: UUID, index: Int, move: @escaping (_ from: Int, _ to: Int) -> Void) -> some View {
        modifier(ReorderDrop(list: list, index: index, move: move))
    }
}

private struct ReorderDrop: ViewModifier {
    let list: UUID
    let index: Int
    let move: (_ from: Int, _ to: Int) -> Void

    @State private var targeted = false

    private var edge: VerticalEdge? {
        targeted ? ReorderDrag.edge(source: ReorderDrag.shared.source, list: list, index: index) : nil
    }

    func body(content: Content) -> some View {
        content
            .overlay(alignment: edge == .bottom ? .bottom : .top) {
                if let edge {
                    Capsule()
                        .fill(Palette.accent)
                        .frame(height: 3)
                        // On the line between rows, past the row's own padding.
                        .offset(y: edge == .bottom ? 7 : -7)
                        .allowsHitTesting(false)
                }
            }
            .dropDestination(for: String.self) { tokens, _ in
                targeted = false
                ReorderDrag.shared.source = nil
                guard let from = tokens.first.flatMap({ DragToken.index($0, in: list) }) else { return false }
                withAnimation { move(from, index) }
                return true
            } isTargeted: {
                targeted = $0
            }
    }
}
