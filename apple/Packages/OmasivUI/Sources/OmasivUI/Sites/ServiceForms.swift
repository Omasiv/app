import OmasivKit
import OmasivSync
import SwiftUI

/// The form that adds an account, or changes one, for any service.
struct ServiceForm: View {
    let model: AppModel
    let service: Service
    /// Set to change only this account.
    var changing: SyncedServiceAccount?
    let onSaved: () -> Void

    var body: some View {
        switch service {
        case .bluesky, .fediverse:
            ServiceSignInView(model: model, service: service, again: changing, onSaved: onSaved)
        case .storage:
            StorageForm(model: model, changing: changing, onSaved: onSaved)
        case .micropub, .devto:
            PastedSecretForm(model: model, service: service, replacing: changing, onSaved: onSaved)
        }
    }
}

/// Adds a Micropub or a dev.to account with a token or a key the user pastes, or replaces one. The service checks it before it
/// is saved.
private struct PastedSecretForm: View {
    let model: AppModel
    let service: Service
    let replacing: SyncedServiceAccount?
    let onSaved: () -> Void

    @State private var endpoint = ""
    @State private var secret = ""
    @State private var label = ""
    @State private var problem: String?
    @State private var busy = false

    private var isMicropub: Bool { service == .micropub }
    private var word: String { isMicropub ? "token" : "key" }
    private var fieldTitle: String { isMicropub ? "Access token" : "API key" }

    private var canSave: Bool {
        !busy && !secret.trimmed.isEmpty && (!isMicropub || replacing != nil || !endpoint.trimmed.isEmpty)
    }

