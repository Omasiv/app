import OmasivKit
import SwiftUI

/// The first run: connect a git host, then add a site. It is shown while the app has no sites.
public struct OnboardingView: View {
    /// The button size follows the size class, not the device or orientation: a compact width (a fold's outer screen,
    /// a phone) gets regular buttons so the actions fit under the content.
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    /// The target the root view resolved, with the hinge posture (ADR 0105).
    @Environment(\.layoutTarget) private var layoutTarget
    /// True when the screen is wider than it is tall, as a folded device is when it is open in landscape.
    @State private var isLandscape = false
    /// The restore from iCloud is running, and the note it left when iCloud had no sites (ADR 0110).
    @State private var restoring = false
    @State private var restoreNote: String?
    @State private var restoreProblem = false

    enum Step: Hashable {
        case welcome
        case deviceSignIn(SignInHost)
        case token
        case addSite(String?)
    }

    let model: AppModel
    @State private var step: Step = .welcome

    public init(model: AppModel) {
        self.model = model
    }

    public var body: some View {
        NavigationStack {
            Group {
                switch step {
                case .welcome:
                    welcome
                case .deviceSignIn(let host):
                    DeviceSignInView(
                        model: model, host: host, onSignedIn: { step = .addSite(host.host) },
                        onCancel: { step = .welcome },
                        shape: signInShape)
                case .token:
                    TokenSignInView(model: model, shape: tokenSignInShape, onCancel: { step = .welcome }) { host in
                        step = .addSite(host)
                    }
                case .addSite(let host):
                    AddSiteView(model: model, host: host, shape: addSiteShape)
                }
            }
            .navigationTitle("Omasiv")
            #if os(iOS)
                .navigationBarTitleDisplayMode(.inline)
            #endif
            .background {
                GeometryReader { proxy in
                    Color.clear.task(id: proxy.size) {
                        isLandscape = proxy.size.width > proxy.size.height
                        hingeLog.info(
                            "screen: \(Int(proxy.size.width))x\(Int(proxy.size.height)), landscape \(isLandscape ? "yes" : "no")"
                        )
                    }
                }
            }
            .onChange(of: layoutTarget) { _, new in
                hingeLog.info("target: \(String(describing: new), privacy: .public)")
            }
        }
    }

    /// The first screen, laid out by the registry (ADR 0105). A single column pins the actions under a scrolling
    /// explanation. A split puts the explanation on the left and the actions on the right, under one heading.
    private var welcome: some View {
        Group {
            switch welcomeShape {
            case .split:
                twoColumnWelcome
            case .single:
                singleColumnWelcome(maxWidth: sizeClass == .compact ? nil : 440)
            case .centred(let maxWidth):
                singleColumnWelcome(maxWidth: maxWidth)
            }
        }
        // A change of posture cross-fades between the layouts instead of jumping. Reduce Motion turns it off.
        .animation(reduceMotion ? nil : .smooth(duration: 0.35), value: welcomeShape)
        .background(Palette.page.ignoresSafeArea())
    }

    /// The shape the registry gives welcome for this target and orientation.
    private var welcomeShape: LayoutShape {
        OnboardingLayouts.registry.shape(for: .welcome, target: layoutTarget, isLandscape: isLandscape) ?? .single
    }

    /// The shape the registry gives the token form for this target and orientation.
    private var tokenSignInShape: LayoutShape {
        OnboardingLayouts.registry.shape(for: .tokenSignIn, target: layoutTarget, isLandscape: isLandscape) ?? .single
    }

    /// The shape the registry gives device sign-in for this target and orientation.
    private var signInShape: LayoutShape {
        OnboardingLayouts.registry.shape(for: .deviceSignIn, target: layoutTarget, isLandscape: isLandscape) ?? .single
    }

