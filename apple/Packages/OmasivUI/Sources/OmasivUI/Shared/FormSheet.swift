import SwiftUI

// How a form that adds or edits something opens over its page (ADR 0130): a centred dialog on the Mac and the iPad, and a
// bottom sheet on the iPhone and the Duo.

/// What has happened in a form, and so how it may be closed.
struct FormSheetState: Equatable {
    /// The user has typed or chosen something that closing would lose.
    var hasInput = false
    /// The form is being saved, and it is too late to stop.
    var isSaving = false

    var canCancel: Bool { !isSaving }
    /// A swipe is easy to make by accident, so it closes only a form with nothing to lose.
    var canSwipeAway: Bool { !isSaving && !hasInput }
}

/// The height a bottom sheet opens at. The Mac sizes the dialog to its form.
enum FormSheetHeight {
    /// Half the screen. The user can drag it up.
    case half
    case full
}

/// A form's main action. While it runs, a spinner takes its place.
struct FormSheetAction {
    let title: String
    var isEnabled = true
    var isRunning = false
    /// Text of several lines needs Return for itself.
    var shortcut = KeyboardShortcut.defaultAction
    let run: () -> Void
}

extension View {
    /// Gives a form shown in a `.sheet` its title, Cancel and main action.
    /// - Parameter onClose: what the close button does, in place of closing the sheet.
    func formSheet(
        title: String, state: FormSheetState = FormSheetState(), height: FormSheetHeight = .full,
        closeTitle: String = "Cancel", onClose: (() -> Void)? = nil, action: FormSheetAction? = nil
    ) -> some View {
        modifier(
            FormSheetChrome(
                title: title, state: state, height: height, closeTitle: closeTitle, onClose: onClose, action: action))
    }
}

extension EnvironmentValues {
    /// Whether the view is in a sheet or a dialog, whose background is the system's: glass on the iPhone, the iPad and the Duo
    /// (ADR 0275), and the dialog's own grey on the Mac (ADR 0276).
    @Entry var isInSheet = false
}

extension View {
    /// The page's colour behind a page, and nothing in a sheet: a colour there would hide the system's (ADR 0275).
    func pageBackground() -> some View { modifier(PageBackground()) }
}

private struct PageBackground: ViewModifier {
    @Environment(\.isInSheet) private var isInSheet

    func body(content: Content) -> some View {
        content.background { if !isInSheet { Palette.page.ignoresSafeArea() } }
    }
}

#if os(iOS)
    extension View {
        /// The page's colour from top to foot, for an editor that covers the whole screen. It is here, on the root of the
        /// stack, so that content that is padded or shorter than the screen never shows the system's grey behind its bar.
        func sheetPage() -> some View {
            environment(\.isInSheet, false)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .background(Palette.page.ignoresSafeArea())
                .toolbarBackground(Palette.page, for: .navigationBar)
        }
    }
#endif

private struct FormSheetChrome: ViewModifier {
    let title: String
    let state: FormSheetState
    let height: FormSheetHeight
    let closeTitle: String
    let onClose: (() -> Void)?
    let action: FormSheetAction?
    @Environment(\.dismiss) private var dismiss

    func body(content: Content) -> some View {
        sheet(content)
            .interactiveDismissDisabled(!state.canSwipeAway)
    }

    #if os(macOS)
        private func sheet(_ content: Content) -> some View {
            VStack(spacing: 0) {
                HStack(spacing: 12) {
                    closeButton.pillStyle()
                    Text(title)
                        .font(.headline)
                        .foregroundStyle(Palette.text)
                        .lineLimit(1)
                        .frame(maxWidth: .infinity)
                        .accessibilityAddTraits(.isHeader)
                    mainAction
                }
                .padding(.horizontal, 20)
                .padding(.top, 16)
                .padding(.bottom, 4)
                content.fixedSize(horizontal: false, vertical: true)
            }
            .frame(width: 500)
            .environment(\.isInSheet, true)
        }
    #else
        private func sheet(_ content: Content) -> some View {
            NavigationStack {
                content
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                    .environment(\.isInSheet, true)
                    .navigationTitle(title)
                    .navigationBarTitleDisplayMode(.inline)
                    .toolbar {
                        ToolbarItem(placement: .cancellationAction) { closeButton }
                        ToolbarItem(placement: .confirmationAction) { mainAction }
                    }
            }
            .presentationDetents(height == .half ? [.medium, .large] : [.large])
            .presentationDragIndicator(.visible)
        }
    #endif

    private var closeButton: some View {
        Button(closeTitle) { if let onClose { onClose() } else { dismiss() } }
            .keyboardShortcut(.cancelAction)
            .disabled(!state.canCancel)
    }

    @ViewBuilder
    private var mainAction: some View {
        if let action {
            if action.isRunning {
                ProgressView()
                    .controlSize(.small)
                    .accessibilityLabel("\(action.title), in progress")
            } else {
                button(action)
                    .keyboardShortcut(action.shortcut)
                    .disabled(!action.isEnabled)
            }
        }
    }

    @ViewBuilder
    private func button(_ action: FormSheetAction) -> some View {
        #if os(macOS)
            Button(action: action.run) { FilledPillLabel(title: action.title) }
                .prominentPillStyle()
        #else
            Button(action.title, action: action.run)
        #endif
    }
}
