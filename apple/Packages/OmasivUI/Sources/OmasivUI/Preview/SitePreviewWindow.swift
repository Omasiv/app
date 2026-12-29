#if os(macOS)
    import OmasivKit
    import SwiftUI

    /// The live preview's window (ADR 0267), beside the main one.
    public struct SitePreviewWindow: View {
        public static let id = "site-preview"

        let model: AppModel
        @State private var width = PreviewWidth.full
        @State private var showsScript = false
        /// Refresh in the View menu reads the page again while this window is in front (ADR 0236).
        @State private var menus = MenuBoard()
        @Environment(\.openURL) private var openURL
        @Environment(\.dismissWindow) private var dismissWindow

        public init(model: AppModel) { self.model = model }

        public var body: some View {
            Group {
                if let preview = model.sitePreview { window(preview) }
            }
            .frame(minWidth: 420, minHeight: 360)
            .background(Palette.page.ignoresSafeArea())
            .tint(Palette.accent)
            .environment(menus)
            .focusedSceneValue(menus)
            .minding(sheets: menus)
        }

        private func window(_ preview: SitePreview) -> some View {
            content(preview)
                .frame(maxWidth: .infinity, maxHeight: .infinity)
                .navigationTitle("Site Preview")
                .navigationSubtitle(preview.post?.site.name ?? "")
                .toolbar { bar(preview) }
                .offers(.page, preview.address == nil ? [:] : [.refresh: { preview.reload() }])
                .onAppear {
                    // The system can bring the window back at a start, before any post is open.
                    if preview.post == nil { dismissWindow(id: Self.id) } else { preview.open() }
                }
                .onDisappear { preview.close() }
                .onReceive(NotificationCenter.default.publisher(for: NSApplication.willTerminateNotification)) { _ in
                    preview.quit()
                }
                // A sync may have brought another version of the site.
                .onChange(of: preview.post.flatMap { model.siteSyncs[$0.site.id]?.syncedAt }) { preview.update() }
        }

        /// Reload in its own capsule, then the width and the browser (ADR 0265). They are dimmed until there is a page, so the
        /// bar keeps still.
        private func bar(_ preview: SitePreview) -> some ToolbarContent {
            PageBar(showsStatus: true, hasMore: false) {
                Button("Reload", systemImage: "arrow.clockwise") { preview.reload() }
                    .help("Read the page again (⌘R)")
                    .disabled(preview.address == nil)
            } tools: {
                ToolbarItem(placement: .primaryAction) {
                    PillSegments(
                        title: "Page width", options: PreviewWidth.allCases, label: \.rawValue, selection: $width,
                        symbol: \.symbol
                    )
                    .disabled(preview.address == nil)
                }
                .withoutSharedGlass()
                ToolbarItem(placement: .primaryAction) {
                    Button("Open in Browser", systemImage: "safari") {
                        if let address = preview.address { openURL(address) }
                    }
                    .help("Open the page in the browser")
                    .disabled(preview.address == nil)
                }
            } more: {
                EmptyView()
            }
        }

        @ViewBuilder
        private func content(_ preview: SitePreview) -> some View {
            switch preview.state {
            case .idle:
                ContentUnavailableView(
                    "No post is open", systemImage: "macwindow",
                    description: Text("Open a post of a site, and its page shows here."))
            case .needsScript:
                ContentUnavailableView {
                    Label("Set up the preview", systemImage: "macwindow")
                } description: {
                    Text(
                        "The App Store version of Omasiv can't start the site's generator itself. macOS can do it with a small script that you save once. You can read it first. Press Save in the panel, and leave the name and the folder as they are."
                    )
                } actions: {
                    Button {
                        chooseScript(preview)
                    } label: {
                        FilledPillLabel(title: "Save Script…")
                    }
                    .prominentPillStyle()
                    Button("Show Script") { showsScript = true }.pillStyle()
                }
                .sheet(isPresented: $showsScript) {
                    if let setup = preview.setup { PreviewScriptSheet(setup: setup) }
                }
            case .asks:
                ContentUnavailableView {
                    Label("Preview \(preview.post?.site.name ?? "this site")?", systemImage: "macwindow")
                } description: {
                    Text(
                        "The preview builds the site on this Mac, with the site's own generator. That runs the code in its repository, which can do what you can on this Mac. Go on only if you trust it."
                    )
                } actions: {
                    Button {
                        preview.allow()
                    } label: {
                        FilledPillLabel(title: "Start Preview")
                    }
                    .prominentPillStyle()
                }
            case .preparing: ProgressView("Preparing the site…")
            case .starting: ProgressView("Starting \((preview.plan?.generator ?? "").capitalized)…")
            case .missing(let needs):
                PreviewNeeds(needs: needs, onInstall: preview.setup == nil ? nil : { preview.install($0) }) { preview.retry() }
            case .installing: ProgressView("Installing the site's packages…")
            case .unavailable:
                ContentUnavailableView(
                    "This site has no preview", systemImage: "macwindow",
                    description: Text("The preview can run Astro, Eleventy, Hugo, Jekyll and Zola sites."))
            case .failed(let why, let log): PreviewFailure(why: why, log: log) { preview.retry() }
            case .ready:
                if let address = preview.address { page(preview, address) }
            }
        }

        /// The system's own panel: `fileExporter` writes the file itself, and can't make it one that runs.
        private func chooseScript(_ preview: SitePreview) {
            guard let script = preview.setup?.script else { return }
            let panel = NSSavePanel()
            panel.directoryURL = script.deletingLastPathComponent()
            panel.nameFieldStringValue = script.lastPathComponent
            panel.message = "Save the script here, under this name. macOS runs it only from this folder."
            guard panel.runModal() == .OK, let url = panel.url else { return }
            preview.saveScript(at: url)
        }

        private func page(_ preview: SitePreview, _ address: URL) -> some View {
            PreviewWeb(address: address, reloads: preview.reloads) { preview.pageWasRead(found: $0) }
                .frame(maxWidth: width.points ?? .infinity)
                .frame(maxWidth: .infinity)
                .background(Palette.sunk)
                .safeAreaInset(edge: .bottom, spacing: 0) { foot(preview, address) }
        }

        /// The page's address and what the preview lacks, where the post has its own state.
        private func foot(_ preview: SitePreview, _ address: URL) -> some View {
            VStack(alignment: .leading, spacing: 2) {
                Text(address.path()).lineLimit(1).truncationMode(.middle)
                ForEach(preview.notes, id: \.self) { Text($0) }
            }
            .font(.footnote)
            .foregroundStyle(Palette.muted)
            .frame(maxWidth: .infinity, alignment: .leading)
            .padding(.horizontal, 20)
            .padding(.vertical, 6)
            .background(Palette.page)
        }
    }

    /// The width the page is shown at.
    enum PreviewWidth: String, CaseIterable, Identifiable {
        case phone = "Phone"
        case tablet = "Tablet"
        case full = "Full width"
        var id: Self { self }

        var points: CGFloat? {
            switch self {
            case .phone: 390
            case .tablet: 820
            case .full: nil
            }
        }

        var symbol: String {
            switch self {
            case .phone: "iphone"
            case .tablet: "ipad"
            case .full: "macwindow"
            }
        }
    }

    /// What the generator needs first, each with the command that gets it. The user runs them in Terminal; the App Store build
    /// can install the site's packages itself, since Terminal can't reach their folder there.
    private struct PreviewNeeds: View {
        let needs: [PreviewNeed]
        let onInstall: ((PreviewNeed) -> Void)?
        let onCheck: () -> Void

        /// The packages are installed by one of the programs.
        private var lacksProgram: Bool { needs.contains { !$0.program.isEmpty } }

        private var advice: String {
            guard onInstall != nil else {
                return "Omasiv installs nothing itself. Run these in Terminal, in this order, then check again."
            }
            return lacksProgram
                ? "Run the commands with a Copy button in Terminal, then check again. After that, Omasiv can install the site's packages."
                : "Install runs this command on this Mac. The packages can bring code of their own, which it may run."
        }

        var body: some View {
            Form {
                Section {
                    ForEach(needs, id: \.name) { need in
                        RowWithActions {
                            VStack(alignment: .leading, spacing: 4) {
                                Text(need.name).fontWeight(.semibold).foregroundStyle(Palette.text)
                                Text(need.command).font(.callout.monospaced()).foregroundStyle(Palette.muted)
                                    .textSelection(.enabled)
                            }
                        } actions: {
                            if let page = URL(string: need.url) { Link("Help", destination: page) }
                            if let onInstall, need.program.isEmpty {
                                Button("Install") { onInstall(need) }.disabled(lacksProgram)
                            } else {
                                Button("Copy") { copyToPasteboard(need.command) }
                            }
                        }
                    }
                } header: {
                    Text("Needed for the preview")
                } footer: {
                    Text(advice).foregroundStyle(Palette.muted)
                }
                .listRowBackground(Palette.sunk)
                Section { Button("Check Again", action: onCheck) }.listRowBackground(Palette.sunk)
            }
            .settingsForm()
        }
    }

    /// The whole script, to read before it is saved.
    struct PreviewScriptSheet: View {
        let setup: any PreviewSetup

        var body: some View {
            VStack(alignment: .leading, spacing: 8) {
                Text("macOS runs this script outside the app's sandbox, only when you preview a site or install its packages.")
                    .font(.footnote)
                    .foregroundStyle(Palette.muted)
                    .fixedSize(horizontal: false, vertical: true)
                LogLines(log: Self.log(of: setup), wrap: true, name: "Script").frame(height: 420)
            }
            .padding(20)
            .formSheet(title: "Preview Script", closeTitle: "Done")
        }

        static func log(of setup: any PreviewSetup) -> DeployLog {
            var lines = setup.text.components(separatedBy: "\n")
            if lines.last?.isEmpty == true { lines.removeLast() }
            return DeployLog(available: true, lines: lines, total: Int64(lines.count))
        }
    }

    /// Why there is no page, with the end of what the generator printed.
    private struct PreviewFailure: View {
        let why: String
        let log: String
        let onRetry: () -> Void

        private var lines: [String] { log.split(whereSeparator: \.isNewline).map(String.init) }

        var body: some View {
            VStack(alignment: .leading, spacing: 12) {
                StatusNote(text: why, isProblem: true)
                WrappingButtons {
                    Button("Try Again", action: onRetry)
                    if !lines.isEmpty {
                        Button("Copy Log") { copyToPasteboard(lines.map(DeployHistory.clean).joined(separator: "\n")) }
                    }
                }
                .pillStyle()
                if lines.isEmpty {
                    Spacer()
                } else {
                    LogLines(log: DeployLog(available: true, lines: lines, total: Int64(lines.count)), wrap: true)
                }
            }
            .padding(16)
        }
    }

    extension ToolbarItem {
        /// For a control with glass of its own.
        @ToolbarContentBuilder @MainActor
        fileprivate func withoutSharedGlass() -> some ToolbarContent {
            if #available(macOS 26, *) { sharedBackgroundVisibility(.hidden) } else { self }
        }
    }
#endif
