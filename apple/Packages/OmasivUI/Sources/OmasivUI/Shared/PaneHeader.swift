import SwiftUI

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// The list's title and buttons, as one item of the bar that is as wide as the list under it (ADR 0149).
struct PaneHeader<Title: View, Status: View, Buttons: View>: View {
    let subtitle: String
    let showsButtons: Bool
    /// Where the text of the rows starts, in the window.
    let textEdge: CGFloat?
    /// Where the list ends, in the window.
    let end: CGFloat?
    /// Used until the place in the bar is known.
    let listWidth: CGFloat
    /// Whether there is a sync or refresh button, in a capsule of its own before the others (ADR 0265).
    let showsStatus: Bool
    @ViewBuilder let title: Title
    @ViewBuilder let status: Status
    @ViewBuilder let buttons: Buttons

    /// The sidebar's button and the window's can be before it, so its start is measured.
    @State private var start: CGFloat?

    var body: some View {
        Group {
            #if os(macOS)
                row
            #else
                BarContent(content: row).frame(height: 44)
            #endif
        }
        .frame(width: Self.width(start: start, end: end, listWidth: listWidth))
        .background { WindowEdgeReader { start = $0 } }
    }

    private var row: some View {
        HStack(spacing: 8) {
            VStack(alignment: .leading, spacing: 0) {
                title
                    .font(Self.titleFont)
                    .foregroundStyle(Palette.text)
                    .accessibilityAddTraits(.isHeader)
                if !subtitle.isEmpty {
                    Text(subtitle).font(.caption).foregroundStyle(Palette.muted)
                }
            }
            .lineLimit(1)
            Spacer(minLength: 0)
            if showsButtons {
                if showsStatus { PageButtons { status } }
                PageButtons { buttons }
            }
        }
        .padding(.leading, Self.leading(start: start, textEdge: textEdge))
        .padding(.trailing, Self.inset + Self.overlap)
    }

    static func width(start: CGFloat?, end: CGFloat?, listWidth: CGFloat) -> CGFloat {
        guard let start, let end else { return max(listWidth - inset, 160) }
        return min(max(end - start + overlap, 160), max(listWidth + overlap, 160))
    }

    /// Nothing when the sidebar's button is already after the rows' text.
    static func leading(start: CGFloat?, textEdge: CGFloat?) -> CGFloat {
        guard let start, let textEdge else { return 0 }
        return max(textEdge - start, 0)
    }

    /// The space between the buttons and the line.
    private static var inset: CGFloat { 10 }
    /// It ends a little after the line, so that the open item's buttons start clear of it.
    private static var overlap: CGFloat { 8 }

    private static var titleFont: Font {
        #if os(macOS)
            .headline
        #else
            .title3.weight(.bold)
        #endif
    }
}

#if os(iOS)
    /// Shows its content as it is. The iPad's bar makes a button of its own out of an item with a menu in it, and shows only the
    /// symbol of the menu's label.
    private struct BarContent<Content: View>: UIViewRepresentable {
        let content: Content

        func makeUIView(context: Context) -> Holder { Holder() }
        func updateUIView(_ view: Holder, context: Context) {
            view.show(UIHostingConfiguration { content }.margins(.all, 0))
        }

        final class Holder: UIView {
            private var shown: (any UIView & UIContentView)?

            func show(_ configuration: any UIContentConfiguration) {
                if let shown {
                    shown.configuration = configuration
                    return
                }
                let view = configuration.makeContentView()
                view.frame = bounds
                view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
                view.backgroundColor = .clear
                addSubview(view)
                shown = view
            }
        }
    }
#endif

/// Says where its leading edge is in the window. SwiftUI's global space starts again in a bar's item.
struct WindowEdgeReader {
    let onChange: (CGFloat) -> Void

    @MainActor
    final class Reporter {
        var onChange: (CGFloat) -> Void = { _ in }
        private var last: CGFloat?

        func report(_ x: CGFloat) {
            guard last.map({ abs($0 - x) > 0.5 }) ?? true else { return }
            last = x
            // Not while the views are being laid out.
            DispatchQueue.main.async { self.onChange(x) }
        }
    }
}

#if os(macOS)
    extension WindowEdgeReader: NSViewRepresentable {
        func makeNSView(context: Context) -> Reader { Reader() }
        func updateNSView(_ view: Reader, context: Context) {
            view.reporter.onChange = onChange
            view.measureSoon()
        }

        final class Reader: NSView {
            let reporter = Reporter()
            override func layout() {
                super.layout()
                measure()
            }
            override func viewDidMoveToWindow() {
                super.viewDidMoveToWindow()
                measureSoon()
            }
            override func hitTest(_ point: NSPoint) -> NSView? { nil }
            private func measure() {
                if window != nil { reporter.report(convert(bounds, to: nil).minX) }
            }
            /// Also after the sidebar's animation, which moves the bar's items and not this view in them.
            func measureSoon() {
                measure()
                DispatchQueue.main.asyncAfter(deadline: .now() + 0.4) { [weak self] in self?.measure() }
            }
        }
    }
#else
    extension WindowEdgeReader: UIViewRepresentable {
        func makeUIView(context: Context) -> Reader {
            let view = Reader()
            view.isUserInteractionEnabled = false
            return view
        }
        func updateUIView(_ view: Reader, context: Context) {
            view.reporter.onChange = onChange
            view.measureSoon()
        }

        final class Reader: UIView {
            let reporter = Reporter()
            override func layoutSubviews() {
                super.layoutSubviews()
                measure()
            }
            override func didMoveToWindow() {
                super.didMoveToWindow()
                measureSoon()
            }
            private func measure() {
                if window != nil { reporter.report(convert(bounds, to: nil).minX) }
            }
            /// Also after the sidebar's animation, which moves the bar's items and not this view in them.
            func measureSoon() {
                measure()
                DispatchQueue.main.asyncAfter(deadline: .now() + 0.4) { [weak self] in self?.measure() }
            }
        }
    }
#endif
