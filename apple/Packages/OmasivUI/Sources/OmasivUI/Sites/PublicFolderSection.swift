import OmasivKit
import SwiftUI

/// The General page's public folder (ADR 0211): the folder the site serves from its root, picked from its top-level
/// folders. Media, the Standard.site well-known file and the image check all use it. Choosing the guessed folder
/// follows the guess, so omasiv.yml loses its public key.
struct PublicFolderSection: View {
    let model: AppModel
    let site: Site

    @State private var settings: PublicSettings?
    @State private var folder = ""
    @State private var waiting: Draft?
    @State private var busy = false
    @State private var problem: String?

    private static let root = "."

    /// What omasiv.yml sets now: "" when the folder is guessed.
    private var opened: String { settings.map { $0.inferred ? "" : $0.folder } ?? "" }
    /// What saving writes: "" when the choice is the guess.
    private var chosen: String { folder == settings?.guess ? "" : folder }
    private var isChanged: Bool { settings != nil && chosen != opened }

    var body: some View {
        Section {
            if let settings {
                Picker("Public folder", selection: $folder) {
                    ForEach(Self.choices(settings), id: \.self) { f in
                        Text(Self.label(f, guess: settings.guess)).tag(f)
                    }
                }
                .pickerStyle(.menu)
                .disabled(busy || waiting != nil)
                if isChanged {
                    Button(busy ? "Publishing…" : "Publish Public Folder") { Task { await save() } }
                        .rowActionStyle()
                        .disabled(busy)
                }
            } else if problem == nil {
                ProgressView().frame(maxWidth: .infinity)
            }
            if let waiting {
                WaitingDraftRow(
                    what: "the public folder", busy: busy, onPublish: { Task { await publish(waiting) } },
                    onDiscard: { Task { await discard() } })
            }
            if let problem {
                Text(problem).foregroundStyle(Palette.red)
            }
        } header: {
            Text("Public folder")
        } footer: {
            Text(
                "The folder the site serves from its root, like static or public. Media, the Standard.site file and the image check look for files there. Published to the site's omasiv.yml."
            )
        }
        .task(id: site.id) { await load() }
    }

    /// The root, then each top-level folder; the current one is kept even when it is deeper.
    nonisolated static func choices(_ s: PublicSettings) -> [String] {
        var out = [root] + s.folders
        if !out.contains(s.folder) { out.append(s.folder) }
        return out
    }

    nonisolated static func label(_ f: String, guess: String) -> String {
        let name = f == root ? "Site root" : f
        return f == guess ? "\(name) (guessed)" : name
    }

    private func load() async {
        do {
            let s = try await model.client.publicSettings(site)
            settings = s
            folder = s.folder
            waiting = await SiteFiles.waiting(model, site, draft: SiteClient.generalDraft)
            problem = nil
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func save() async {
        let opened = opened, chosen = chosen
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await SiteFiles.saveAndPublish(
                model, site, draft: SiteClient.generalDraft, message: "Change the public folder"
            ) { author in
                try await model.client.savePublicSettings(site, opened: opened, folder: chosen, author: author)
            }
            await load()
        } catch let error as OmasivError where error.code == "stale" {
            await load()
            problem = "The site's public folder changed since it was opened. It has been read again."
        } catch {
            problem = AppModel.describe(error)
            waiting = await SiteFiles.waiting(model, site, draft: SiteClient.generalDraft)
        }
    }

    private func publish(_ draft: Draft) async {
        busy = true
        defer { busy = false }
        do {
            try await model.client.publish(
                site, draft: draft.name, message: "Change the public folder", expectTip: draft.tip,
                author: SitePostView.author(of: site, in: model))
            await load()
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func discard() async {
        busy = true
        defer { busy = false }
        do {
            try await model.client.discardDraft(site, draft: SiteClient.generalDraft)
            await load()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
