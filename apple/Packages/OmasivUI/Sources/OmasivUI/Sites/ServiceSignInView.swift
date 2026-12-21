import OmasivKit
import OmasivSync
import SwiftUI

/// Signs in to Bluesky or to a fediverse server on its own page (ADR 0129). Closing that page comes back here with the text
/// still in the field.
struct ServiceSignInView: View {
    let service: Service
    let onSaved: () -> Void
    @State private var signIn: ServiceSignIn
    @State private var text: String
    @State private var code = ""
    @Environment(\.openURL) private var openURL

    init(model: AppModel, service: Service, again: SyncedServiceAccount?, onSaved: @escaping () -> Void) {
        self.service = service
        self.onSaved = onSaved
        let signIn = ServiceSignIn(service: service, model: model, browser: SystemBrowserSignIn(), again: again)
        _signIn = State(initialValue: signIn)
        _text = State(initialValue: signIn.startText)
    }

    private var isBluesky: Bool { service == .bluesky }
    private var isSaving: Bool { signIn.phase == .saving }
    private var isWaiting: Bool { signIn.phase == .waiting || isSaving }
    /// Whether the server shows a code, also while the code is being checked.
    private var takesCode: Bool { signIn.codePage != nil }

    var body: some View {
        Form {
            if takesCode { codeEntry } else { accountEntry }
            if isWaiting {
                Section {
                    HStack(spacing: 8) {
                        ProgressView().controlSize(.small)
                        Text(isSaving ? "Saving the account" : "Waiting for the sign-in").foregroundStyle(Palette.muted)
                        Spacer()
                        if !isSaving {
                            Button("Cancel") { signIn.cancel() }
                                .pillStyle()
                        }
                    }
                }
                .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .formSheet(
            title: signIn.again == nil ? "Add \(service.title)" : "Sign in again",
            state: FormSheetState(
                hasInput: isWaiting || takesCode || text != signIn.startText, isSaving: isSaving),
            height: .half, action: action
        )
        .onChange(of: signIn.phase) { _, phase in
            switch phase {
            case .done: onSaved()
            case .code: if let page = signIn.codePage { openURL(page) }
            default: break
            }
        }
        .onDisappear { signIn.cancel() }
    }

    private var action: FormSheetAction {
        if takesCode {
            return FormSheetAction(title: "Finish", isEnabled: !isWaiting && !code.trimmed.isEmpty) {
                signIn.submit(code: code)
            }
        }
        return FormSheetAction(title: "Sign in", isEnabled: !isWaiting && !text.trimmed.isEmpty) { signIn.start(text) }
    }

    private var accountEntry: some View {
        Section {
            LabeledContent {
                TextField(
                    isBluesky ? "Handle" : "Server", text: $text,
                    prompt: Text(isBluesky ? "alice.bsky.social" : "mastodon.social").foregroundStyle(.secondary)
                )
                .labelsHidden()
                .plainEntry(url: true)
                .disabled(isWaiting)
                .onSubmit { if !text.trimmed.isEmpty { signIn.start(text) } }
            } label: {
                // A handle is written after an "@", which reads apart from what is typed.
                if isBluesky {
                    Text(verbatim: "@").foregroundStyle(Palette.muted).accessibilityLabel("Handle")
                } else {
                    Text("Server")
                }
            }
            failure
        } footer: {
            Text(
                isBluesky
                    ? "You approve the sign-in on your account's own page. It is kept on this device only, and lasts two weeks."
                    : "You approve the sign-in on the server's own page.")
        }
        .listRowBackground(Palette.sunk)
    }

    private var codeEntry: some View {
        Section {
            if let page = signIn.codePage {
                Link(destination: page) { Text("Open the sign-in page").foregroundStyle(Palette.accent) }
            }
            LabeledContent("Code") {
                TextField("Code", text: $code, prompt: Text("Required").foregroundStyle(.secondary))
                    .labelsHidden()
                    .plainEntry()
                    .disabled(isWaiting)
            }
            failure
        } footer: {
            Text(
                "This server shows a code after you approve. Copy it and paste it here. In the browser, sign in to the account you want first."
            )
        }
        .listRowBackground(Palette.sunk)
    }

    @ViewBuilder
    private var failure: some View {
        if let problem = signIn.codeProblem {
            Text(problem).foregroundStyle(Palette.red)
        } else if case .failed(let problem) = signIn.phase {
            Text(problem).foregroundStyle(Palette.red)
        }
    }
}
