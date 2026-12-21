import AVKit
import SwiftUI

/// Apple's own video player, with its controls, over the app's one player (ADR 0165): play, the position, full screen and
/// Picture in Picture are the system's. Its controls hide by themselves.
struct SystemVideoPlayer {
    let player: AVPlayer
}

#if os(iOS)
    extension SystemVideoPlayer: UIViewControllerRepresentable {
        func makeUIViewController(context: Context) -> AVPlayerViewController {
            let controller = AVPlayerViewController()
            controller.player = player
            controller.allowsPictureInPicturePlayback = true
            controller.canStartPictureInPictureAutomaticallyFromInline = true
            controller.entersFullScreenWhenPlaybackBegins = false
            controller.view.backgroundColor = .black
            return controller
        }

        func updateUIViewController(_ controller: AVPlayerViewController, context: Context) {
            if controller.player !== player { controller.player = player }
        }
    }
#else
    extension SystemVideoPlayer: NSViewRepresentable {
        func makeNSView(context: Context) -> AVPlayerView {
            let view = AVPlayerView()
            view.player = player
            view.controlsStyle = .floating
            view.allowsPictureInPicturePlayback = true
            view.showsFullScreenToggleButton = true
            return view
        }

        func updateNSView(_ view: AVPlayerView, context: Context) {
            if view.player !== player { view.player = player }
        }
    }
#endif
