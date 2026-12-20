import OmasivKit
import OmasivSync
import SwiftUI

/// Shows the code to enter on GitHub or GitLab, and waits until the host answers. The code stays on screen while the
/// user is in the browser.
struct DeviceSignInView: View {
    @Environment(\.horizontalSizeClass) private var sizeClass
    let model: AppModel
    let host: SignInHost
    let onSignedIn: (SyncedAccount) -> Void
    var onCancel: () -> Void = {}
    /// Shown as a form sheet, whose bar has Cancel (ADR 0130).
    var isSheet = false
    /// The layout the registry gives this screen for the target and orientation (ADR 0105).
    var shape: LayoutShape = .single

    @Environment(\.openURL) private var openURL
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    @State private var device: DeviceSignIn?
    @State private var problem: String?
    @State private var attempt = 0
    @State private var copied = false

    var body: some View {
        if isSheet {
            screen
                #if os(macOS)
                    .frame(height: 420)
                #endif
                // Swiping the sheet away would throw out the code while the user is in the browser.
                .formSheet(
                    title: "Sign in to \(host.label)", state: FormSheetState(hasInput: device != nil && problem == nil))
        } else {
            screen
        }
    }

    private var screen: some View {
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
                FilledPillLabel(title: "Open \(host.label)", isFullWidth: true)
            }
            .prominentPillStyle()
            .keyboardShortcut(.defaultAction)

            HStack(spacing: 8) {
                ProgressView().controlSize(.small)
                Text("Waiting for approval on \(host.label)")
                    .font(.footnote)
                    .foregroundStyle(.secondary)
            }

            cancelButton
        }
        .controlSize(sizeClass == .compact ? .regular : .large)
    }

    @ViewBuilder
    private var cancelButton: some View {
        if !isSheet {
            Button("Cancel", action: onCancel)
                .buttonStyle(.borderless)
                .keyboardShortcut(.cancelAction)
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
            .pillStyle()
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
                    FilledPillLabel(title: "Try Again", isFullWidth: true)
                }
                .prominentPillStyle()
                .keyboardShortcut(.defaultAction)
                cancelButton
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
                    onSignedIn(try await model.saveCredential(credential, host: host.host))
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
