import SwiftUI

// Leaving a page with unsaved edits asks first (ADR 0213), as Pressroom does: "Discard your changes?", with Keep Editing
// and Discard. The page says when it has edits; the sidebar (SitesHome) and, on the phone, the back button ask.

/// The question asked before leaving a page with unsaved edits.
enum LeaveGuardText {
    static let title = "Discard your changes?"
    static let message = "The changes on this page have not been saved."
}

extension View {
    /// Marks the page as having unsaved edits while `changed` is true, so leaving it asks first. `asksOnBack` false: going
    /// back loses nothing (a page that edits its parent's unsaved form), so only the sidebar asks.
    func leaveGuard(_ model: AppModel, changed: Bool, asksOnBack: Bool = true) -> some View {
        modifier(LeaveGuard(model: model, changed: changed, asksOnBack: asksOnBack))
    }
}

private struct LeaveGuard: ViewModifier {
    let model: AppModel
    let changed: Bool
    let asksOnBack: Bool

    @Environment(\.dismiss) private var dismiss
    @Environment(\.isPresented) private var isPushed
    @State private var asking = false

    func body(content: Content) -> some View {
        content
            .onChange(of: changed, initial: true) { _, now in model.unsavedEdits = now }
            .onAppear { model.unsavedEdits = changed }
            .onDisappear { model.unsavedEdits = false }
            #if os(iOS)
                // A pushed page's back button and back swipe would leave without asking, so while there are edits
                // the page gets its own back button.
                .navigationBarBackButtonHidden(changed && isPushed && asksOnBack)
                .toolbar {
                    if changed && isPushed && asksOnBack {
                        ToolbarItem(placement: .navigation) {
                            Button {
                                asking = true
                            } label: {
                                Label("Back", systemImage: "chevron.backward")
                            }
                        }
                    }
                }
            #endif
            .confirmationDialog(LeaveGuardText.title, isPresented: $asking, titleVisibility: .visible) {
                Button("Discard", role: .destructive) {
                    model.unsavedEdits = false
                    dismiss()
                }
                Button("Keep Editing", role: .cancel) {}
            } message: {
                Text(LeaveGuardText.message)
            }
    }
}
