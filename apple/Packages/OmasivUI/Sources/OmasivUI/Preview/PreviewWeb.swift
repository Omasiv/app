#if os(macOS)
    import SwiftUI
    import WebKit

    /// The site as its generator serves it. A link out of it opens in the browser.
    struct PreviewWeb: NSViewRepresentable {
        let address: URL
        /// Reads the page again each time it goes up.
        let reloads: Int
        let onRead: (_ found: Bool) -> Void
        @Environment(\.openURL) private var openURL

        /// Whether a page is the preview's own. Some generators write their links with "localhost".
        static func isOwn(_ url: URL) -> Bool {
            switch url.scheme?.lowercased() {
            case "http", "https": ["127.0.0.1", "localhost"].contains(url.host()?.lowercased())
            case "about", "data", "blob": true
            default: false
            }
        }

        func makeCoordinator() -> Coordinator { Coordinator() }

        func makeNSView(context: Context) -> WKWebView {
            let configuration = WKWebViewConfiguration()
            // A site under work leaves nothing behind, and another site's cookies are not its own.
            configuration.websiteDataStore = .nonPersistent()
            let view = WKWebView(frame: .zero, configuration: configuration)
            view.navigationDelegate = context.coordinator
            view.uiDelegate = context.coordinator
            view.allowsBackForwardNavigationGestures = true
            return view
        }

        func updateNSView(_ view: WKWebView, context: Context) {
            let coordinator = context.coordinator
            coordinator.openURL = openURL
            coordinator.onRead = onRead
            if coordinator.address != address {
                view.load(URLRequest(url: address))
            } else if coordinator.reloads != reloads {
                view.reload()
            }
            coordinator.address = address
            coordinator.reloads = reloads
        }

        @MainActor
        final class Coordinator: NSObject, WKNavigationDelegate, WKUIDelegate {
            var address: URL?
            var reloads = 0
            var openURL: OpenURLAction?
            var onRead: (Bool) -> Void = { _ in }

            func webView(
                _ webView: WKWebView, decidePolicyFor action: WKNavigationAction,
                decisionHandler: @escaping @MainActor (WKNavigationActionPolicy) -> Void
            ) {
                // What a page embeds, such as a video, is part of it.
                guard let url = action.request.url, action.targetFrame?.isMainFrame != false, !PreviewWeb.isOwn(url) else {
                    return decisionHandler(.allow)
                }
                if action.navigationType == .linkActivated { openURL?(url) }
                decisionHandler(.cancel)
            }

            func webView(
                _ webView: WKWebView, decidePolicyFor response: WKNavigationResponse,
                decisionHandler: @escaping @MainActor (WKNavigationResponsePolicy) -> Void
            ) {
                if response.isForMainFrame, let http = response.response as? HTTPURLResponse {
                    onRead(http.statusCode != 404)
                }
                decisionHandler(.allow)
            }

            /// A link that asks for a window of its own opens in this one.
            func webView(
                _ webView: WKWebView, createWebViewWith configuration: WKWebViewConfiguration,
                for action: WKNavigationAction, windowFeatures: WKWindowFeatures
            ) -> WKWebView? {
                if let url = action.request.url, PreviewWeb.isOwn(url) { webView.load(action.request) }
                return nil
            }
        }
    }
#endif
