import Foundation
import OmasivKit

/// A note as the Library's list shows it.
struct NoteRow: Equatable, Identifiable {
    static let untitled = "Untitled note"

    let id: String
    let title: String
    /// The start of its text, without Markdown's signs.
    let excerpt: String
    /// When it changed. Empty for one that has not been made.
    let day: String
    let tags: String
    /// Its text is not in the Library, and needs the user.
    let needsAttention: Bool

    /// The notes that have the words in their title, text or tags. One that is open shows what is being written, and one that
    /// has not been made yet comes first.
    @MainActor
    static func all(
        _ notes: [Note], sessions: [NoteSession], words: String, now: Date = Date(), locale: Locale = .current,
        timeZone: TimeZone = .current
    ) -> [NoteRow] {
        let words = words.trimmed
        var rows: [NoteRow] = []
        func add(_ id: String, _ content: NoteContent, updated: String, session: NoteSession?) {
            guard
                words.isEmpty
                    || ([content.title, content.body] + content.tags).contains(where: {
                        $0.localizedStandardContains(words)
                    })
            else { return }
            let day = SavedRow.day(updated, now: now, locale: locale, timeZone: timeZone)
            let needsAttention = session.map { $0.conflict != nil || $0.problem != nil } ?? false
            rows.append(
                NoteRow(
                    id: id, title: content.title.trimmed.isEmpty ? untitled : content.title.trimmed,
                    excerpt: excerpt(content.body), day: day, tags: content.tags.joined(separator: " · "),
                    needsAttention: needsAttention))
        }
        let known = Set(notes.map(\.id))
        for session in sessions where !session.isScratchpad && !session.isGone && !known.contains(session.noteID ?? "")
        {
            guard !session.content.isBlank else { continue }
            add(session.key, session.content, updated: "", session: session)
        }
        for note in notes {
            let session = sessions.first { $0.noteID == note.id }
            add(note.id, session?.content ?? NoteContent(note), updated: note.updated, session: session)
        }
        return rows
    }

    static func excerpt(_ body: String) -> String {
        var found = ""
        for line in body.replacing(/(?s)<!--.*?-->/, with: "").split(whereSeparator: \.isNewline).prefix(40) {
            var line = line.trimmingCharacters(in: .whitespaces)
            if line.hasPrefix("```") { continue }
            line = line.replacing(/^(#{1,6}|>|[-*+]|\d+[.)])\s+/, with: "")
            line = line.replacing(/^\[[ xX]\]\s+/, with: "")
            line = line.replacing(/!?\[([^\]]*)\]\([^)]*\)/) { String($0.1) }
            line = line.replacing(/\*\*|__|~~|`/, with: "")
            guard !line.isEmpty else { continue }
            found += (found.isEmpty ? "" : " ") + line
            if found.count >= 160 { break }
        }
        return String(found.prefix(160))
    }

    /// A title for a note made from a passage: its first line with words, without Markdown's signs (ADR 0138).
    static func title(of passage: String) -> String {
        let line =
            passage.split(whereSeparator: \.isNewline).lazy.map { excerpt(String($0)) }.first { !$0.isEmpty } ?? ""
        guard line.count > 80 else { return line }
        let start = line.prefix(80)
        return String(start[..<(start.lastIndex(of: " ") ?? start.endIndex)]) + "…"
    }

    /// Tags as the user types them, between commas.
    static func tags(_ text: String) -> [String] {
        var seen: Set<String> = []
        return text.split(separator: ",").map { String($0).trimmed }.filter {
            !$0.isEmpty && seen.insert($0.lowercased()).inserted
        }
    }
}
