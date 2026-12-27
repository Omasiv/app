import OmasivKit
import SwiftUI

/// The heading of a part of the Outbox in Activity (ADR 0253), with its one button.
struct OutboxHeading: View {
    let title: String
    var detail = ""
    var button: (title: String, run: () -> Void)?

    var body: some View {
        RowWithActions {
            Text(detail.isEmpty ? title : "\(title) · \(detail)").monospacedDigit()
        } actions: {
            if let button { Button(button.title, action: button.run) }
        }
        .controlSize(.small)
        .textCase(nil)
    }
}

/// A cross-post that is going out, or that needs the user, on the activity's own line.
struct OutboxRow: View {
    let job: OutboxJob
    let siteName: String
    let outbox: OutboxRunner
    var onSignIn: (() -> Void)?

    var body: some View {
        let reason = OutboxText.reason(job)
        VStack(alignment: .leading, spacing: 4) {
            ActivityLine(
                badge: siteName, title: job.title,
                detail: [OutboxText.service(job.dest), siteName].filter { !$0.isEmpty }.joined(separator: " · "),
                note: reason ?? job.reason, isProblem: reason != nil,
                trailing: reason == nil ? OutboxText.status(job, device: outbox.device) : "")
            if reason != nil {
                WrappingButtons {
                    if job.state == "signedOut", let onSignIn { Button("Sign In", action: onSignIn) }
                    Button(OutboxText.retry(job)) { Task { await outbox.retry([job.id]) } }
                    Button("Remove", role: .destructive) { Task { await outbox.remove([job.id]) } }
                }
                .pillStyle()
                .controlSize(.small)
                .padding(.leading, ActivityLine.inset)
                .padding(.bottom, 6)
            }
        }
    }
}
