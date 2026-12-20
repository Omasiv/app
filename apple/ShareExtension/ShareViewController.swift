import OmasivInbox
import SwiftUI

/// What the system shows for Omasiv in the Share menu. It leaves the item in the app's inbox and closes (ADR 0139, 0140).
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
