import OmasivKit
import SwiftUI

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// The deploy project's recent builds, newest first. A build's log opens beside the list on the Mac and the iPad (ADR
/// 0191), and in a sheet on the phone and a narrow iPad page (ADR 0217, 0218).
struct DeployHistoryView: View {
    let model: AppModel
    let site: Site
    @Environment(\.isBesidePanel) private var isBesidePanel
    @Environment(\.layoutTarget) private var layoutTarget

    @State private var builds: [DeployBuild]?
    @State private var problem: String?
    @State private var busy = false
    @State private var open: String?
    @State private var logs: [String: LogState] = [:]
    /// The page's width.
    @State private var width: CGFloat = 0

    enum LogState { case loading, loaded(DeployLog), failed(String) }

    /// Seconds between reads while a build runs, as Pressroom.
    private static let runningEvery: Duration = .seconds(15)
    private static let checking = "Checking every 15 s while a build runs"

    private var running: Bool { builds?.contains { DeployHistory.state(of: $0) == .building } ?? false }
    private var hostTitle: String { site.deployHost.flatMap(DeployHost.init(rawValue:))?.title ?? "the host" }
    private var selected: DeployBuild? { builds?.first { $0.id == open } }
    /// The Mac and the iPad, where the page is its own; on the phone it is a tab of the site's page.
    private var isSplit: Bool { [.mac, .iPad].contains(layoutTarget) }
    private var isLogBeside: Bool { DeployHistory.isLogBeside(layoutTarget, width: width) }