    /// Turns iCloud sync on and merges what it holds. The list appears on its own when iCloud had sites.
    private func restoreFromICloud() {
        restoring = true
        restoreNote = nil
        Task {
            do {
                let found = try await model.restoreFromICloud()
                restoreProblem = false
                if !found { restoreNote = "iCloud has no sites yet. Sign in to set this device up instead." }
            } catch {
                restoreProblem = true
                restoreNote =
                    "Could not restore from iCloud. \(AppModel.describe(error)) Check your connection and try again."
            }
            restoring = false
        }
    }

    private func singleColumnWelcome(maxWidth: CGFloat?) -> some View {
        VStack(spacing: 0) {
            ScrollView {
                VStack(alignment: .leading, spacing: sizeClass == .compact ? 20 : 28) {
                    welcomeHeader
                    welcomePoints
                }
                .frame(maxWidth: maxWidth ?? .infinity, alignment: .leading)
                .padding(.horizontal, 24)
                .padding(.top, 16)
                .padding(.bottom, 24)
                .frame(maxWidth: .infinity, alignment: .center)
            }
            actions
                .frame(maxWidth: maxWidth ?? .infinity)
                .padding(.horizontal, 24)
                .padding(.vertical, 16)
                .frame(maxWidth: .infinity)
        }
    }

    /// One heading across the top, then two equal halves that start on the same line: the explanation on the left, the
    /// actions on the right. The actions are one group, so they read as a set, not as loose buttons.
    private var twoColumnWelcome: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 32) {
                welcomeHeader
                HStack(alignment: .top, spacing: 48) {
                    welcomePoints
                        .frame(maxWidth: .infinity, alignment: .leading)
                    actions
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
            .padding(.horizontal, 32)
            .padding(.vertical, 24)
            .frame(maxWidth: .infinity, alignment: .leading)
            .containerRelativeFrame(.vertical, alignment: .center)
        }
    }

    /// The shape the registry gives add site for this target and orientation.
    private var addSiteShape: LayoutShape {
        OnboardingLayouts.registry.shape(for: .addSite, target: layoutTarget, isLandscape: isLandscape) ?? .single
    }

    private var welcomeHeader: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Connect your site")
                .font(titleFont)
            Text("Sign in to the service that hosts your site's repository. You can add more later.")
                .font(.title3)
                .foregroundStyle(.secondary)
        }
    }

    private var welcomePoints: some View {
        VStack(alignment: .leading, spacing: sizeClass == .compact ? 12 : 18) {
            WelcomePoint(
                symbol: "externaldrive",
                title: "Your content stays in your repository",
                text: "Omasiv saves your pages as files in git. You can copy, move or back them up.")
            WelcomePoint(
                symbol: "arrow.triangle.branch",
                title: "Works with GitHub, GitLab and other git hosts",
                text: "Use a sign-in for GitHub or GitLab, or an access token for any other host.")
            WelcomePoint(
                symbol: "key",
                title: "Your sign-in stays on this device",
                text: "Tokens are kept in the keychain, never in your site's files.")
        }
    }

    private var actions: some View {
        VStack(spacing: sizeClass == .compact ? 8 : 10) {
            Button {
                step = .deviceSignIn(.github)
            } label: {
                Text("Sign in with GitHub").frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)
            .keyboardShortcut(.defaultAction)

            if sizeClass == .compact {
                // On a narrow screen the two other sign-ins share a row, so the actions take less height.
                HStack(spacing: 8) {
                    Button {
                        step = .deviceSignIn(.gitlab)
                    } label: {
                        Text("GitLab").frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.bordered)
                    Button {
                        step = .token
                    } label: {
                        Text("Access token").frame(maxWidth: .infinity)
                    }
                    .buttonStyle(.bordered)
                }
            } else {
                Button {
                    step = .deviceSignIn(.gitlab)
                } label: {
                    Text("Sign in with GitLab").frame(maxWidth: .infinity)
                }
                .buttonStyle(.bordered)

                Button {
                    step = .token
                } label: {
                    Text("Use an access token").frame(maxWidth: .infinity)
                }
                .buttonStyle(.bordered)
            }

            // Restoring is an explicit choice: it turns iCloud sync on for this device (ADR 0110).
            Button {
                restoreFromICloud()
            } label: {
                Group {
                    if restoring { ProgressView() } else { Text("Restore from iCloud").frame(maxWidth: .infinity) }
                }
            }
            .buttonStyle(.bordered)
            .disabled(restoring)
            // The caption says what restoring brings back, and turns into the note when iCloud had nothing (ADR 0110).
            if let restoreNote {
                StatusNote(text: restoreNote, isProblem: restoreProblem)
            } else {
                Text("Brings back your sites and sign-ins from iCloud.")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
                    .multilineTextAlignment(.center)
                    .frame(maxWidth: .infinity)
            }

            Button("Continue without signing in") { step = .addSite(nil) }
                .buttonStyle(.borderless)
                .padding(.top, 4)
            Text("Only public repositories can be added this way.")
                .font(.footnote)
                .foregroundStyle(.secondary)
        }
        .controlSize(sizeClass == .compact ? .regular : .large)
    }

    /// Smaller on a phone, where the title and the explanation share a narrow screen.
    private var titleFont: Font {
        #if os(iOS)
            sizeClass == .compact ? .title2.weight(.bold) : .title.weight(.bold)
        #else
            .largeTitle.weight(.bold)
        #endif
    }
}

