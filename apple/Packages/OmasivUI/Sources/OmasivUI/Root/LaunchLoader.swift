import SwiftUI

/// The whole window while the app starts, on every device (ADR 0247): the mark, the app's name, a bar that sweeps and one
/// line. The mark is the launch screen's, at its size and place, so nothing jumps when this takes over from it.
public struct LaunchLoader: View {
    /// The app's own asset, which the launch screen also names.
    private static let mark = "mark-combined"
    private static let markSize = CGSize(width: 120, height: 102.89)

    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var showsCaption = false

    public init() {}

    public var body: some View {
        Image(Self.mark, bundle: .main)
            .resizable()
            .frame(width: Self.markSize.width, height: Self.markSize.height)
            // Below the mark and not in a stack with it, so that the mark stays in the middle.
            .overlay(alignment: .top) {
                caption
                    .fixedSize()
                    .opacity(showsCaption ? 1 : 0)
                    .offset(y: Self.markSize.height + 24)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Palette.page)
            .ignoresSafeArea()
            .accessibilityElement(children: .ignore)
            .accessibilityLabel("Opening your sites")
            .onAppear {
                withAnimation(reduceMotion ? nil : .easeOut(duration: 0.4)) { showsCaption = true }
            }
    }

    private var caption: some View {
        VStack(spacing: 12) {
            Text("Omasiv").font(.title.weight(.semibold)).foregroundStyle(Palette.text)
            LaunchBar(isStill: reduceMotion)
            Text("Opening your sites…").font(.footnote).foregroundStyle(Palette.muted)
        }
    }
}

/// A thin track with a segment that crosses it again and again. With Reduce Motion it is full and still.
private struct LaunchBar: View {
    let isStill: Bool

    private static let track: CGFloat = 96
    private static let segment: CGFloat = 36
    private static let seconds = 1.1

    var body: some View {
        Capsule()
            .fill(Palette.line)
            .frame(width: Self.track, height: 3)
            .overlay(alignment: .leading) {
                if isStill {
                    Capsule().fill(Palette.accent.opacity(0.5))
                } else {
                    TimelineView(.animation) { context in
                        Capsule().fill(Palette.accent)
                            .frame(width: Self.segment)
                            .offset(x: Self.place(at: context.date))
                    }
                }
            }
            .clipShape(Capsule())
    }

    /// Where the segment starts, from just before the track to just after it, slower at both ends.
    private static func place(at date: Date) -> CGFloat {
        let t = date.timeIntervalSinceReferenceDate.truncatingRemainder(dividingBy: seconds) / seconds
        return -segment + (track + segment) * CGFloat(t * t * (3 - 2 * t))
    }
}