    var body: some View {
        Group {
            if isSplit {
                pages.pageTitle("Deploys")
            } else {
                // The site's title stays.
                pages.registryLayout(SiteLayoutScreen.deploys, in: SiteLayouts.registry)
            }
        }
        .background(Palette.page.ignoresSafeArea())
        .toolbar {
            if !isBesidePanel, site.deployHost != nil {
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        Task { await load() }
                    } label: {
                        Label("Refresh deploys", systemImage: "arrow.clockwise")
                    }
                    .help("Read the host's builds again")
                    .disabled(busy)
                }
            }
        }
        .refreshable { await load() }
        .offers(.page, site.deployHost != nil && !busy ? [.refresh: { Task { await load() } }] : [:])
        .task(id: site.id) { await load() }
        .answers(.deploys(site.id), in: model)
        .onChange(of: model.healthRefreshes) { Task { await load() } }
        // A build in progress: read again while the page is open, and the open build's log with it.
        .task(id: running) {
            while running, !Task.isCancelled {
                try? await Task.sleep(for: Self.runningEvery)
                guard !Task.isCancelled else { return }
                await load()
                if let selected, DeployHistory.state(of: selected) == .building {
                    await readLog(selected.id, quiet: true)
                }
            }
        }
    }

    /// The list, with the open log beside it where there is room.
    private var pages: some View {
        HStack(spacing: 0) {
            list
            if isLogBeside, let selected {
                Divider().overlay(Palette.line)
                logPane(selected, onClose: { withAnimation(.snappy) { open = nil } })
                    .frame(minWidth: 360, idealWidth: 520)
                    .transition(.move(edge: .trailing).combined(with: .opacity))
            }
        }
        .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { width = $0 }
        .sheet(isPresented: Binding(get: { !isLogBeside && selected != nil }, set: { if !$0, !isLogBeside { open = nil } })) {
            if let selected {
                logPane(selected).formSheet(title: "Build Log", height: .half, closeTitle: "Done")
            }
        }
    }

    private func logPane(_ build: DeployBuild, onClose: (() -> Void)? = nil) -> some View {
        DeployLogPane(
            build: build, hostTitle: hostTitle, log: logs[build.id],
            onLoadAgain: { Task { await readLog(build.id) } }, onClose: onClose)
    }

    /// The project, then the builds, in the site pages' grouped form (ADR 0190).
    private var list: some View {
        Form {
            if site.deployHost == nil {
                Section {
                    Text("This site has no deploy host. Set one in Settings.").foregroundStyle(.secondary)
                }
                .listRowBackground(Palette.sunk)
            } else {
                Section {
                } footer: {
                    VStack(alignment: .leading, spacing: 4) {
                        HStack(spacing: 6) {
                            Image(systemName: "cloud")
                            Text(hostTitle)
                            if let name = site.deployProjectName ?? site.deployProject, !name.isEmpty {
                                Text(name).fontWeight(.semibold)
                            }
                            if running, isSplit { Text("· \(Self.checking)") }
                        }
                        // A phone's line is too short for it.
                        if running, !isSplit { Text(Self.checking) }
                    }
                    .foregroundStyle(Palette.muted)
                }
                if let problem {
                    Section {
                        Text(problem).foregroundStyle(Palette.red)
                    }
                    .listRowBackground(Palette.sunk)
                }
                if let builds {
                    if builds.isEmpty {
                        Section {
                            Text("The host has no builds for this project yet. Publish something, and the build appears here.")
                                .foregroundStyle(.secondary)
                        }
                        .listRowBackground(Palette.sunk)
                    } else {
                        Section("Builds, newest first") {
                            ForEach(builds, id: \.id) { build in
                                BuildRow(
                                    build: build, shape: !isSplit ? .stacked : isLogBeside && open != nil ? .compact : .wide,
                                    isSelected: build.id == open
                                ) {
                                    select(build)
                                }
                                .listRowBackground(build.id == open ? Palette.accent.opacity(0.18) : Palette.sunk)
                            }
                        }
                    }
                } else if problem == nil {
                    Section {
                        HStack(spacing: 10) {
                            ProgressView().controlSize(.small)
                            Text("Reading the builds…").foregroundStyle(.secondary)
                        }
                    }
                    .listRowBackground(Palette.sunk)
                }
            }
        }
        .settingsForm()
    }

    private func select(_ build: DeployBuild) {
        withAnimation(.snappy) { open = build.id }
        if logs[build.id] == nil { Task { await readLog(build.id) } }
    }

    private func load() async {
        guard site.deployHost != nil, !busy else { return }
        busy = true
        defer { busy = false }
        do {
            builds = try await model.client.deployBuilds(site)
            problem = nil
            await model.notifications.lookAtBuild(of: site.id)
        } catch {
            // The last list stays; the problem says why it is not newer.
            problem = AppModel.describe(error)
        }
    }

    private func readLog(_ id: String, quiet: Bool = false) async {
        if !quiet { logs[id] = .loading }
        do {
            logs[id] = .loaded(try await model.client.deployLog(site, build: id))
        } catch {
            if !quiet { logs[id] = .failed(AppModel.describe(error)) }
        }
    }
}

/// A build's state as a small coloured mark and its word.
private struct StateMark: View {
    let state: DeployHistory.State
    var showsWord = true

    private var tint: Color {
        switch state {
        case .live: .green
        case .failed: Palette.red
        case .building: Palette.accent
        case .stopped: Palette.muted
        }
    }

    var body: some View {
        HStack(spacing: 6) {
            Image(systemName: state.symbol)
                .font(.caption.weight(.bold))
                .symbolEffect(.pulse, isActive: state == .building)
            if showsWord {
                Text(state.word).font(.subheadline.weight(.medium))
            }
        }
        .foregroundStyle(tint)
        .accessibilityElement(children: .combine)
        .accessibilityLabel(state.word)
    }
}

/// One build: its state, its commit message, its detail line, and how long ago.
private struct BuildRow: View {
    enum Shape {
        /// The state and the time have columns of their own.
        case wide
        /// The log is open beside the list: the state's word and the time column give way.
        case compact
        /// The phone: the state and the time are a line above the message.
        case stacked
    }

    let build: DeployBuild
    let shape: Shape
    let isSelected: Bool
    let onSelect: () -> Void

