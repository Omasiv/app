import SwiftUI

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

extension View {
    /// A text field for a host, a username or an address: no autocorrection, no capital letters, and the URL keyboard on
    /// iPhone and iPad. The platform differences are kept here (ADR 0095).
    func plainEntry(url: Bool = false) -> some View {
        #if os(iOS)
            self
                .autocorrectionDisabled()
                .textInputAutocapitalization(.never)
                .keyboardType(url ? .URL : .default)
        #else
            self.autocorrectionDisabled()
        #endif
    }
}

/// Puts text on the system clipboard.
func copyToPasteboard(_ text: String) {
    #if os(macOS)
        NSPasteboard.general.clearContents()
        NSPasteboard.general.setString(text, forType: .string)
    #else
        UIPasteboard.general.string = text
    #endif
}
