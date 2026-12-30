import SwiftUI

// The app's button chrome: capsules, in glass where the system has it (ADR 0115). Use these, not `.bordered`, which draws a
// rectangle on the Mac.

extension View {
    /// The pill of an ordinary action. A destructive button gets the danger pill.
    /// - Parameter onGlass: the button is on a glass panel, so its pill is a flat fill: glass is not put on glass.
    func pillStyle(onGlass: Bool = false) -> some View { buttonStyle(PillButtonStyle(isOnGlass: onGlass)) }

    /// The filled pill of a page's main action, or of the selected choice.
    func prominentPillStyle() -> some View {
        prominentActionStyle().buttonBorderShape(.capsule)
    }

    /// A small symbol with no surface, for an action that is on every row of a thread.
    func flatIconStyle() -> some View { buttonStyle(FlatIconButtonStyle()) }

    /// A button alone on a settings row: the pill on the Mac, and the plain list button where rows are touch targets.
    @ViewBuilder
    func rowActionStyle() -> some View {
        #if os(macOS)
            pillStyle()
        #else
            self
        #endif
    }
}

private struct FlatIconButtonStyle: ButtonStyle {
    @Environment(\.isEnabled) private var isEnabled

    func makeBody(configuration: Configuration) -> some View {
        configuration.label
            .font(.footnote.weight(.medium))
            .foregroundStyle(Palette.muted)
            // The symbol starts where the text above it does.
            .frame(minWidth: 32, minHeight: 28, alignment: .leading)
            // A finger needs more room than the row shows (ADR 0218).
            .contentShape(Rectangle().inset(by: -8))
            .opacity(!isEnabled ? 0.5 : configuration.isPressed ? 0.6 : 1)
    }
}

/// A neutral pill, or a red one for a button with the destructive role. The system's `.glass` style is not used, because it
/// fills with the app's accent and makes every action look like the main one.
struct PillButtonStyle: ButtonStyle {
    var isOnGlass = false

    func makeBody(configuration: Configuration) -> some View {
        PillBody(configuration: configuration, isOnGlass: isOnGlass)
    }

    private struct PillBody: View {
        let configuration: Configuration
        let isOnGlass: Bool
        @Environment(\.isEnabled) private var isEnabled
        @Environment(\.controlSize) private var controlSize

        private var isDanger: Bool { configuration.role == .destructive }
        private var isLarge: Bool { controlSize == .large || controlSize == .extraLarge }

        private var padding: (horizontal: CGFloat, vertical: CGFloat) {
            #if os(macOS)
                isLarge ? (16, 7) : (12, 4)
            #else
                isLarge ? (20, 14) : (14, 8)
            #endif
        }

        var body: some View {
            let label = configuration.label
                .foregroundStyle(isDanger ? Palette.red : Palette.text)
                .padding(.horizontal, padding.horizontal)
                .padding(.vertical, padding.vertical)
                .contentShape(Capsule())
            surface(label)
                .opacity(!isEnabled ? 0.5 : configuration.isPressed ? 0.7 : 1)
        }

        @ViewBuilder
        private func surface(_ label: some View) -> some View {
            if #available(anyAppleOS 26, *), !isOnGlass {
                label.glassEffect(
                    isDanger ? .regular.tint(Palette.red.opacity(0.2)).interactive() : .regular.interactive(),
                    in: .capsule)
            } else {
                label.background(isDanger ? Palette.red.opacity(0.12) : Palette.text.opacity(0.08), in: Capsule())
            }
        }
    }
}

/// The control's translucent capsule: Liquid Glass on OS 26 and later, a material before that.
struct GlassCapsule: ViewModifier {
    func body(content: Content) -> some View {
        if #available(anyAppleOS 26, *) {
            content.glassEffect(.regular, in: .capsule)
        } else {
            content.background(.regularMaterial, in: Capsule())
        }
    }
}

/// A floating panel, on the same glass.
struct GlassPanel: ViewModifier {
    private let shape = RoundedRectangle(cornerRadius: 22)

    func body(content: Content) -> some View {
        if #available(anyAppleOS 26, *) {
            content.clipShape(shape).glassEffect(.regular, in: shape)
        } else {
            content.background(.regularMaterial, in: shape).clipShape(shape)
        }
    }
}