    var body: some View {
        Button(action: onSelect) {
            Group {
                if shape == .stacked { stacked } else { line(compact: shape == .compact) }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }

    private var stacked: some View {
        HStack(spacing: 12) {
            VStack(alignment: .leading, spacing: 4) {
                HStack(alignment: .firstTextBaseline) {
                    StateMark(state: DeployHistory.state(of: build))
                    Spacer(minLength: 8)
                    if let created = DeployHistory.created(build) {
                        Text(created.formatted(.relative(presentation: .named)))
                            .font(.footnote)
                            .foregroundStyle(Palette.muted)
                    }
                }
                Text(DeployHistory.title(of: build))
                    .fontWeight(.semibold)
                    .foregroundStyle(Palette.text)
                    .lineLimit(2)
                Text(DeployHistory.detail(of: build))
                    .font(.footnote)
                    .foregroundStyle(Palette.muted)
                    .lineLimit(1)
            }
            Image(systemName: "chevron.right")
                .font(.caption)
                .foregroundStyle(Palette.muted)
        }
        .multilineTextAlignment(.leading)
    }

    private func line(compact: Bool) -> some View {
        let state = DeployHistory.state(of: build)
        let created = DeployHistory.created(build)
        return HStack(alignment: .firstTextBaseline, spacing: 12) {
            StateMark(state: state, showsWord: !compact)
                .frame(width: compact ? 18 : 88, alignment: .leading)
            VStack(alignment: .leading, spacing: 2) {
                Text(DeployHistory.title(of: build))
                    .fontWeight(.semibold)
                    .foregroundStyle(Palette.text)
                    .lineLimit(1)
                HStack(spacing: 4) {
                    Text(DeployHistory.detail(of: build))
                    if compact, let created {
                        Text("· \(created.formatted(.relative(presentation: .named)))")
                    }
                }
                .font(.subheadline)
                .foregroundStyle(Palette.muted)
                .lineLimit(1)
            }
            Spacer(minLength: 8)
            if !compact, let created {
                Text(created.formatted(.relative(presentation: .named)))
                    .font(.subheadline)
                    .foregroundStyle(Palette.muted)
                    .help(created.formatted(date: .abbreviated, time: .shortened))
            }
            Image(systemName: "chevron.right")
                .font(.caption)
                .foregroundStyle(Palette.muted)
        }
    }
}

/// The open build's log, beside the list or in the phone's sheet: its state and message, a link to it on the host, and the numbered lines.
private struct DeployLogPane: View {
    let build: DeployBuild
    let hostTitle: String
    let log: DeployHistoryView.LogState?
    let onLoadAgain: () -> Void
    /// Closes the pane. Nil in a sheet, which has its own Done and is narrow.
    let onClose: (() -> Void)?

    @State private var wrap = true
    @State private var copied = false

    var body: some View {
        let state = DeployHistory.state(of: build)
        VStack(alignment: .leading, spacing: 12) {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                StateMark(state: state)
                VStack(alignment: .leading, spacing: 2) {
                    Text(DeployHistory.title(of: build)).fontWeight(.semibold).lineLimit(2)
                    Text(DeployHistory.detail(of: build)).font(.subheadline).foregroundStyle(Palette.muted)
                }
                Spacer()
                if let onClose {
                    Button(action: onClose) {
                        Image(systemName: "xmark")
                    }
                    .buttonStyle(.borderless)
                    .help("Close the log")
                    .accessibilityLabel("Close the log")
                    .keyboardShortcut(.cancelAction)
                }
            }
            if onClose == nil {
                hostLink
                WrappingButtons { logButtons }.pillStyle()
            } else {
                HStack(spacing: 8) {
                    hostLink
                    Spacer()
                    logButtons.rowActionStyle()
                }
            }
            if state == .building {
                Label("Building. The log updates with each check.", systemImage: "circle.dotted")
                    .font(.subheadline)
                    .foregroundStyle(Palette.accent)
            }
            content
        }
        .padding(16)
        .background(Palette.page.ignoresSafeArea())
    }

    @ViewBuilder
    private var hostLink: some View {
        if let url = URL(string: build.url), !build.url.isEmpty {
            Link("View this build in \(hostTitle)", destination: url).font(.subheadline)
        }
    }

    @ViewBuilder
    private var logButtons: some View {
        if case .loaded(let l) = log, !l.lines.isEmpty {
            Button(wrap ? "Wrap lines: On" : "Wrap lines: Off") { wrap.toggle() }
            Button(copied ? "Copied" : "Copy log") { copy(l.lines) }
        }
    }

    @ViewBuilder
    private var content: some View {
        switch log {
        case .none, .loading:
            HStack(spacing: 10) {
                ProgressView().controlSize(.small)
                Text("Loading the log…").foregroundStyle(.secondary)
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        case .failed(let reason):
            VStack(alignment: .leading, spacing: 8) {
                Text("The log didn't load. \(reason) The build itself is unaffected.")
                    .foregroundStyle(Palette.red)
                Button("Load again", action: onLoadAgain).rowActionStyle()
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        case .loaded(let l) where !l.available:
            Text("\(hostTitle) does not give build logs to the app. Open the build there to read it.")
                .foregroundStyle(.secondary)
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        case .loaded(let l) where l.lines.isEmpty:
            Text("The host returned no build log for this deployment.")
                .foregroundStyle(.secondary)
                .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
        case .loaded(let l):
            LogLines(log: l, wrap: wrap)
        }
    }

    private func copy(_ lines: [String]) {
        let text = lines.map(DeployHistory.clean).joined(separator: "\n")
        #if os(macOS)
            NSPasteboard.general.clearContents()
            NSPasteboard.general.setString(text, forType: .string)
        #else
            UIPasteboard.general.string = text
        #endif
        copied = true
        Task {
            try? await Task.sleep(for: .seconds(2))
            copied = false
        }
    }
}

/// The log's numbered lines, errors and warnings coloured, with a jump to the first error.
struct LogLines: View {
    let log: DeployLog
    let wrap: Bool
    /// What VoiceOver calls the lines.
    var name = "Build log"

    var body: some View {
        let first = Int(log.total) - log.lines.count + 1
        let error = DeployHistory.firstError(log.lines)
        ScrollViewReader { proxy in
            VStack(alignment: .leading, spacing: 8) {
                if let error {
                    Button {
                        withAnimation { proxy.scrollTo(error, anchor: .center) }
                    } label: {
                        Label(
                            "Line \(first + error): \(String(DeployHistory.clean(log.lines[error]).prefix(160)))",
                            systemImage: "exclamationmark.triangle"
                        )
                        .lineLimit(2)
                        .multilineTextAlignment(.leading)
                    }
                    .buttonStyle(.plain)
                    .font(.subheadline)
                    .foregroundStyle(Palette.red)
                    .help("Jump to the first error")
                }
                ScrollView(wrap ? .vertical : [.vertical, .horizontal]) {
                    LazyVStack(alignment: .leading, spacing: 1) {
                        if Int(log.total) > log.lines.count {
                            Text("… \(Int(log.total) - log.lines.count) earlier lines")
                                .foregroundStyle(Palette.muted)
                                .padding(.bottom, 4)
                        }
                        ForEach(Array(log.lines.enumerated()), id: \.offset) { index, line in
                            row(number: first + index, line: line, isError: index == error)
                                .id(index)
                        }
                    }
                    .padding(10)
                    .textSelection(.enabled)
                }
                .font(.system(.caption, design: .monospaced))
                .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 10))
                .accessibilityLabel("\(name), \(log.total) lines")
            }
        }
    }

    private func row(number: Int, line: String, isError: Bool) -> some View {
        let tone = DeployHistory.tone(of: line)
        return HStack(alignment: .firstTextBaseline, spacing: 10) {
            Text("\(number)")
                .foregroundStyle(Palette.muted)
                .frame(minWidth: 36, alignment: .trailing)
                .accessibilityHidden(true)
            Text(DeployHistory.clean(line))
                .foregroundStyle(tone == .error ? Palette.red : tone == .warning ? Color.orange : Palette.text)
                .fixedSize(horizontal: !wrap, vertical: true)
                .frame(maxWidth: wrap ? .infinity : nil, alignment: .leading)
        }
        .padding(.vertical, 1)
        .background(isError ? Palette.red.opacity(0.12) : .clear)
    }
}