    var body: some View {
        Form {
            if !isMicropub {
                Section {
                    Link(destination: URL(string: "https://dev.to/settings/extensions")!) {
                        Text("Open dev.to API keys").foregroundStyle(Palette.accent)
                    }
                } header: {
                    Text("Create a key on dev.to")
                }
                .listRowBackground(Palette.sunk)
            }
            Section {
                if isMicropub, replacing == nil {
                    LabeledContent("Endpoint") {
                        TextField(
                            "Endpoint", text: $endpoint,
                            prompt: Text("https://example.com/micropub").foregroundStyle(.secondary)
                        )
                        .labelsHidden()
                        .plainEntry(url: true)
                    }
                }
                LabeledContent(fieldTitle) {
                    SecureField(fieldTitle, text: $secret, prompt: Text("Required").foregroundStyle(.secondary))
                        .labelsHidden()
                        .plainEntry()
                }
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            } header: {
                Text("Paste the \(word)")
            } footer: {
                Text(
                    replacing == nil
                        ? "The \(word) is kept in the keychain. An account that is already here gets the new \(word)."
                        : "The new \(word) must be for the same account. The sites that use it stay as they are.")
            }
            .listRowBackground(Palette.sunk)

            if !isMicropub, replacing == nil {
                Section {
                    LabeledContent("Name") {
                        TextField("Name", text: $label, prompt: Text("For example, Work").foregroundStyle(.secondary))
                            .labelsHidden()
                    }
                } header: {
                    Text("Optional")
                } footer: {
                    Text("Leave the name empty to use the dev.to username.")
                }
                .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .formSheet(
            title: replacing.map { "Replace \($0.label)" } ?? "Add \(service.title)",
            state: FormSheetState(hasInput: ![endpoint, secret, label].allSatisfy(\.isEmpty), isSaving: busy),
            height: .half,
            action: FormSheetAction(
                title: replacing == nil ? "Add" : "Replace", isEnabled: canSave, isRunning: busy
            ) { Task { await save() } })
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            if let replacing {
                try await model.replaceSecret(secret, for: replacing)
            } else if isMicropub {
                try await model.addMicropub(endpoint: endpoint, token: secret)
            } else {
                try await model.addDevto(key: secret, label: label)
            }
            onSaved()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// Adds an object storage, or changes one.
private struct StorageForm: View {
    let model: AppModel
    let changing: SyncedServiceAccount?
    let onSaved: () -> Void

    @State private var provider: StorageProvider
    @State private var label: String
    @State private var endpoint: String
    @State private var region: String
    @State private var accessKey = ""
    @State private var secret = ""
    @State private var problem: String?
    @State private var busy = false

    init(model: AppModel, changing: SyncedServiceAccount?, onSaved: @escaping () -> Void) {
        self.model = model
        self.changing = changing
        self.onSaved = onSaved
        let provider = changing.map { StorageProvider(endpoint: $0.address) } ?? .r2
        _provider = State(initialValue: provider)
        _label = State(initialValue: changing?.label ?? "")
        _endpoint = State(initialValue: changing?.address ?? provider.endpoint)
        _region = State(initialValue: changing?.region ?? provider.region)
    }

    private var canSave: Bool {
        !busy && !label.trimmed.isEmpty && !endpoint.trimmed.isEmpty
            && (changing != nil || (!accessKey.trimmed.isEmpty && !secret.trimmed.isEmpty))
    }

    private var hasInput: Bool {
        let start =
            changing.map { [$0.label, $0.address, $0.region] }
            ?? ["", StorageProvider.r2.endpoint, StorageProvider.r2.region]
        return [label, endpoint, region] != start || !accessKey.isEmpty || !secret.isEmpty
    }

    var body: some View {
        Form {
            Section {
                Picker("Provider", selection: $provider) {
                    ForEach(StorageProvider.allCases) { Text($0.title).tag($0) }
                }
                .onChange(of: provider) { _, new in
                    endpoint = new.endpoint
                    region = new.region
                }
                field("Name", text: $label, prompt: "For example, My R2")
                field("Endpoint", text: $endpoint, prompt: "https://s3.example.com", isAddress: true)
                field("Region", text: $region, prompt: "us-east-1", isAddress: true)
            } footer: {
                if provider == .r2 { Text("Replace <account> in the endpoint with your Cloudflare account ID.") }
            }
            .listRowBackground(Palette.sunk)

            Section {
                let prompt = changing == nil ? "Required" : "Unchanged"
                LabeledContent("Access key") {
                    SecureField("Access key", text: $accessKey, prompt: Text(prompt).foregroundStyle(.secondary))
                        .labelsHidden()
                        .plainEntry()
                }
                LabeledContent("Secret key") {
                    SecureField("Secret key", text: $secret, prompt: Text(prompt).foregroundStyle(.secondary))
                        .labelsHidden()
                        .plainEntry()
                }
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            } header: {
                Text("Keys")
            } footer: {
                Text(
                    changing == nil
                        ? "The keys are kept in the keychain. They are not checked until you test them with a bucket."
                        : "Leave both empty to keep the saved keys.")
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .formSheet(
            title: changing.map { "Edit \($0.label)" } ?? "Add storage",
            state: FormSheetState(hasInput: hasInput, isSaving: busy),
            action: FormSheetAction(
                title: changing == nil ? "Add" : "Save", isEnabled: canSave, isRunning: busy
            ) { Task { await save() } })
    }

    private func field(
        _ title: String, text: Binding<String>, prompt: String, isAddress: Bool = false
    ) -> some View {
        LabeledContent(title) {
            let field = TextField(title, text: text, prompt: Text(prompt).foregroundStyle(.secondary)).labelsHidden()
            if isAddress { field.plainEntry(url: true) } else { field }
        }
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            if let changing {
                try await model.updateStorage(
                    changing, label: label, endpoint: endpoint, region: region, accessKey: accessKey, secret: secret)
            } else {
                try await model.addStorage(
                    label: label, endpoint: endpoint, region: region, accessKey: accessKey, secret: secret)
            }
            onSaved()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// Reads a bucket's first page with a storage's saved keys, and says whether it could.
struct StorageTestView: View {
    let model: AppModel
    let storage: SyncedServiceAccount

    @State private var bucket = ""
    @State private var result: String?
    @State private var problem: String?
    @State private var busy = false

    var body: some View {
        Form {
            Section {
                LabeledContent("Bucket") {
                    TextField("Bucket", text: $bucket, prompt: Text("Required").foregroundStyle(.secondary))
                        .labelsHidden()
                        .plainEntry()
                }
                if let result { Label(result, systemImage: "checkmark.circle").foregroundStyle(Palette.text) }
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            } footer: {
                Text("Reads the first page of the bucket's list. Nothing is written.")
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        // A test saves nothing, so it can be closed while it runs.
        .formSheet(
            title: "Test \(storage.label)", state: FormSheetState(hasInput: !bucket.isEmpty && result == nil),
            height: .half, closeTitle: "Close",
            action: FormSheetAction(title: "Test", isEnabled: !bucket.trimmed.isEmpty, isRunning: busy) {
                Task { await test() }
            })
    }

    private func test() async {
        let name = bucket.trimmed
        busy = true
        (result, problem) = (nil, nil)
        defer { busy = false }
        do {
            try await model.testStorage(storage, bucket: name)
            result = "The keys can read \(name)."
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
