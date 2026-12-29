import Foundation
import Testing

@testable import OmasivEditor

/// In these texts "‹" and "›" are the ends of the selection, and "|" is the cursor.
private func read(_ marked: String) -> (String, NSRange) {
    let text = marked as NSString
    let cursor = text.range(of: "|")
    if cursor.location != NSNotFound {
        return (text.replacingCharacters(in: cursor, with: ""), NSRange(location: cursor.location, length: 0))
    }
    let (start, end) = (text.range(of: "‹").location, text.range(of: "›").location)
    return (
        marked.replacingOccurrences(of: "‹", with: "").replacingOccurrences(of: "›", with: ""),
        NSRange(location: start, length: end - start - 1)
    )
}

private func show(_ text: String, _ selection: NSRange) -> String {
    let result = NSMutableString(string: text)
    if selection.length == 0 {
        result.insert("|", at: selection.location)
    } else {
        result.insert("›", at: NSMaxRange(selection))
        result.insert("‹", at: selection.location)
    }
    return result as String
}

private func apply(_ edit: TextEdit?, to text: String) -> String? {
    edit.map { show((text as NSString).replacingCharacters(in: $0.range, with: $0.text), $0.selection) }
}

private func run(_ command: MarkdownCommand, _ marked: String) -> String? {
    let (text, selection) = read(marked)
    return apply(MarkdownEditing.edit(command, in: text, selection: selection), to: text)
}

private func active(_ marked: String) -> Set<MarkdownCommand> {
    let (text, selection) = read(marked)
    return MarkdownEditing.active(in: text, selection: selection)
}

private func enter(_ marked: String) -> String? {
    let (text, selection) = read(marked)
    return apply(MarkdownEditing.newLine(in: text, selection: selection), to: text)
}

@Suite("Formatting commands")
struct MarkdownCommandTests {
    @Test(arguments: [
        ("a ‹word› b", "a **‹word›** b"),
        ("a ‹word ›b", "a **‹word›** b"),
        ("a wo|rd b", "a **wo|rd** b"),
        ("a |", "a **|**"),
        ("a 😀 ‹é› b", "a 😀 **‹é›** b"),
        ("‹one\n\n- two›", "**‹one**\n\n- **two›**"),
        ("**on‹e** two›", "**on‹e two›**"),
        ("*‹x›*", "***‹x›***"),
    ])
    func boldGoesOn(before: String, after: String) {
        #expect(run(.bold, before) == after)
    }

    @Test(arguments: [
        ("a **‹word›** b", "a ‹word› b"),
        ("a ‹**word**› b", "a ‹word› b"),
        ("a **wo|rd** b", "a wo|rd b"),
        ("a **|**", "a |"),
        ("**one** ‹x›", "**one** **‹x›**"),
        ("***x|y***", "*x|y*"),
        ("**‹one**\n**two›**", "‹one\ntwo›"),
    ])
    func boldComesOff(before: String, after: String) {
        #expect(run(.bold, before) == after)
    }

    @Test func linkLeavesCommandKToTheApp() {
        #expect(MarkdownCommand.with(key: "k", isShifted: false) == nil)
        // The Mac gives the capital letter with Shift.
        #expect(MarkdownCommand.with(key: "K", isShifted: true) == .link)
        #expect(MarkdownCommand.with(key: "b", isShifted: false) == .bold)
        #expect(MarkdownCommand.with(key: "b", isShifted: true) == nil)
        #expect(MarkdownCommand.link.signs == "\u{21E7}\u{2318}K")
    }

    @Test func theOtherSignsWorkTheSame() {
        #expect(run(.italic, "‹a›") == "*‹a›*")
        #expect(run(.italic, "***‹a›***") == "**‹a›**")
        #expect(run(.italic, "**|**") == "***|***")
        #expect(run(.strikethrough, "~~‹a›~~") == "‹a›")
        #expect(run(.code, "‹a›") == "`‹a›`")
        #expect(run(.code, "`a|b`") == "a|b")
    }

    @Test func linksAskForWhatIsMissing() {
        #expect(run(.link, "see ‹this›") == "see [this](|)")
        #expect(run(.link, "see |") == "see [|]()")
        #expect(run(.link, "‹https://a.b/c›") == "[|](https://a.b/c)")
        #expect(run(.link, "see [th|is](https://a.b) now") == "see th|is now")
        #expect(run(.link, "‹a\nb›") == nil)
    }

    @Test(arguments: [
        (MarkdownCommand.heading(2), "one tw|o", "## one tw|o"),
        (.heading(2), "# one|", "## one|"),
        (.heading(2), "## one|", "one|"),
        (.heading(1), "- one|", "# one|"),
        (.bulletList, "|", "- |"),
        (.bulletList, "‹a\n\nb›", "- ‹a\n\n- b›"),
        (.bulletList, "- ‹a\n- b›", "‹a\nb›"),
        (.bulletList, "- ‹a\nb›", "- ‹a\n- b›"),
        (.numberedList, "‹a\n  b\n  c\nd›", "1. ‹a\n  1. b\n  2. c\n2. d›"),
        (.numberedList, "- [x] a|", "1. a|"),
        (.taskList, "- a|", "- [ ] a|"),
        (.taskList, "- [x] a|", "a|"),
        (.bulletList, "> a|", "> - a|"),
        (.quote, "‹a\n\nb›", "> ‹a\n> \n> b›"),
        (.quote, "> ‹a\n>\n> b›", "‹a\n\nb›"),
    ])
    func lineCommands(command: MarkdownCommand, before: String, after: String) {
        #expect(run(command, before) == after)
    }

