import OmasivKit
import SwiftUI

/// The first run: connect a git host, then add a site. It is shown while the app has no sites.
public struct OnboardingView: View {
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
                    DeviceSignInView(model: model, host: host, onSignedIn: { step = .addSite(host.host) }, onCancel: { step = .welcome })
                case .token:
                    TokenSignInView(model: model) { host in step = .addSite(host) }
                case .addSite(let host):
                    AddSiteView(model: model, host: host)
                }
            }
            .navigationTitle("Omasiv")
            #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
            #endif
        }
    }

    /// The first screen. The explanation scrolls; the sign-in actions stay pinned at the bottom, so they are always in
    /// reach on a phone.
    private var welcome: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 28) {
                VStack(alignment: .leading, spacing: 8) {
                    Text("Connect your site")
                        .font(titleFont)
                    Text("Sign in to the service that hosts your site's repository. You can add more later.")
                        .font(.title3)
                        .foregroundStyle(.secondary)
                }

                VStack(alignment: .leading, spacing: 18) {
                    WelcomePoint(symbol: "externaldrive",
                                 title: "Your content stays in your repository",
                                 text: "Omasiv saves your pages as files in git. You can copy, move or back them up.")
                    WelcomePoint(symbol: "arrow.triangle.branch",
                                 title: "Works with GitHub, GitLab and other git hosts",
                                 text: "Use a sign-in for GitHub or GitLab, or an access token for any other host.")
                    WelcomePoint(symbol: "key",
                                 title: "Your sign-in stays on this device",
                                 text: "Tokens are kept in the keychain, never in your site's files.")
                }
            }
            .frame(maxWidth: 440, alignment: .leading)
            .padding(.horizontal, 24)
            .padding(.top, 16)
            .padding(.bottom, 24)
            .frame(maxWidth: .infinity, alignment: .center)
        }
        .safeAreaInset(edge: .bottom) {
            actions
                .frame(maxWidth: 440)
                .padding(.horizontal, 24)
                .padding(.vertical, 16)
                .frame(maxWidth: .infinity)
        }
    }

    private var actions: some View {
        VStack(spacing: 10) {
            Button { step = .deviceSignIn(.github) } label: {
                Text("Sign in with GitHub").frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)
            .keyboardShortcut(.defaultAction)

            Button { step = .deviceSignIn(.gitlab) } label: {
                Text("Sign in with GitLab").frame(maxWidth: .infinity)
            }
            .buttonStyle(.bordered)

            Button { step = .token } label: {
                Text("Use an access token").frame(maxWidth: .infinity)
            }
            .buttonStyle(.bordered)

            Button("Continue without signing in") { step = .addSite(nil) }
                .buttonStyle(.borderless)
                .padding(.top, 4)
            Text("Only public repositories can be added this way.")
                .font(.footnote)
                .foregroundStyle(.secondary)
        }
        .controlSize(.large)
    }

    /// Smaller on a phone, where the title and the explanation share a narrow screen.
    private var titleFont: Font {
        #if os(iOS)
        .title.weight(.bold)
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
                Text(title).font(.headline)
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
struct DeviceSignInView: View {
    let model: AppModel
    let host: SignInHost
    let onSignedIn: () -> Void
    let onCancel: () -> Void

    @Environment(\.openURL) private var openURL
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
    private func approval(_ device: DeviceSignIn) -> some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 28) {
                VStack(alignment: .leading, spacing: 8) {
                    Text("Approve Omasiv on \(host.label)")
                        .font(pageTitleFont)
                    Text("Open \(host.label), enter this code, and approve the sign-in. Omasiv continues as soon as you do.")
                        .font(.title3)
                        .foregroundStyle(.secondary)
                }
                codeCard(device.userCode)
            }
            .frame(maxWidth: 440, alignment: .leading)
            .padding(.horizontal, 24)
            .padding(.top, 16)
            .padding(.bottom, 24)
            .frame(maxWidth: .infinity, alignment: .center)
        }
        .safeAreaInset(edge: .bottom) {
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
            .controlSize(.large)
            .frame(maxWidth: 440)
            .padding(.horizontal, 24)
            .padding(.vertical, 16)
            .frame(maxWidth: .infinity)
        }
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
        ScrollView {
            VStack(alignment: .leading, spacing: 8) {
                Text("The sign-in did not finish")
                    .font(pageTitleFont)
                Text(message)
                    .font(.title3)
                    .foregroundStyle(.secondary)
            }
            .frame(maxWidth: 440, alignment: .leading)
            .padding(.horizontal, 24)
            .padding(.top, 16)
            .padding(.bottom, 24)
            .frame(maxWidth: .infinity, alignment: .center)
        }
        .safeAreaInset(edge: .bottom) {
            VStack(spacing: 12) {
                Button { attempt += 1 } label: {
                    Text("Try Again").frame(maxWidth: .infinity)
                }
                .buttonStyle(.borderedProminent)
                .keyboardShortcut(.defaultAction)
                Button("Cancel", action: onCancel)
                    .buttonStyle(.borderless)
                    .keyboardShortcut(.cancelAction)
            }
            .controlSize(.large)
            .frame(maxWidth: 440)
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
                    guard let credential = poll.credential else { throw OmasivError(code: "auth", message: "the host sent no sign-in") }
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
struct TokenSignInView: View {
    let model: AppModel
    let onSaved: (String) -> Void

    @State private var hostName = ""
    @State private var username = ""
    @State private var token = ""
    @State private var problem: String?

    var body: some View {
        Form {
            Section {
                TextField("Host, for example git.example.com", text: $hostName)
                    .plainEntry()
                TextField("Username", text: $username)
                    .plainEntry()
                SecureField("Access token", text: $token)
            } footer: {
                Text("The token is kept in the keychain on this device. It is not written to the site.")
            }
            if let problem {
                Section { Text(problem).foregroundStyle(.red) }
            }
            Button("Save and continue") { Task { await save() } }
                .disabled(hostName.isEmpty || username.isEmpty || token.isEmpty)
        }
    }

    private func save() async {
        let host = hostName.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        do {
            try await model.saveCredential(
                GitCredential(provider: "token", username: username.trimmingCharacters(in: .whitespacesAndNewlines), token: token),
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
