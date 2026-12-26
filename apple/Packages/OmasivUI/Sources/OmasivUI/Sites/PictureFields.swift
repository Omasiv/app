import OmasivKit
import SwiftUI

/// Where a chosen picture, post or record goes: a field, or one place in its list (ADR 0227, 0228).
struct FieldSlot: Identifiable, Equatable {
    let field: FieldDefinition
    /// The object names above the field.
    let path: [String]
    /// The item to change in a list; nil for a new one, and for a field with one value.
    var index: Int?
    var id: String { (path + [field.name, "\(index ?? -1)"]).joined(separator: "\n") }

    /// The field's value with the chosen one in it.
    func value(_ old: Any?, with chosen: String) -> Any {
        guard field.type == "list" else { return chosen }
        var list = old as? [Any] ?? []
        if let index, list.indices.contains(index) { list[index] = chosen } else { list.append(chosen) }
        return list
    }

    static func moved(_ list: [Any], from: IndexSet, to: Int) -> [Any] {
        var next = list
        next.move(fromOffsets: from, toOffset: to)
        return next
    }
}

/// A picture as a post's field has it: shown when the site's media has it, else its address as written.
struct FieldPicture: View {
    let address: String
    let pictures: PostMedia?
    let isSmall: Bool

    private var file: MediaAsset? { pictures?.file(at: address) }

    var body: some View {
        if let file, let media = pictures?.media {
            if isSmall {
                MediaFileThumb(media: media, file: file).frame(width: 44, height: 44)
                name(MediaShelf.name(file))
            } else {
                if MediaShelf.canDraw(file) {
                    CopyPictureView(
                        picture: CopyPicture(url: media.pictureURL(file), name: MediaShelf.name(file), link: nil),
                        store: media.pictures, address: file.url
                    )
                    .frame(maxHeight: 220)
                }
                name(MediaShelf.name(file))
            }
        } else {
            VStack(alignment: .leading, spacing: 2) {
                name(address)
                if pictures?.media.shelf != nil {
                    Text("Not in this site's media").font(.footnote).foregroundStyle(Palette.muted)
                }
            }
        }
    }

    private func name(_ text: String) -> some View {
        Text(text).foregroundStyle(Palette.text).lineLimit(2).truncationMode(.middle)
    }
}

/// A field with one picture: the picture, wide, with Change and Remove.
struct PictureRow: View {
    let label: String
    let address: String
    let pictures: PostMedia?
    let onChoose: () -> Void
    let onRemove: () -> Void

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(label).font(.footnote).foregroundStyle(Palette.muted)
            if address.isEmpty {
                Button("Choose Picture…", action: onChoose)
            } else {
                FieldPicture(address: address, pictures: pictures, isSmall: false)
                WrappingButtons {
                    Button("Change…", action: onChoose)
                    Button("Remove", role: .destructive, action: onRemove)
                }
            }
        }
        .pillStyle()
        .disabled(pictures == nil)
        .padding(.vertical, 2)
    }
}

/// A list of pictures, posts or records on its own page: each can be changed, moved and removed, and new ones added at
/// the foot. A record with fields of its own opens instead of being chosen again (ADR 0248).
struct FieldListSection<Row: View>: View {
    let draft: PostDraft
    let field: FieldDefinition
    let path: [String]
    let title: String
    /// What one is called, such as "Picture".
    let noun: String
    var canChoose = true
    var onChoose: (FieldSlot) -> Void = { _ in }
    /// Opens an item's own fields, and a new one once it is added.
    var onOpen: ((Int) -> Void)?
    @ViewBuilder let row: (Any, Int) -> Row

    private var list: [Any] { PostField.object(draft.values, at: path)[field.name] as? [Any] ?? [] }

    private func save(_ list: [Any]) { draft.set(in: path, field.name, list.isEmpty ? draft.emptied([Any]()) : list) }

    var body: some View {
        Section {
            ForEach(Array(list.enumerated()), id: \.offset) { at, value in item(value, at: at) }
                .onMove { save(FieldSlot.moved(list, from: $0, to: $1)) }
                .onDelete { offsets in
                    var next = list
                    next.remove(atOffsets: offsets)
                    save(next)
                }
            Button(onOpen == nil ? "Add \(noun)…" : "Add \(noun)") { add() }
                .pillStyle()
                .disabled(!canChoose)
        } header: {
            Text(title)
        }
        .listRowBackground(Palette.sunk)
    }

    private func add() {
        guard let onOpen else { return onChoose(FieldSlot(field: field, path: path)) }
        let next = list + [[String: Any]()]
        save(next)
        onOpen(next.count - 1)
    }

    private func item(_ value: Any, at index: Int) -> some View {
        HStack(spacing: 12) {
            row(value, index)
            Spacer(minLength: 8)
            Menu {
                if onOpen == nil {
                    Button("Change…", systemImage: "arrow.triangle.2.circlepath") {
                        onChoose(FieldSlot(field: field, path: path, index: index))
                    }
                    .disabled(!canChoose)
                }
                Button("Move Up", systemImage: "arrow.up") {
                    save(FieldSlot.moved(list, from: [index], to: index - 1))
                }
                .disabled(index == 0)
                Button("Move Down", systemImage: "arrow.down") {
                    save(FieldSlot.moved(list, from: [index], to: index + 2))
                }
                .disabled(index == list.count - 1)
                Button("Remove", systemImage: "trash", role: .destructive) {
                    var next = list
                    guard next.indices.contains(index) else { return }
                    next.remove(at: index)
                    save(next)
                }
            } label: {
                Image(systemName: "ellipsis")
                    .foregroundStyle(Palette.muted)
                    .frame(minWidth: 32, minHeight: 44)
                    .contentShape(Rectangle())
            }
            .menuIndicator(.hidden)
            .buttonStyle(.plain)
            .fixedSize()
            .accessibilityLabel("\(noun) \(index + 1)")
        }
    }
}