    @Test func codeBlocks() {
        #expect(run(.codeBlock, "|") == "```\n|\n```")
        #expect(run(.codeBlock, "a\n‹b\nc›\nd") == "a\n```\n‹b\nc›\n```\nd")
        #expect(run(.codeBlock, "a\n```\nb|\n```\nd") == "a\nb|\nd")
        #expect(run(.codeBlock, "```\nb|\n```") == "b|")
        #expect(run(.bold, "```\n‹b›\n```") == nil, "code has no formatting")
        #expect(run(.bulletList, "```\nb|\n```") == nil)
    }

    @Test func theButtonsShowWhatIsOn() {
        #expect(active("- a **b|c**") == [.bold, .bulletList])
        #expect(active("## ‹a›") == [.heading(2)])
        #expect(active("> ***a|b***") == [.quote, .bold, .italic])
        #expect(active("[a|](b)") == [.link])
        #expect(active("**a** b|").isEmpty)
        #expect(active("```\n# a|\n```") == [.codeBlock])
        #expect(active("- [ ] a|") == [.taskList])
        #expect(active("|").isEmpty)
    }

    @Test(arguments: [
        ("- a|", "- a\n- |"),
        ("- a|b", "- a\n- |b"),
        ("  9. a|", "  9. a\n  10. |"),
        ("- [x] a|", "- [x] a\n- [ ] |"),
        ("> a|", "> a\n> |"),
        ("> - a|", "> - a\n> - |"),
        ("- a\n- |", "- a\n|"),
        ("- a\n- [ ] |\nb", "- a\n|\nb"),
        ("> |", "|"),
    ])
    func returnGoesOnWithTheList(before: String, after: String) {
        #expect(enter(before) == after)
    }

    @Test(arguments: ["plain|", "# head|", "|- a", "```\n- a|\n```", "- ‹a›", "|"])
    func returnIsPlainElsewhere(text: String) {
        #expect(enter(text) == nil)
    }

    /// Every command at every place, so that none of them reads outside the text.
    @Test func noPlaceIsOutsideTheText() {
        let text = "# é😀 **b**\r\n\n- [ ] `c`\n> [d](e)\n```\nf\n```\n1. "
        let length = (text as NSString).length
        let commands: [MarkdownCommand] = [
            .heading(1), .bold, .italic, .strikethrough, .code, .link, .bulletList, .numberedList, .taskList, .quote,
            .codeBlock,
        ]
        for start in 0...length {
            for end in start...length {
                let selection = NSRange(location: start, length: end - start)
                _ = MarkdownEditing.active(in: text, selection: selection)
                _ = MarkdownEditing.newLine(in: text, selection: selection)
                for command in commands {
                    guard let edit = MarkdownEditing.edit(command, in: text, selection: selection) else { continue }
                    let after = (text as NSString).replacingCharacters(in: edit.range, with: edit.text) as NSString
                    #expect(NSMaxRange(edit.selection) <= after.length, "\(command) \(selection)")
                }
            }
        }
    }
}

@Suite struct BlockTests {
    private func put(_ marked: String) -> String? {
        let (text, selection) = read(marked)
        return apply(MarkdownEditing.block("![](p.png)", in: text, selection: selection), to: text)
    }

    @Test func aLinkGoesInTheLine() {
        func put(_ marked: String) -> String? {
            let (text, selection) = read(marked)
            return apply(MarkdownEditing.inline("[a](b)", in: text, selection: selection), to: text)
        }
        #expect(put("|") == "[a](b)|")
        #expect(put("See | now") == "See [a](b)| now")
        #expect(put("See|.") == "See [a](b)|.")
        #expect(put("(|)") == "([a](b)|)")
        #expect(put("A ‹word› here") == "A word [a](b)| here")
    }

    @Test func aBlockIsAParagraphOfItsOwn() {
        #expect(put("|") == "![](p.png)\n|")
        #expect(put("One|") == "One\n\n![](p.png)\n|")
        #expect(put("One\n|Two") == "One\n\n![](p.png)\n|Two")
        #expect(put("One\n\n|\nTwo") == "One\n\n![](p.png)|\nTwo")
        #expect(put("A ‹word› here") == "A \n\n![](p.png)\n| here")
    }
}

struct KeyboardBarTests {
    @Test func everyCommandIsInTheKeyboardsBarOnce() {
        let bar =
            MarkdownCommand.keyboardButtons + MarkdownCommand.keyboardStyles.flatMap { $0 } + MarkdownCommand.keyboardLists
        #expect(Set(bar) == Set(MarkdownCommand.textKinds + MarkdownCommand.blockKinds))
        #expect(bar.count == Set(bar).count)
    }

    @Test func onlyTheHeadingsOfTheSlashMenuHaveALevel() {
        #expect(SlashCommand.all.compactMap(\.headingLevel) == [1, 2, 3])
        #expect(SlashCommand.picture.headingLevel == nil)
    }

    @Test func theMenusShowWhereTheCursorIs() {
        #expect(MarkdownCommand.headingLevel([.bold, .heading(2)]) == 2)
        #expect(MarkdownCommand.headingLevel([.bold]) == nil)
        #expect(MarkdownCommand.listSymbol([.taskList, .bold]) == MarkdownCommand.taskList.symbol)
        #expect(MarkdownCommand.listSymbol([.quote]) == MarkdownCommand.bulletList.symbol)
    }
}
