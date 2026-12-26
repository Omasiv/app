import Foundation

/// A picture's line in a post's text (ADR 0189), as Pressroom wrote it.
enum PostPictures {
    /// Alt text from a file's name, as Pressroom's `altFromName`: no extension, no brackets, words for dashes.
    static func alt(fromName name: String) -> String {
        // A name that is only an extension, such as ".png", has nothing to say.
        let isOnlyExtension = name.hasPrefix(".") && !name.dropFirst().contains(".")
        let bare = isOnlyExtension ? "" : (name as NSString).deletingPathExtension
        let words = bare.replacingOccurrences(of: "[", with: "").replacingOccurrences(of: "]", with: "")
            .replacingOccurrences(of: "-", with: " ").replacingOccurrences(of: "_", with: " ")
        let trimmed = words.trimmingCharacters(in: .whitespaces)
        return trimmed.isEmpty ? "Picture" : trimmed
    }

    /// The Markdown that shows the picture. Brackets would end its alt text early, and a line has no line break.
    static func markdown(_ picture: PictureChoice) -> String {
        let address = picture.url.contains(where: { " ()".contains($0) }) ? "<\(picture.url)>" : picture.url
        let alt = picture.alt.split(whereSeparator: \.isNewline).joined(separator: " ")
            .replacingOccurrences(of: "[", with: "\\[").replacingOccurrences(of: "]", with: "\\]")
        return "![\(alt)](\(address))"
    }
}
