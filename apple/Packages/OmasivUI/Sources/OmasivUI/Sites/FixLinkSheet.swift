import OmasivKit
import SwiftUI

/// What a link that needs a look can be changed to (ADR 0231).
enum LinkFix: Hashable, Identifiable {
    /// The post or heading nearest to it, or the address the page moved to.
    case suggested
    case post
    /// The Internet Archive's copy of the page.
    case archived
    case address
    var id: Self { self }

    static func choices(for link: LinkProblem) -> [LinkFix] {
        var all: [LinkFix] = link.fix.isEmpty ? [] : [.suggested]
        if link.kind == "internal" { all.append(.post) } else if link.status != "moved" { all.append(.archived) }
        return all + [.address]
    }

    /// The one chosen at first. The archive is asked only when the person chooses it.
    static func first(for link: LinkProblem) -> LinkFix {
        if !link.fix.isEmpty { return .suggested }
        return link.kind == "internal" ? .post : .address
    }

    func title(for link: LinkProblem) -> String {
        switch self {
        case .suggested:
            link.status == "moved" ? "The new address" : "Closest match: \(link.fixTitle)"
        case .post: "Another post"
        case .archived: "The Internet Archive's copy"
        case .address: "Another address"
        }
    }
}

enum LinkFixText {
    /// What is wrong with a link.
    static func problem(_ link: LinkProblem) -> String {
        switch (link.kind, link.status) {
        case (_, "moved"): "moved to another address"
        case ("external", "broken"): "the page is gone (\(link.detail))"
        case (_, "unreachable"):
            link.detail.allSatisfy(\.isNumber) ? "the site has a problem (\(link.detail))" : "no answer (\(link.detail))"
        default: link.detail.isEmpty ? "it leads nowhere" : link.detail
        }
    }

    /// How far the check of the other sites is.
    static func coverage(_ links: SiteLinks) -> String {
        let all = links.external == 1 ? "1 link" : "\(links.external) links"
        var lines: [String]
        if links.external == 0 {
            lines = []
        } else if links.toCheck.isEmpty {
            lines = ["\(all) checked in the past week."]
        } else if links.toCheck.count == Int(links.external) {
            lines = ["\(all) not checked yet. Checking asks each of those sites for its page."]
        } else {
            lines = ["\(links.toCheck.count) of \(all) to check. The others were checked in the past week."]
        }
        if links.unknown > 0 {
            lines.append(
                links.unknown == 1 ? "1 site wouldn't say whether its page is there."
                    : "\(links.unknown) links couldn't be judged.")
        }
        return lines.joined(separator: " ")
    }

    /// Whether an address can take the link's place.
    static func canUse(_ address: String, for link: LinkProblem) -> Bool {
        let address = address.trimmed
        return !address.isEmpty && address != link.url && !address.contains(where: \.isWhitespace)
    }
}

/// Changes the address of one link, in its post's draft (ADR 0231).
struct FixLinkSheet: View {
    let model: AppModel
    let site: Site
    let links: SiteLinkCheck
    let link: LinkProblem

    @Environment(\.dismiss) private var dismiss
    @State private var choice: LinkFix
    @State private var typed: String
    @State private var archived: String?
    @State private var archiveProblem: String?
    @State private var collections: [OmasivKit.Collection] = []
    @State private var collection: String
    @State private var choices: PostChoices
    @State private var choosing = false
    @State private var post: PostChoice?
    /// The chosen post's address, once read.
    @State private var postAddress: String?
    @State private var problem: String?
    @State private var busy = false
    @State private var isRechecking = false

    init(model: AppModel, site: Site, links: SiteLinkCheck, link: LinkProblem) {
        self.model = model
        self.site = site
        self.links = links
        self.link = link
        _choice = State(initialValue: LinkFix.first(for: link))
        _typed = State(initialValue: link.url)
        _collection = State(initialValue: link.ref.collection)
        _choices = State(initialValue: PostChoices(client: model.client, site: site))
    }

    private var address: String {
        switch choice {
        case .suggested: link.fix
        case .post: postAddress ?? ""
        case .archived: archived ?? ""
        case .address: typed.trimmed
        }
    }

    private var source: PostChoices.Source { .posts(collection: collection) }