/// One point on the welcome screen: a symbol, a short title and one sentence. Plain rows, not cards.
struct WelcomePoint: View {
    let symbol: String
    let title: String
    let text: String

    var body: some View {
        HStack(alignment: .firstTextBaseline, spacing: 14) {
            Image(systemName: symbol)
                .font(.title3)
                .foregroundStyle(.tint)
                .frame(width: 28)
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 2) {
                Text(title)
                    .font(.headline)
                    .fixedSize(horizontal: false, vertical: true)
                Text(text)
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
                    .fixedSize(horizontal: false, vertical: true)
            }
        }
        .accessibilityElement(children: .combine)
    }
}

/// Shows the code to enter on GitHub or GitLab, and waits until the host answers. The code stays on screen while the
/// user is in the browser.
/// The space between the two halves of a split screen, so the top half does not run into the bottom one.
enum Halves {
    static let gutter: CGFloat = 16
}

struct DeviceSignInView: View {
    @Environment(\.horizontalSizeClass) private var sizeClass
    let model: AppModel
    let host: SignInHost
    let onSignedIn: () -> Void
    let onCancel: () -> Void
    /// The layout the registry gives this screen for the target and orientation (ADR 0105).
    var shape: LayoutShape = .single

    @Environment(\.openURL) private var openURL
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var device: DeviceSignIn?
    @State private var problem: String?
    @State private var attempt = 0
    @State private var copied = false

    var body: some View {
        Group {
            if let problem {
                failure(problem)
            } else if let device {
                approval(device)
            } else {
                waiting
            }
        }
        .task(id: attempt) { await run() }
        // The same cross-fade as welcome when the posture changes. Reduce Motion turns it off.
        .animation(reduceMotion ? nil : .smooth(duration: 0.35), value: shape)
        .background(Palette.page.ignoresSafeArea())
    }

    /// Before the code arrives.
    private var waiting: some View {
        VStack(spacing: 12) {
            ProgressView()
            Text("Getting a code from \(host.label)…")
                .foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    /// The steps at the top, the code as the largest thing on the screen, and the action pinned at the bottom, so it is
    /// in reach on a phone. The layout is the same on a Mac.
    @ViewBuilder
    private func approval(_ device: DeviceSignIn) -> some View {
        switch shape {
        case .split:
            wideApproval(device)
        case .single:
            narrowApproval(device, maxWidth: sizeClass == .compact ? nil : 440)
        case .centred(let maxWidth):
            narrowApproval(device, maxWidth: maxWidth)
        }
    }

    /// Two halves under one heading: the code on the left, the actions on the right, starting on the same line.
    private func wideApproval(_ device: DeviceSignIn) -> some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 32) {
                approvalHeader
                HStack(alignment: .top, spacing: 48) {
                    codeCard(device.userCode)
                        .frame(maxWidth: .infinity)
                    approvalActions(device)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
            }
            .padding(.horizontal, 32)
            .padding(.vertical, 24)
            .frame(maxWidth: .infinity, alignment: .leading)
            .containerRelativeFrame(.vertical, alignment: .center)
        }
    }