/// One choice out of a few, as segments in one glass capsule. The selected segment has a soft highlight, as the site's page
/// tabs do.
struct PillSegments<Value: Hashable & Identifiable>: View {
    let title: String
    let options: [Value]
    let label: (Value) -> String
    @Binding var selection: Value
    /// A symbol for each choice, shown in place of its name; the name stays its accessible label and its tooltip.
    var symbol: ((Value) -> String)? = nil
    @Namespace private var namespace
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    var body: some View {
        HStack(spacing: 0) {
            ForEach(options) { option in
                let isSelected = option == selection
                Button {
                    selection = option
                } label: {
                    choice(option)
                        .fontWeight(.semibold)
                        .foregroundStyle(symbol == nil || isSelected ? Palette.text : Palette.muted)
                        .lineLimit(1)
                        // Four choices are tight on a small phone, and five more so.
                        .minimumScaleFactor(0.75)
                        .padding(.horizontal, symbol == nil ? (options.count > 4 ? 4 : options.count > 3 ? 8 : 14) : 0)
                        .padding(.vertical, symbol == nil ? Self.verticalPadding : 0)
                        // Icons sit in even, fixed segments, as Craft's switcher does, and the rail hugs them.
                        .frame(height: symbol == nil ? nil : Self.symbolSegment.height)
                        .frame(
                            minWidth: symbol == nil ? nil : Self.leastSymbolWidth,
                            idealWidth: symbol == nil ? nil : Self.symbolSegment.width,
                            maxWidth: symbol == nil ? nil : Self.symbolSegment.width)
                        .frame(maxWidth: symbol == nil ? .infinity : nil)
                        .background {
                            if isSelected {
                                Capsule().fill(Palette.text.opacity(0.14)).matchedGeometryEffect(
                                    id: "selected", in: namespace)
                            }
                        }
                        .contentShape(Capsule())
                }
                .buttonStyle(.plain)
            }
        }
        // The same gap on every side, so the selected capsule sits evenly inside the rail, its curve following the rail's.
        .padding(symbol == nil ? 4 : 3)
        .font(symbol == nil ? nil : .system(size: Self.symbolSize, weight: .medium))
        .modifier(GlassCapsule())
        .animation(reduceMotion ? nil : .snappy(duration: 0.25), value: selection)
        // VoiceOver and Voice Control get the system's own segmented picker.
        .accessibilityRepresentation {
            Picker(title, selection: $selection) {
                ForEach(options) { Text(label($0)).tag($0) }
            }
            .pickerStyle(.segmented)
        }
    }

    @ViewBuilder
    private func choice(_ option: Value) -> some View {
        if let symbol {
            Image(systemName: symbol(option))
                .accessibilityLabel(label(option))
                .help(label(option))
        } else {
            Text(label(option))
        }
    }

    /// A finger needs 44 points (ADR 0218).
    private static var symbolSegment: CGSize {
        #if os(macOS)
            CGSize(width: 40, height: 24)
        #else
            CGSize(width: 44, height: 44)
        #endif
    }

    /// Five icons are wider than a narrow sidebar, so they give up some width there and never their height.
    private static var leastSymbolWidth: CGFloat {
        #if os(macOS)
            28
        #else
            34
        #endif
    }

    private static var symbolSize: CGFloat {
        #if os(macOS)
            13
        #else
            16
        #endif
    }

    private static var verticalPadding: CGFloat {
        #if os(macOS)
            5
        #else
            10
        #endif
    }
}

extension View {
    /// The label of a filled button, in the colour that reads on the accent. The system would take white, which is too faint on
    /// the dark scheme's pale accent and red.
    func onFill() -> some View { modifier(OnFill()) }
}

private struct OnFill: ViewModifier {
    @Environment(\.isEnabled) private var isEnabled

    func body(content: Content) -> some View {
        content.foregroundStyle(isEnabled ? Palette.accentInk : Palette.muted)
    }
}

/// The words on a filled pill.
struct FilledPillLabel: View {
    let title: String
    var isFullWidth = false

    var body: some View {
        Text(title)
            .fontWeight(.semibold)
            .onFill()
            .frame(maxWidth: isFullWidth ? .infinity : nil)
    }
}

