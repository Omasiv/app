import SwiftUI

/// Changed fields, old over new, then the lines removed and added. History and the publish review show it (ADR 0225).
/// It is a list of rows, for the stack it is put in.
struct ChangeLines: View {
    let fields: [PostChanges.Field]
    let lines: [PostChanges.Line]

    var body: some View {
        ForEach(fields) { field in
            Text(field.name).font(.footnote).foregroundStyle(Palette.muted).padding(.top, 6)
            if !field.was.isEmpty { line(field.was, mark: "−", tint: Palette.red, spoken: "Removed") }
            if !field.now.isEmpty { line(field.now, mark: "+", tint: .green, spoken: "Added") }
        }
        if !fields.isEmpty, !lines.isEmpty {
            Text("Text").font(.footnote).foregroundStyle(Palette.muted).padding(.top, 6)
        }
        ForEach(Array(lines.enumerated()), id: \.offset) { _, change in
            switch change {
            case .same(let text): line(text, mark: "", tint: nil, spoken: "")
            case .added(let text): line(text, mark: "+", tint: .green, spoken: "Added")
            case .removed(let text): line(text, mark: "−", tint: Palette.red, spoken: "Removed")
            case .gap(let count):
                Text(count == 1 ? "1 unchanged line" : "\(count) unchanged lines")
                    .font(.footnote)
                    .foregroundStyle(Palette.muted)
                    .padding(.vertical, 4)
            }
        }
    }

    private func line(_ text: String, mark: String, tint: Color?, spoken: String) -> some View {
        HStack(alignment: .firstTextBaseline, spacing: 8) {
            Text(mark).monospaced().foregroundStyle(Palette.muted).frame(width: 12)
            Text(text.isEmpty ? " " : text)
                .foregroundStyle(Palette.text)
                .textSelection(.enabled)
                .frame(maxWidth: .infinity, alignment: .leading)
        }
        .padding(.horizontal, 8)
        .padding(.vertical, 3)
        .background((tint ?? .clear).opacity(0.15), in: RoundedRectangle(cornerRadius: 6))
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(spoken.isEmpty ? text : "\(spoken): \(text)")
    }
}
