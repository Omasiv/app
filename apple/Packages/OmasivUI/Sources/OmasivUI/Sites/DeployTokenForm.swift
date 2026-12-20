import OmasivKit
import OmasivSync
import SwiftUI

/// Adds a deploy token, or replaces one. The host checks it before it is saved (ADR 0126).
struct DeployTokenForm: View {
    let model: AppModel
    let host: DeployHost
    /// Set to replace only this token.
    var replacing: SyncedDeployToken?
    let onSaved: (SyncedDeployToken) -> Void

    @State private var token = ""
    @State private var label = ""
    @State private var accountID = ""
    @State private var problem: String?
    @State private var busy = false

    /// The permissions to tick on Cloudflare. The last two are for Workers only.
    private static let permissions = ["Cloudflare Pages", "Workers Scripts", "Workers Builds Configuration"]

    var body: some View {
        Form {
            Section {
                if host == .cloudflarePages {
                    ForEach(Self.permissions, id: \.self) { name in
                        LabeledContent("Account · \(name)") {
                            Text(name == Self.permissions[0] ? "Read" : "Read, for Workers")
                                .foregroundStyle(Palette.muted)
                        }
                    }
                }
                Link(destination: host.tokenPage) {
                    Text("Open \(host.title) API tokens").foregroundStyle(Palette.accent)
                }
            } header: {
                Text("Create a token on \(host.title)")
            } footer: {
                if host == .cloudflarePages { Text("Give the token these permissions.") }
            }
            .listRowBackground(Palette.sunk)

            Section {
                LabeledContent("Token") {
                    SecureField("Token", text: $token, prompt: Text("Required").foregroundStyle(.secondary))
                        .labelsHidden()
                        .plainEntry()
                }
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            } header: {
                Text("Paste the token")
            } footer: {
                Text(
                    replacing == nil
                        ? "The token is kept in the keychain. A token for an account that is already here replaces the old one."
                        : "The new token must be for the same account. The sites that use it stay as they are.")
            }
            .listRowBackground(Palette.sunk)

            if replacing == nil { optional }
        }
        .settingsForm()
        .formSheet(
            title: replacing.map { "Replace \($0.label)" } ?? "Connect \(host.title)",
            state: FormSheetState(hasInput: ![token, label, accountID].allSatisfy(\.isEmpty), isSaving: busy),
            height: replacing == nil ? .full : .half,
            action: FormSheetAction(
                title: replacing == nil ? "Connect" : "Replace", isEnabled: !token.trimmed.isEmpty, isRunning: busy
            ) { Task { await save() } })
    }

    private var optional: some View {
        Section {
            LabeledContent("Name") {
                TextField("Name", text: $label, prompt: Text("For example, Work").foregroundStyle(.secondary))
                    .labelsHidden()
            }
            if host == .cloudflarePages {
                LabeledContent("Account ID") {
                    TextField("Account ID", text: $accountID, prompt: Text("Optional").foregroundStyle(.secondary))
                        .labelsHidden()
                        .plainEntry()
                }
            }
        } header: {
            Text("Optional")
        } footer: {
            Text(
                "Leave the name empty to use the account's name."
                    + (host == .cloudflarePages
                        ? " The account ID is needed only if the token can't list accounts. It is in your dashboard's address."
                        : ""))
        }
        .listRowBackground(Palette.sunk)
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            if let replacing {
                try await model.replaceDeployToken(token, for: replacing)
                onSaved(replacing)
            } else {
                onSaved(try await model.addDeployToken(host, token: token, accountID: accountID, label: label))
            }
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
