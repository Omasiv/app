import SwiftUI

/// Writes to the makers of Omasiv (ADR 0272). It fills in an email or an issue, which the user sends there: the app sends
/// nothing. The text stays until the sheet is closed.
struct FeedbackSheet: View {
    private let details = FeedbackDetails.current
    @State private var message = ""
    /// What went wrong with the last button.
    @State private var problem: String?
    /// It was handed to the email app or the browser, so closing loses nothing.
    @State private var isHandedOver = false
    @Environment(\.openURL) private var openURL
    @FocusState private var isWriting: Bool

    private var isEmpty: Bool { message.trimmed.isEmpty }

    var body: some View {
        Form {
            Section("Your message") {
                TextField(
                    "Message", text: $message,
                    prompt: Text("What happened, or what would you like?").foregroundStyle(.secondary), axis: .vertical
                )
                .labelsHidden()
                .lineLimit(5...12)
                .focused($isWriting)
            }
            .listRowBackground(Palette.sunk)
            Section {
                ForEach(details.rows, id: \.name) { LabeledContent($0.name, value: $0.value) }
            } header: {
                Text("Goes with it")
            } footer: {
                Text("Nothing else is added. You see the whole text before you send it.")
            }
            .listRowBackground(Palette.sunk)
            Section {
                WrappingButtons {
                    Button("Email") { open(details.email(message), or: "No email app could be opened.") }
                    Button("GitHub Issue") { openIssue() }
                    Button("Copy Text") {
                        copyToPasteboard(details.text(with: message))
                        isHandedOver = true
                    }
                }
                .pillStyle()
                .disabled(isEmpty)
                if let problem { StatusNote(text: problem, isProblem: true) }
            } footer: {
                Text("An issue is public, and needs a GitHub account. An email goes to \(FeedbackDetails.address).")
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .formSheet(
            title: "Send Feedback", state: FormSheetState(hasInput: !isEmpty && !isHandedOver),
            closeTitle: isHandedOver ? "Done" : "Cancel"
        )
        .onAppear { isWriting = true }
        .onChange(of: message) {
            isHandedOver = false
            problem = nil
        }
    }

    private func openIssue() {
        guard let url = details.issue(message) else {
            problem = "This is too long to fill in an issue. Copy the text, and paste it into a new issue on GitHub."
            return
        }
        open(url, or: "No browser could be opened.")
    }

    private func open(_ url: URL, or failure: String) {
        problem = nil
        openURL(url) { isOpened in
            if isOpened { isHandedOver = true } else { problem = failure + " Copy the text, and send it to \(FeedbackDetails.address)." }
        }
    }
}
