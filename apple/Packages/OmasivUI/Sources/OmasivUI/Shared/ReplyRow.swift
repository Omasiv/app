import SwiftUI

/// A reply in a discussion: who and when, over its words. An answer to another reply has a line at its side, and is further in
/// for each level.
struct ReplyRow<About: View, Content: View>: View {
    /// 0 for a reply to the post itself.
    let depth: Int
    @ViewBuilder let about: About
    @ViewBuilder let content: Content

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            about.font(.footnote.weight(.semibold)).foregroundStyle(Palette.muted)
            content
        }
        .padding(.leading, depth > 0 ? 12 : 0)
        .overlay(alignment: .leading) {
            if depth > 0 { Palette.line.frame(width: 2) }
        }
        .padding(.leading, CGFloat(max(depth - 1, 0)) * 12)
    }
}
