import OmasivInbox
import SwiftUI
import UniformTypeIdentifiers

/// What the system shows for Omasiv in the Share menu. It leaves the link in the app's inbox and closes (ADR 0139).
@objc(ShareViewController)
final class ShareViewController: PlatformViewController {
    #if os(macOS)
        override func loadView() {
            view = NSHostingView(rootView: form.frame(width: 380))
        }
    #else
        override func viewDidLoad() {
            super.viewDidLoad()
            let host = UIHostingController(rootView: form)
            addChild(host)
            host.view.frame = view.bounds
            host.view.autoresizingMask = [.flexibleWidth, .flexibleHeight]
            view.addSubview(host.view)
            host.didMove(toParent: self)
        }
    #endif

    private var form: ShareForm {
        ShareForm(
            items: extensionContext?.inputItems.compactMap { $0 as? NSExtensionItem } ?? [],
            onDone: { [weak self] in self?.extensionContext?.completeRequest(returningItems: nil) },
            onCancel: { [weak self] in
                self?.extensionContext?.cancelRequest(withError: CocoaError(.userCancelled))
            })
    }
}

#if os(macOS)
    typealias PlatformViewController = NSViewController
#else
    typealias PlatformViewController = UIViewController
#endif

/// What the other app shares: the address of a page, and what it calls the page.
struct SharedPage {
    let url: URL
    let title: String

    /// - Returns: nil when there is no web page among the items.
    static func read(_ items: [NSExtensionItem]) async -> SharedPage? {
        for item in items {
            for provider in item.attachments ?? []
            where provider.hasItemConformingToTypeIdentifier(UTType.url.identifier) {
                guard let url = await address(provider), SharedLink(url: url) != nil else { continue }
                return SharedPage(url: url, title: title(items))
            }
        }
        return nil
    }

    /// Safari gives the page twice, and not every one has the title. Some apps give the address again in place of a title.
    private static func title(_ items: [NSExtensionItem]) -> String {
        items.flatMap { [$0.attributedTitle?.string, $0.attributedContentText?.string] }
            .compactMap { $0?.split(whereSeparator: \.isNewline).first.map(String.init) }
            .first { !$0.hasPrefix("http") } ?? ""
    }

    private static func address(_ provider: NSItemProvider) async -> URL? {
        await withCheckedContinuation { done in
            _ = provider.loadObject(ofClass: URL.self) { url, _ in done.resume(returning: url) }
        }
    }
}
