import Foundation
import OmasivKit

#if os(iOS)
    import UIKit
#endif

/// What goes with a message to the makers of Omasiv, and the email or the issue it fills in (ADR 0272). The form shows
/// every line of it. Names of sites, accounts or files, the user's text and logs never belong here.
struct FeedbackDetails: Equatable {
    let version: String
    let system: String
    let device: String
    /// Where the app came from.
    let source: String

    static let address = "me@webxsid.com"
    /// GitHub refuses an address much longer than this.
    static let longestIssue = 8000

    var rows: [(name: String, value: String)] {
        [("Version", version), ("System", system), ("Device", device), ("App from", source)]
    }

    func text(with message: String) -> String {
        message.trimmed + "\n\n---\n" + rows.map { "\($0.name): \($0.value)" }.joined(separator: "\n")
    }

    func email(_ message: String) -> URL {
        URL(string: "mailto:\(Self.address)?subject=\(Self.encoded("Omasiv feedback"))&body=\(Self.encoded(text(with: message)))")!
    }

    /// Nil when the message is too long for an address.
    func issue(_ message: String) -> URL? {
        let first = message.trimmed.split(whereSeparator: \.isNewline).first.map(String.init) ?? ""
        let title = first.count > 80 ? first.prefix(79).trimmingCharacters(in: .whitespaces) + "…" : first
        let address =
            "https://github.com/Omasiv/app/issues/new?title=\(Self.encoded(title))&body=\(Self.encoded(text(with: message)))"
        return address.utf8.count > Self.longestIssue ? nil : URL(string: address)
    }

    /// Everything but letters, digits and four marks, as a plus or an ampersand would be read as the address's own.
    private static func encoded(_ text: String) -> String {
        text.addingPercentEncoding(withAllowedCharacters: allowed) ?? ""
    }

    private static let allowed = CharacterSet(
        charactersIn: "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-._~")

    @MainActor static var current: FeedbackDetails {
        let os = ProcessInfo.processInfo.operatingSystemVersion
        let number = "\(os.majorVersion).\(os.minorVersion)" + (os.patchVersion > 0 ? ".\(os.patchVersion)" : "")
        #if os(macOS)
            return FeedbackDetails(
                version: AppVersion.current, system: "macOS \(number)", device: "Mac",
                source: AppDistribution.isSandboxed ? "App Store or TestFlight" : "Direct download")
        #else
            let isPad = UIDevice.current.userInterfaceIdiom == .pad
            return FeedbackDetails(
                version: AppVersion.current, system: "\(isPad ? "iPadOS" : "iOS") \(number)", device: isPad ? "iPad" : "iPhone",
                source: "App Store or TestFlight")
        #endif
    }
}