    /// One column: the header and the code scroll, the actions stay pinned at the bottom.
    private func narrowApproval(_ device: DeviceSignIn, maxWidth: CGFloat?) -> some View {
        VStack(spacing: 0) {
            ScrollView {
                VStack(alignment: .leading, spacing: sizeClass == .compact ? 20 : 28) {
                    approvalHeader
                    codeCard(device.userCode)
                }
                .frame(maxWidth: maxWidth ?? .infinity, alignment: .leading)
                .padding(.horizontal, 24)
                .padding(.top, 16)
                .padding(.bottom, 24)
                .frame(maxWidth: .infinity, alignment: .center)
            }
            approvalActions(device)
                .frame(maxWidth: maxWidth ?? .infinity)
                .padding(.horizontal, 24)
                .padding(.vertical, 16)
                .frame(maxWidth: .infinity)
        }
    }

    private var approvalHeader: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text("Approve Omasiv on \(host.label)")
                .font(pageTitleFont)
            Text("Open \(host.label), enter this code, and approve the sign-in. Omasiv continues as soon as you do.")
                .font(.title3)
                .foregroundStyle(.secondary)
        }
    }

    private func approvalActions(_ device: DeviceSignIn) -> some View {
        VStack(spacing: 12) {
            Button {
                if let url = URL(string: device.verificationURI) { openURL(url) }
            } label: {
                Text("Open \(host.label)").frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)
            .keyboardShortcut(.defaultAction)

            HStack(spacing: 8) {
                ProgressView().controlSize(.small)
                Text("Waiting for approval on \(host.label)")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
            }

            Button("Cancel", action: onCancel)
                .buttonStyle(.borderless)
                .keyboardShortcut(.cancelAction)
        }
        .controlSize(sizeClass == .compact ? .regular : .large)
    }

    /// The code is the one thing to read and type, so it is the strongest element. Copy sits under it.
    private func codeCard(_ code: String) -> some View {
        VStack(spacing: 14) {
            Text(code)
                .font(.system(size: 40, weight: .semibold, design: .monospaced))
                .tracking(2)
                .textSelection(.enabled)
                .accessibilityLabel("Code: \(code.map(String.init).joined(separator: " "))")
            Button {
                copyToPasteboard(code)
                copied = true
            } label: {
                Label(copied ? "Code copied" : "Copy code", systemImage: copied ? "checkmark" : "doc.on.doc")
            }
            .buttonStyle(.bordered)
        }
        .frame(maxWidth: .infinity)
        .padding(.vertical, 24)
        .padding(.horizontal, 16)
        .background(.quaternary, in: RoundedRectangle(cornerRadius: 12))
    }

    /// The sign-in ended without a token. Say what happened, and offer to start again from the bottom.
    private func failure(_ message: String) -> some View {
        VStack(spacing: 0) {
            ScrollView {
                VStack(alignment: .leading, spacing: 8) {
                    Text("The sign-in did not finish")
                        .font(pageTitleFont)
                    Text(message)
                        .font(.title3)
                        .foregroundStyle(.secondary)
                }
                .frame(maxWidth: sizeClass == .compact ? .infinity : 440, alignment: .leading)
                .padding(.horizontal, 24)
                .padding(.top, 16)
                .padding(.bottom, 24)
                .frame(maxWidth: .infinity, alignment: .center)
            }
            VStack(spacing: 12) {
                Button {
                    attempt += 1
                } label: {
                    Text("Try Again").frame(maxWidth: .infinity)
                }
                .buttonStyle(.borderedProminent)
                .keyboardShortcut(.defaultAction)
                Button("Cancel", action: onCancel)
                    .buttonStyle(.borderless)
                    .keyboardShortcut(.cancelAction)
            }
            .controlSize(sizeClass == .compact ? .regular : .large)
            .frame(maxWidth: sizeClass == .compact ? .infinity : 440)
            .padding(.horizontal, 24)
            .padding(.vertical, 16)
            .frame(maxWidth: .infinity)
        }
    }

    /// Smaller on a phone, as on the welcome screen.
    private var pageTitleFont: Font {
        #if os(iOS)
            .title.weight(.bold)
        #else
            .largeTitle.weight(.bold)
        #endif
    }

    /// Starts the device flow and polls at the interval the host gives, until the user approves, cancels or the code expires.
    private func run() async {
        problem = nil
        device = nil
        copied = false
        do {
            let d = try await model.signIn.start(host)
            device = d
            var wait = max(d.interval, 1)
            while !Task.isCancelled {
                try await Task.sleep(for: .seconds(wait))
                let poll = try await model.signIn.poll(d)
                switch poll.status {
                case "pending":
                    continue
                case "slowDown":
                    wait = max(poll.interval, wait + 5)
                case "signedIn":
                    guard let credential = poll.credential else {
                        throw OmasivError(code: "auth", message: "the host sent no sign-in")
                    }
                    try await model.saveCredential(credential, host: host.host)
                    onSignedIn()
                    return
                case "denied":
                    problem = "The sign-in was cancelled on \(host.label)."
                    return
                case "expired":
                    problem = "The code expired before it was approved. Start again to get a new one."
                    return
                default:
                    problem = "\(host.label) gave an unexpected answer."
                    return
                }
            }
        } catch is CancellationError {
            return
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// Signs in with a token the user already has, for a host with no device flow.
/// Sign in with a host, a username and a token typed in. The screen is laid out through the registry (ADR 0105): one
/// column on a phone, a centred form on the larger screens. Cancel goes back without saving.
struct TokenSignInView: View {
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    let model: AppModel
    /// The layout the registry gives this screen for the target and orientation.
    var shape: LayoutShape = .single
    let onCancel: () -> Void
    let onSaved: (String) -> Void

    @State private var hostName = ""
    @State private var username = ""
    @State private var token = ""
    @State private var problem: String?

    private var canSave: Bool {
        !hostName.isEmpty && !username.isEmpty && !token.isEmpty
    }

    /// The width of the form column: the full width on a compact screen, a centred column otherwise.
    private var maxWidth: CGFloat? {
        switch shape {
        case .single: sizeClass == .compact ? nil : 440
        case .centred(let width): width
        case .split: 440
        }
    }

    var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 24) {
                VStack(alignment: .leading, spacing: 8) {
                    Text("Use an access token")
                        .font(.title2.weight(.bold))
                        .foregroundStyle(Palette.text)
                    Text(
                        "For a git host without a sign-in here. The token is kept in the keychain on this device, never in the site's files."
                    )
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

    /// The three entries in one rounded group, with hairlines between them.
    private var fields: some View {
        VStack(spacing: 0) {
            TextField("Host, for example git.example.com", text: $hostName)
                .plainEntry()
                .padding(16)
            Divider().overlay(Palette.line).padding(.leading, 16)
            TextField("Username", text: $username)
                .plainEntry()
                .padding(16)
            Divider().overlay(Palette.line).padding(.leading, 16)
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
            Text("Save and continue")
                .font(.headline)
                .frame(maxWidth: .infinity)
                .padding(.vertical, 6)
        }
        .buttonStyle(.borderedProminent)
        .buttonBorderShape(.capsule)
        .controlSize(.large)
        .disabled(!canSave)
    }

    private func save() async {
        let host = hostName.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        do {
            try await model.saveCredential(
                GitCredential(
                    provider: "token", username: username.trimmingCharacters(in: .whitespacesAndNewlines), token: token),
                host: host)
            onSaved(host)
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
