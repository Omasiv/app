/// What the app says is new in each version (ADR 0272). It is written for the app, by hand: the release notes on GitHub and
/// the website are longer, and separate.
enum WhatsNew {
    /// One thing the user can do now.
    struct Feature: Equatable {
        /// An SF Symbol.
        let symbol: String
        /// Four words at most, what to look for in the app.
        let title: String
        /// One plain sentence.
        let detail: String
    }

    struct Entry: Equatable, Identifiable {
        /// The full version, as its tag has it: 0.1.0-beta.3.
        let version: String
        /// One to five.
        let features: [Feature]

        var id: String { version }
    }

    /// The versions with something to show, newest first. A version that only fixes things needs none.
    static let entries = [
        Entry(
            version: "0.1.0-beta.6",
            features: [
                Feature(
                    symbol: "checkmark.icloud", title: "Read once, everywhere",
                    detail: "With iCloud sync on, a post you read on one device is read on your others."),
                Feature(
                    symbol: "square.grid.2x2", title: "Widgets",
                    detail: "Add your Scratchpad, latest drafts or new posts to the Home Screen or the Mac's desktop."),
                Feature(
                    symbol: "text.magnifyingglass", title: "Find and replace",
                    detail: "Press ⌘F in a post or note, or choose Find from the ⋯ menu on iPhone and iPad."),
                Feature(
                    symbol: "sparkle.magnifyingglass", title: "Shortcuts and Spotlight",
                    detail: "Add to your Scratchpad from Siri or Shortcuts, and find your notes and posts in Spotlight."),
                Feature(
                    symbol: "photo.on.rectangle", title: "Link card or pictures",
                    detail: "Choose which one a Bluesky post gets, right in the publish sheet."),
            ]),
        Entry(
            version: "0.1.0-beta.5",
            features: [
                Feature(
                    symbol: "chevron.down", title: "Read the next post",
                    detail: "Tap Next at the end of a post, or use the arrows at the top, without going back to the list."),
                Feature(
                    symbol: "heart", title: "Like from the list",
                    detail: "Posts from people you follow have their picture, and buttons to like and reply, in the list."),
                Feature(
                    symbol: "photo", title: "Pictures in replies",
                    detail: "See the pictures people reply with, and add up to four to your own reply."),
            ]),
        Entry(
            version: "0.1.0-beta.3",
            features: [
                Feature(
                    symbol: "paintpalette", title: "Your own accent",
                    detail: "Pick any colour for buttons and highlights, under Appearance in the settings."),
                Feature(
                    symbol: "bubble.left.and.text.bubble.right", title: "Send feedback",
                    detail: "Report a problem or ask for something, from About in the settings."),
                Feature(
                    symbol: "at", title: "Bluesky on iPhone",
                    detail: "Accounts with a handle on their own domain are now found on iPhone and iPad."),
            ])
    ]
}