    var body: some View {
        Form {
            Group {
                Section {
                    VStack(alignment: .leading, spacing: 4) {
                        Text("\(link.title), line \(link.line)").foregroundStyle(Palette.text)
                        if !link.text.isEmpty { Text("“\(link.text)”").foregroundStyle(Palette.muted) }
                        Text(link.url).foregroundStyle(Palette.text).textSelection(.enabled)
                    }
                    .accessibilityElement(children: .combine)
                } footer: {
                    Text(LinkFixText.problem(link).capitalizedFirst + ".").foregroundStyle(Palette.muted)
                }
                Section("Change It To") {
                    Picker("Change it to", selection: $choice) {
                        ForEach(LinkFix.choices(for: link)) { Text($0.title(for: link)).tag($0) }
                    }
                    .pickerStyle(.inline)
                    .labelsHidden()
                }
                Section { details }
                if link.kind == "external" {
                    Section {
                        WrappingButtons {
                            Button(isRechecking ? "Checking…" : "Check Again") { Task { await recheck() } }
                                .disabled(isRechecking)
                            Button(link.ignored ? "Stop Ignoring" : "Ignore This Link") {
                                links.setIgnored(link.url, !link.ignored)
                                dismiss()
                            }
                        }
                        .pillStyle()
                    }
                }
                if let problem { Section { StatusNote(text: problem, isProblem: true) } }
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 460)
        #endif
        .disabled(busy)
        .formSheet(
            title: "Fix Link", state: FormSheetState(hasInput: typed != link.url || post != nil, isSaving: busy),
            action: FormSheetAction(
                title: "Fix", isEnabled: LinkFixText.canUse(address, for: link), isRunning: busy
            ) { Task { await fix() } })
        .sheet(isPresented: $choosing) {
            ChoicePicker(choices: choices, source: source, taken: [link.ref.path]) { picked in
                post = choices.found[source]?.choices.first { $0.value == picked } ?? PostChoice(value: picked, title: picked)
            }
        }
        .task {
            guard link.kind == "internal" else { return }
            collections = (try? await model.client.collections(site)) ?? []
        }
        .task(id: choice) {
            if choice == .archived, archived == nil { await askArchive() }
        }
        .task(id: post) { await readPostAddress() }
        .onChange(of: collection) { post = nil }
    }

    /// What the choice still needs, and the address it gives.
    @ViewBuilder
    private var details: some View {
        switch choice {
        case .suggested: result(link.fix)
        case .post:
            if collections.count > 1 {
                Picker("Collection", selection: $collection) {
                    ForEach(collections, id: \.name) { Text($0.label.isEmpty ? $0.name : $0.label).tag($0.name) }
                }
            }
            if let post { PickerRow(title: post.title, detail: post.detail, mark: post.mark) }
            Button(post == nil ? "Choose Post…" : "Change…") {
                Task { await choices.load(source) }
                choosing = true
            }
            .pillStyle()
            if let postAddress { result(postAddress) }
        case .archived:
            if let archived {
                result(archived)
            } else if let archiveProblem {
                Text(archiveProblem).foregroundStyle(Palette.muted)
            } else {
                HStack(spacing: 10) {
                    ProgressView().controlSize(.small)
                    Text("Asking the Internet Archive…").foregroundStyle(Palette.muted)
                }
            }
        case .address:
            TextField("Address", text: $typed)
                .autocorrectionDisabled()
                #if os(iOS)
                    .textInputAutocapitalization(.never)
                    .keyboardType(.URL)
                #endif
        }
    }

    private func result(_ address: String) -> some View {
        Text(address).font(.callout).foregroundStyle(Palette.muted).textSelection(.enabled)
    }

    private func readPostAddress() async {
        postAddress = nil
        guard let post else { return }
        problem = nil
        do {
            let found = try await model.client.postAddress(site, collection: collection, path: post.value)
            if !Task.isCancelled { postAddress = found }
        } catch {
            if !Task.isCancelled { problem = AppModel.describe(error) }
        }
    }

    private func askArchive() async {
        archiveProblem = nil
        do {
            let found = try await model.client.archivedCopy(of: link.url)
            if !Task.isCancelled { archived = found }
        } catch let error as OmasivError where error.code == "notFound" {
            archiveProblem = "The Internet Archive has no copy of this page."
        } catch {
            archiveProblem = AppModel.describe(error)
        }
    }

    private func recheck() async {
        isRechecking = true
        problem = nil
        await links.recheck(link.url)
        isRechecking = false
        if let failed = links.problem {
            problem = failed
        } else if links.result(for: link.url)?.status == link.status {
            problem = "Nothing has changed: \(LinkFixText.problem(link))."
        } else {
            dismiss()
        }
    }

    private func fix() async {
        guard !busy else { return }
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.client.fixLink(
                site, link, to: address, author: SitePostView.author(of: site, in: model))
            dismiss()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

extension String {
    /// With its first letter a capital; the rest as it is.
    fileprivate var capitalizedFirst: String { prefix(1).uppercased() + dropFirst() }
}

/// A large picture from Health, as its page in Media shows it (ADR 0231), where it can be converted or replaced.
struct HealthPictureSheet: View {
    let path: String
    let onOpenPost: (String) -> Void

    @State private var media: SiteMedia
    @Environment(\.dismiss) private var dismiss

    init(model: AppModel, site: Site, path: String, onOpenPost: @escaping (String) -> Void) {
        self.path = path
        self.onOpenPost = onOpenPost
        _media = State(initialValue: SiteMedia(model: model, site: site))
    }

    var body: some View {
        VStack(spacing: 0) {
            if let problem = media.problem ?? media.loadProblem {
                StatusNote(text: problem, isProblem: true).padding(20)
            }
            if media.shelf != nil {
                SiteMediaFileView(
                    media: media, id: "repo:\(path)",
                    onOpenPost: {
                        onOpenPost($0)
                        dismiss()
                    }, onClose: nil, onDeleted: { dismiss() })
            } else if media.loadProblem == nil {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .frame(maxHeight: .infinity)
        .background(Palette.page.ignoresSafeArea())
        #if os(macOS)
            .frame(height: 560)
        #endif
        .formSheet(title: "Picture", closeTitle: "Done")
        .task { await media.load() }
    }
}
