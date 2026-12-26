import OmasivKit
import SwiftUI

/// What publishing a draft would do, ready to show (ADR 0225).
struct PublishReview: Equatable, Sendable {
    /// A field rule the draft breaks. A publish is refused until it is fixed.
    struct Fix: Equatable, Identifiable, Sendable {
        let path: String
        let field: String
        let message: String
        var id: String { "\(path)\n\(field)\n\(message)" }
    }

    /// An entry or a text file, with what changes in it.
    struct Part: Equatable, Identifiable, Sendable {
        let path: String
        let title: String
        /// "New", "Deleted" or "Renamed from hello.md"; empty for a plain change.
        let note: String
        let isDeleted: Bool
        let fields: [PostChanges.Field]
        let lines: [PostChanges.Line]
        /// Lines left out of a long change.
        let more: Int
        var id: String { path }
    }

    /// The draft as it was read: publishing this version sends what was shown.
    let tip: String
    let fixes: [Fix]
    /// The names of files that also changed on the site since the draft began.
    let clashes: [String]
    let parts: [Part]
    /// Pictures and other files without text.
    let files: [ReviewChange]

    /// The most lines of one change that are shown.
    static let lineLimit = 200

    static func read(_ client: SiteClient, _ site: Site, draft: String) async throws -> PublishReview {
        let found = try await client.draftReview(site, draft: draft)
        // A long post takes a moment to compare.
        return await Task.detached { PublishReview(found) }.value
    }

    init(_ r: DraftReview) {
        tip = r.tip
        fixes = r.rules.flatMap { e in e.issues.map { Fix(path: e.path, field: $0.field, message: $0.message) } }
        clashes = (r.entries.map(\.change) + r.files.map(\.change)).filter(\.clashes).map { Self.name($0.path) }
        parts = r.entries.map(Self.part) + r.files.filter(\.isText).map(Self.part)
        files = r.files.filter { !$0.isText }.map(\.change)
    }

    private static func part(_ e: ReviewEntry) -> Part {
        let note =
            !e.hasWas
            ? "New" : !e.hasNow ? "Deleted" : e.was.ref.path != e.now.ref.path ? "Renamed from \(name(e.was.ref.path))" : ""
        let fields =
            e.hasNow
            ? PostChanges.fields(from: e.hasWas ? SitePostView.fields(e.was) : [:], to: SitePostView.fields(e.now)) : []
        return part(
            path: e.change.path, title: e.title, note: note, fields: fields, was: e.hasWas ? e.was.body : nil,
            now: e.hasNow ? e.now.body : nil)
    }

    private static func part(_ f: ReviewFile) -> Part {
        part(
            path: f.change.path, title: name(f.change.path), note: f.change.kind == "added" ? "New" : f.change.kind == "deleted" ? "Deleted" : "",
            fields: [], was: f.change.kind == "added" ? nil : f.was, now: f.change.kind == "deleted" ? nil : f.now)
    }

    /// - Parameters was, now: a side's text; nil when the draft adds or deletes the file. A deleted one's is not shown.
    private static func part(
        path: String, title: String, note: String, fields: [PostChanges.Field], was: String?, now: String?
    ) -> Part {
        var lines: [PostChanges.Line] = []
        if let now {
            if let was {
                lines = PostChanges.lines(from: was, to: now)
            } else if !now.trimmed.isEmpty {
                lines = now.trimmingCharacters(in: .newlines).components(separatedBy: "\n").map { .added($0) }
            }
        }
        return Part(
            path: path, title: title, note: note, isDeleted: now == nil, fields: fields,
            lines: Array(lines.prefix(lineLimit)), more: max(0, lines.count - lineLimit))
    }

    static func name(_ path: String) -> String { path.split(separator: "/").last.map(String.init) ?? path }

    /// "Added · 240 KB"; a file whose size is not known, or is gone, has only the first.
    static func detail(_ file: ReviewChange) -> String {
        let kind = file.kind.prefix(1).uppercased() + file.kind.dropFirst()
        return file.size > 0 ? "\(kind) · \(file.size.formatted(.byteCount(style: .file)))" : kind
    }

    /// The warning about files that also changed on the site; nil when none did.
    var clashWarning: String? {
        guard let first = clashes.first else { return nil }
        let who = clashes.count == 1 ? "“\(first)”" : "\(clashes.count) of these files"
        return "\(who) also changed on the site since this draft began. Publish asks which version to keep."
    }
}

/// A review's sections of a form: what to fix first, what changes, then the files (ADR 0225).
struct PublishReviewSections: View {
    let review: PublishReview
    /// Goes to a problem's field; nil where the post is not open to fix.
    var onFix: ((PublishReview.Fix) -> Void)?

    var body: some View {
        Group {
            if !review.fixes.isEmpty {
                Section("Fix first") {
                    ForEach(review.fixes) { fix($0) }
                }
            }
            if let warning = review.clashWarning {
                Section { Text(warning).foregroundStyle(.orange) }
            }
            ForEach(review.parts) { part($0) }
            if !review.files.isEmpty {
                Section("Files") {
                    ForEach(review.files, id: \.path) { file in
                        LabeledContent(PublishReview.name(file.path)) {
                            Text(PublishReview.detail(file)).foregroundStyle(Palette.muted)
                        }
                    }
                }
            }
            if review.parts.isEmpty, review.files.isEmpty {
                Section { Text("The draft is the same as the site.").foregroundStyle(Palette.muted) }
            }
        }
        .listRowBackground(Palette.sunk)
    }

    @ViewBuilder
    private func fix(_ fix: PublishReview.Fix) -> some View {
        if let onFix {
            Button {
                onFix(fix)
            } label: {
                HStack(spacing: 12) {
                    fixText(fix).frame(maxWidth: .infinity, alignment: .leading)
                    Image(systemName: "chevron.forward")
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(Palette.muted)
                        .accessibilityHidden(true)
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
        } else {
            fixText(fix)
        }
    }

    private func fixText(_ fix: PublishReview.Fix) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(fix.message).foregroundStyle(Palette.red)
            if !fix.field.isEmpty { Text(fix.field).font(.caption).foregroundStyle(Palette.muted) }
        }
    }

    private func part(_ p: PublishReview.Part) -> some View {
        Section {
            if p.isDeleted {
                Text("Taken off the site.").foregroundStyle(Palette.muted)
            } else if p.fields.isEmpty, p.lines.isEmpty {
                Text("Its fields and text stay the same.").foregroundStyle(Palette.muted)
            } else {
                VStack(alignment: .leading, spacing: 2) {
                    ChangeLines(fields: p.fields, lines: p.lines)
                    if p.more > 0 {
                        Text(p.more == 1 ? "1 more line" : "\(p.more) more lines")
                            .font(.footnote)
                            .foregroundStyle(Palette.muted)
                            .padding(.vertical, 4)
                    }
                }
            }
        } header: {
            HStack {
                Text(p.title).lineLimit(1).truncationMode(.middle)
                Spacer()
                Text(p.note).font(.caption).lineLimit(1)
            }
            .textCase(nil)
        }
    }
}

extension Draft {
    /// This draft at the version a review read.
    func at(_ tip: String?) -> Draft {
        Draft(name: name, tip: tip ?? self.tip, base: base, touched: touched, when: when)
    }
}
