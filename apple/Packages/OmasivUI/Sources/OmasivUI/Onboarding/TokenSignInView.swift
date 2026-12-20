import OmasivKit
import OmasivSync
import SwiftUI

/// Signs in with a host, a username and a token the user has typed in, or replaces the token of an account. The screen is laid out through the registry
/// (ADR 0105): one column on a phone, a centred form on the larger screens. Cancel goes back without saving.
struct TokenSignInView: View {
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    let model: AppModel
    /// Set to replace only this account's token.
    var replacing: SyncedAccount?
    /// The layout the registry gives this screen for the target and orientation.
    var shape: LayoutShape = .single
    /// Shown as a form sheet, whose bar has Cancel and the main action (ADR 0130).
    var isSheet = false
    var onCancel: () -> Void = {}
    let onSaved: (SyncedAccount) -> Void

    @State private var hostName = ""
    @State private var username = ""
    @State private var token = ""
    @State private var problem: String?
    @State private var busy = false

    private var canSave: Bool {
        !busy && !token.isEmpty && (replacing != nil || (!hostName.isEmpty && !username.isEmpty))
    }

    /// The width of the form column: the full width on a compact screen, a centred column otherwise.
    private var maxWidth: CGFloat? {
        switch shape {
        case .single: sizeClass == .compact ? nil : 440
        case .centred(let width): width
        case .split: 440
        }
    }

    private var explanation: String {
        replacing == nil
            ? "For a git host without a sign-in here. The token is kept in the keychain on this device, never in the site's files."
            : "The account and its sites stay as they are. Create a new token on the host first."
    }

    var body: some View {
        if isSheet { sheet } else { screen }
    }

    private var sheet: some View {
        Form {
            Section {
                if replacing == nil {
                    LabeledContent("Host") {
                        TextField("Host", text: $hostName, prompt: Text("git.example.com").foregroundStyle(.secondary))
                            .labelsHidden()
                            .plainEntry(url: true)
                    }
                    LabeledContent("Username") {
                        TextField("Username", text: $username, prompt: Text("Required").foregroundStyle(.secondary))
                            .labelsHidden()
                            .plainEntry()
                    }
                }
                LabeledContent("Access token") {
                    SecureField("Access token", text: $token, prompt: Text("Required").foregroundStyle(.secondary))
                        .labelsHidden()
                        .plainEntry()
                }
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            } footer: {
                Text(explanation)
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .formSheet(
            title: replacing.map { "Replace the token for \($0.label)" } ?? "Add host with a token",
            state: FormSheetState(hasInput: ![hostName, username, token].allSatisfy(\.isEmpty), isSaving: busy),
            height: .half,
            action: FormSheetAction(title: replacing == nil ? "Add" : "Replace", isEnabled: canSave, isRunning: busy) {
                Task { await save() }
            })
    }

    private var screen: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 24) {
                VStack(alignment: .leading, spacing: 8) {
                    Text(replacing.map { "Replace the token for \($0.label)" } ?? "Use an access token")
                        .font(.title2.weight(.bold))
                        .foregroundStyle(Palette.text)
                    Text(explanation)
                        .font(.body)
                        .foregroundStyle(Palette.muted)
                }
                fields
                if let problem {
                    Text(problem)
                        .font(.callout)
                        .foregroundStyle(Palette.red)
                }
                saveButton
            }
            .frame(maxWidth: maxWidth ?? .infinity, alignment: .leading)
            .padding(.horizontal, 24)
            .padding(.vertical, 24)
            .frame(maxWidth: .infinity, alignment: .center)
        }
        .background(Palette.page.ignoresSafeArea())
        .animation(reduceMotion ? nil : .smooth(duration: 0.35), value: shape)
        .toolbar {
            ToolbarItem(placement: .cancellationAction) {
                Button("Cancel", action: onCancel)
            }
        }
    }

    /// The entries in one rounded group, with hairlines between them.
    private var fields: some View {
        VStack(spacing: 0) {
            if replacing == nil {
                TextField("Host, for example git.example.com", text: $hostName)
                    .plainEntry()
                    .padding(16)
                Divider().overlay(Palette.line).padding(.leading, 16)
                TextField("Username", text: $username)
                    .plainEntry()
                    .padding(16)
                Divider().overlay(Palette.line).padding(.leading, 16)
            }
            SecureField("Access token", text: $token)
                .padding(16)
        }
        .foregroundStyle(Palette.text)
        .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 16, style: .continuous))
    }

    private var saveButton: some View {
        Button {
            Task { await save() }
        } label: {
            FilledPillLabel(title: replacing == nil ? "Save and continue" : "Replace token", isFullWidth: true)
                .font(.headline)
                .padding(.vertical, 6)
        }
        .prominentPillStyle()
        .controlSize(.large)
        .disabled(!canSave)
    }

    private func save() async {
        let host = hostName.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        busy = true
        problem = nil
        defer { busy = false }
        do {
            if let replacing {
                try await model.replaceToken(token, for: replacing)
                return onSaved(replacing)
            }
            let account = try await model.saveCredential(
                GitCredential(
                    provider: "token", username: username.trimmingCharacters(in: .whitespacesAndNewlines), token: token),
                host: host)
            onSaved(account)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

#if DEBUG
    #Preview("Welcome") {
        OnboardingView(model: PreviewSupport.model())
    }
#endif
