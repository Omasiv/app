import OmasivKit
import OmasivSync
import SwiftUI

/// The settings forms that add or edit something. They open over their page (ADR 0130); a `SettingsRoute` is a page.
enum SettingsForm: Hashable, Identifiable {
    /// `again` is the account the sign-in is meant to renew.
    case signIn(SignInHost, again: UUID?)
    case token(replacing: UUID?)
    case identity(UUID)
    case addDeployToken(DeployHost)
    case replaceDeployToken(UUID)
    case addService(Service)
    case editService(UUID)
    case testStorage(UUID)
    case repository(AccountRepository, RepositoryPurpose)
    case repositoryConflicts(AccountRepository)

    var id: Self { self }
}

extension View {
    /// Opens a settings form over this page.
    @MainActor
    func settingsFormSheet(model: AppModel, form: Binding<SettingsForm?>) -> some View {
        sheet(item: form) { SettingsFormView(model: model, form: $0) }
    }
}

private struct SettingsFormView: View {
    let model: AppModel
    let form: SettingsForm
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        switch form {
        case .signIn(let host, let again):
            DeviceSignInView(
                model: model, host: host,
                onSignedIn: { got in
                    if let wanted = account(again) { model.noteSignIn(wanted: wanted, got: got) }
                    dismiss()
                }, isSheet: true)
        case .token(let replacing):
            if replacing != nil, account(replacing) == nil {
                removed
            } else {
                TokenSignInView(model: model, replacing: account(replacing), isSheet: true) { _ in dismiss() }
            }
        case .identity(let id):
            if let account = account(id) {
                IdentityForm(model: model, account: account) { dismiss() }
            } else {
                removed
            }
        case .addDeployToken(let host):
            DeployTokenForm(model: model, host: host) { _ in dismiss() }
        case .replaceDeployToken(let id):
            if let token = model.deployTokens.first(where: { $0.id == id }), let host = DeployHost(rawValue: token.host)
            {
                DeployTokenForm(model: model, host: host, replacing: token) { _ in dismiss() }
            } else {
                ContentUnavailableView("This token was removed", systemImage: "paperplane")
                    .frame(minHeight: 200)
                    .formSheet(title: "Removed", height: .half, closeTitle: "Close")
            }
        case .addService(let service):
            ServiceForm(model: model, service: service) { dismiss() }
        case .editService(let id):
            if let account = serviceAccount(id), let service = Service(rawValue: account.service) {
                ServiceForm(model: model, service: service, changing: account) { dismiss() }
            } else {
                removed
            }
        case .repository(let kind, let purpose):
            RepositoryForm(model: model, kind: kind, purpose: purpose) { dismiss() }
        case .repositoryConflicts(let kind):
            RepositoryConflictForm(model: model, kind: kind) { dismiss() }
        case .testStorage(let id):
            if let storage = serviceAccount(id) {
                StorageTestView(model: model, storage: storage)
            } else {
                removed
            }
        }
    }

    /// What the form edits was removed on another device while the form was open.
    private var removed: some View {
        RemovedAccountView()
            .frame(minHeight: 200)
            .formSheet(title: "Removed", height: .half, closeTitle: "Close")
    }

    private func account(_ id: UUID?) -> SyncedAccount? {
        model.accounts.first { $0.id == id }
    }

    private func serviceAccount(_ id: UUID) -> SyncedServiceAccount? {
        model.services.first { $0.id == id }
    }
}
