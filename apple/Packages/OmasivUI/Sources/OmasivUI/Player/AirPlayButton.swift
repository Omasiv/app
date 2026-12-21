import AVKit
import SwiftUI

/// The system's button to choose where the sound plays: AirPlay, a HomePod, headphones (ADR 0161).
struct AirPlayButton: View {
    var body: some View {
        RoutePicker()
            .accessibilityLabel("AirPlay")
            .help("Play on another device")
    }
}

#if os(iOS)
    private struct RoutePicker: UIViewRepresentable {
        func makeUIView(context: Context) -> AVRoutePickerView {
            let view = AVRoutePickerView()
            view.prioritizesVideoDevices = false
            view.tintColor = UIColor(Palette.text)
            view.activeTintColor = UIColor(Palette.accent)
            return view
        }

        func updateUIView(_ view: AVRoutePickerView, context: Context) {
            view.tintColor = UIColor(Palette.text)
            view.activeTintColor = UIColor(Palette.accent)
        }
    }
#else
    private struct RoutePicker: NSViewRepresentable {
        func makeNSView(context: Context) -> AVRoutePickerView {
            let view = AVRoutePickerView()
            view.isRoutePickerButtonBordered = false
            return view
        }

        func updateNSView(_ view: AVRoutePickerView, context: Context) {}
    }
#endif
