import SwiftUI
import WebKit

/// YouTube's videos in a post (ADR 0165). The post keeps the video's thumbnail with its link; tapped, YouTube's own player
/// takes its place. Nothing is asked of YouTube before then.
enum YouTube {
    /// The video a link leads to, or nil when it is not a YouTube video.
    static func videoID(_ link: URL?) -> String? {
        guard let link, let scheme = link.scheme?.lowercased(), scheme == "https" || scheme == "http",
            let parts = URLComponents(url: link, resolvingAgainstBaseURL: false), let host = parts.host?.lowercased()
        else { return nil }
        let path = parts.path.split(separator: "/").map(String.init)
        let id: String?
        switch host.hasPrefix("www.") ? String(host.dropFirst(4)) : host {
        case "youtu.be":
            id = path.first
        case "youtube.com", "m.youtube.com", "youtube-nocookie.com":
            if path.first == "watch" {
                id = parts.queryItems?.first { $0.name == "v" }?.value
            } else if path.count >= 2, ["embed", "shorts", "live"].contains(path[0]) {
                id = path[1]
            } else {
                id = nil
            }
        default:
            id = nil
        }
        guard let id, id.count == 11, id.allSatisfy({ $0.isASCII && ($0.isLetter || $0.isNumber || $0 == "_" || $0 == "-") })
        else { return nil }
        return id
    }

    /// YouTube's player for a video, from the address that keeps no cookies until it plays.
    static func player(_ id: String) -> URL? {
        URL(string: "https://www.youtube-nocookie.com/embed/\(id)?playsinline=1&autoplay=1&rel=0")
    }

    static func watch(_ id: String) -> URL? { URL(string: "https://www.youtube.com/watch?v=\(id)") }
}

/// A YouTube video in a post: its thumbnail with a play mark, then YouTube's player once it is tapped.
struct YouTubeFigure: View {
    let video: String
    let picture: CopyPicture
    @State private var isPlaying = false
    @Environment(\.openURL) private var openURL

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            if isPlaying, let address = YouTube.player(video) {
                YouTubePlayer(address: address)
                    .aspectRatio(16 / 9, contentMode: .fit)
                    .clipShape(RoundedRectangle(cornerRadius: 12))
            } else {
                Button {
                    isPlaying = true
                } label: {
                    CopyPictureView(picture: CopyPicture(url: picture.url, name: picture.name, link: nil))
                        .overlay {
                            Image(systemName: "play.fill")
                                .font(.title)
                                .foregroundStyle(.white)
                                .frame(width: 64, height: 64)
                                .background(.black.opacity(0.55), in: .circle)
                        }
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel(picture.name.isEmpty ? "Play the video" : "Play the video: \(picture.name)")
            }
            if let watch = YouTube.watch(video) {
                Button("Open in YouTube", systemImage: "arrow.up.right") { openURL(watch) }
                    .font(.footnote)
                    .foregroundStyle(Palette.muted)
                    .buttonStyle(.plain)
            }
        }
    }
}

/// YouTube's player in a web view. Links out of it open in the browser or the YouTube app.
private struct YouTubePlayer {
    let address: URL

    final class Coordinator: NSObject, WKNavigationDelegate {
        var openURL: OpenURLAction?

        func webView(
            _ webView: WKWebView, decidePolicyFor action: WKNavigationAction,
            decisionHandler: @escaping @MainActor (WKNavigationActionPolicy) -> Void
        ) {
            if action.navigationType == .linkActivated, let url = action.request.url {
                openURL?(url)
                decisionHandler(.cancel)
            } else {
                decisionHandler(.allow)
            }
        }
    }

    func makeCoordinator() -> Coordinator { Coordinator() }

    @MainActor
    fileprivate func make(_ context: Context) -> WKWebView {
        let configuration = WKWebViewConfiguration()
        configuration.mediaTypesRequiringUserActionForPlayback = []
        #if os(iOS)
            configuration.allowsInlineMediaPlayback = true
        #endif
        let view = WKWebView(frame: .zero, configuration: configuration)
        view.navigationDelegate = context.coordinator
        context.coordinator.openURL = context.environment.openURL
        var request = URLRequest(url: address)
        // YouTube's player refuses to play where it cannot tell which app shows it.
        request.setValue("https://omasiv.com/", forHTTPHeaderField: "Referer")
        view.load(request)
        return view
    }
}

#if os(iOS)
    extension YouTubePlayer: UIViewRepresentable {
        func makeUIView(context: Context) -> WKWebView {
            let view = make(context)
            view.isOpaque = false
            view.backgroundColor = .black
            view.scrollView.isScrollEnabled = false
            return view
        }

        func updateUIView(_ view: WKWebView, context: Context) {}
    }
#else
    extension YouTubePlayer: NSViewRepresentable {
        func makeNSView(context: Context) -> WKWebView { make(context) }
        func updateNSView(_ view: WKWebView, context: Context) {}
    }
#endif
