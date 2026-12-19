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
        case addSite(UUID?)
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
                        model: model, host: host, onSignedIn: { step = .addSite($0.id) },
                        onCancel: { step = .welcome },
                        shape: signInShape)
                case .token:
                    TokenSignInView(model: model, shape: tokenSignInShape, onCancel: { step = .welcome }) { account in
                        step = .addSite(account.id)
                    }
                case .addSite(let account):
                    AddSiteView(model: model, account: account, shape: addSiteShape)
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

/// The space between the two halves of a split screen, so the top half does not run into the bottom one.
enum Halves {
    static let gutter: CGFloat = 16
}
