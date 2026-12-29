import Foundation

/// A block to insert, from the `/` menu and the Add menu (ADR 0187), as Pressroom's slash menu had them.
public struct SlashCommand: Identifiable, Hashable, Sendable {
    public let name: String
    /// The Markdown it makes, shown beside its name.
    public let detail: String
    public let symbol: String
    let keywords: String
    /// What replaces the `/query`; `|` marks where the cursor goes.
    let text: String
    public var id: String { name }
    /// The level of a heading, whose symbol is "H1" and so on.
    var headingLevel: Int? { detail.allSatisfy { $0 == "#" } ? detail.count : nil }

    public static let all: [SlashCommand] = [
        .init(name: "Heading 1", detail: "#", symbol: "textformat.size.larger", keywords: "h1 title", text: "# |"),
        .init(name: "Heading 2", detail: "##", symbol: "textformat.size", keywords: "h2 section", text: "## |"),
        .init(name: "Heading 3", detail: "###", symbol: "textformat.size.smaller", keywords: "h3 subsection", text: "### |"),
        .init(name: "Bulleted list", detail: "-", symbol: "list.bullet", keywords: "ul unordered list bullet", text: "- |"),
        .init(name: "Numbered list", detail: "1.", symbol: "list.number", keywords: "ol ordered list", text: "1. |"),
        .init(name: "To-do list", detail: "[ ]", symbol: "checklist", keywords: "task checkbox todo", text: "- [ ] |"),
        .init(name: "Quote", detail: ">", symbol: "text.quote", keywords: "blockquote", text: "> |"),
        .init(name: "Code block", detail: "```", symbol: "curlybraces", keywords: "fence pre", text: "```\n|\n```"),
        .init(name: "Divider", detail: "---", symbol: "minus", keywords: "rule hr line", text: "---\n|"),
        .init(name: "Link", detail: "[ ]( )", symbol: "link", keywords: "url anchor", text: "[|](url)"),
        .init(
            name: "Table", detail: "| |", symbol: "tablecells", keywords: "grid columns",
            text: "| Column | Column |\n| --- | --- |\n| | |"),
    ]

    /// A picture, from the device (ADR 0189). It inserts no text: the host runs it, through the controller's
    /// `onSlashAction`, and only an editor whose host offers it lists it.
    public static let picture = SlashCommand(
        name: "Picture…", detail: "image", symbol: "photo", keywords: "image picture photo media upload", text: "")

    /// A file to download, such as a PDF, as a link (ADR 0243). The host runs it, as it does a picture.
    public static let file = SlashCommand(
        name: "File…", detail: "PDF, ZIP", symbol: "paperclip", keywords: "attachment download document pdf csv zip text",
        text: "")

    /// A saved item of the Library, as a link or a quote (ADR 0228). The host runs it, as it does a picture.
    public static let savedItem = SlashCommand(
        name: "Saved item…", detail: "link, quote", symbol: "bookmark", keywords: "library reference cite link quote", text: "")

    /// It is run by the host rather than inserted.
    public var isAction: Bool { text.isEmpty }

    /// The commands whose name, or one of whose words, starts with what was typed after the slash; `extra` are the
    /// host's, after the blocks.
    public static func matching(_ query: String, extra: [SlashCommand] = []) -> [SlashCommand] {
        let q = query.lowercased().trimmingCharacters(in: .whitespaces)
        guard !q.isEmpty else { return all + extra }
        return (all + extra).filter { c in
            c.name.lowercased().hasPrefix(q)
                || "\(c.name) \(c.keywords)".lowercased().split(separator: " ").contains { $0.hasPrefix(q) }
        }
    }

    /// The `/query` at the cursor: a slash with only spaces before it on its line, outside code, and the cursor after it
    /// on the same line. Nil when there is none, or text is selected.
    public static func query(in text: String, selection: NSRange) -> (range: NSRange, query: String)? {
        let ns = text as NSString
        guard selection.length == 0, selection.location <= ns.length else { return nil }
        let line = ns.lineRange(for: NSRange(location: selection.location, length: 0))
        let before = ns.substring(with: NSRange(location: line.location, length: selection.location - line.location))
        let lead = before.prefix { $0 == " " || $0 == "\t" }
        let rest = before.dropFirst(lead.count)
        guard rest.hasPrefix("/"), !rest.contains("\n") else { return nil }
        // A second slash, or a long run, is a path being typed, not a command.
        let query = String(rest.dropFirst())
        guard !query.contains("/"), query.count <= 24 else { return nil }
        let start = line.location + (String(lead) as NSString).length
        let inCode = MarkdownSyntax.blocks(MarkdownSyntax.fences(in: text), length: ns.length).contains {
            start >= $0.location && start <= NSMaxRange($0)
        }
        guard !inCode else { return nil }
        return (NSRange(location: start, length: selection.location - start), query)
    }

    /// The edit that puts the command in `range`'s place, with the cursor where its `|` was.
    func edit(replacing range: NSRange) -> TextEdit {
        let mark = (text as NSString).range(of: "|")
        let insert = text.replacingOccurrences(of: "|", with: "")
        let at = mark.location == NSNotFound ? (insert as NSString).length : mark.location
        return TextEdit(range: range, text: insert, selection: NSRange(location: range.location + at, length: 0))
    }

    /// The edit that inserts the command at the cursor from a menu: in place of an empty line, else on a line of its
    /// own after the cursor's.
    func edit(in text: String, selection: NSRange) -> TextEdit {
        let ns = text as NSString
        let at = min(selection.location, ns.length)
        let line = ns.lineRange(for: NSRange(location: at, length: 0))
        let content = ns.substring(with: line).trimmingCharacters(in: .whitespacesAndNewlines)
        if content.isEmpty {
            var whole = line
            if whole.length > 0, ns.character(at: NSMaxRange(whole) - 1) == 0x0A { whole.length -= 1 }
            return edit(replacing: whole)
        }
        var end = NSMaxRange(line)
        let endsWithBreak = end > 0 && ns.character(at: end - 1) == 0x0A
        if endsWithBreak { end -= 1 }
        let base = edit(replacing: NSRange(location: end, length: 0))
        return TextEdit(
            range: base.range, text: "\n" + base.text,
            selection: NSRange(location: base.selection.location + 1, length: 0))
    }
}
