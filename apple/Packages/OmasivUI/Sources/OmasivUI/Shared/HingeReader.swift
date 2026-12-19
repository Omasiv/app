import OSLog

/// The hinge log. Read it on a device or simulator with:
/// `log stream --predicate 'subsystem == "app.omasiv" AND category == "hinge"'`
let hingeLog = Logger(subsystem: "app.omasiv", category: "hinge")

/// How a hinge update changes the last known status. UIKit sends updates without a hinge between status changes, so an
/// update with no hinge keeps the last status rather than clearing it.
enum HingeStatusUpdate {
    static func next(current: Int?, reported: Int?) -> Int? {
        reported ?? current
    }
}

#if os(iOS)
import SwiftUI
import UIKit

extension HingePosture {
    /// The posture for a hinge status as `HingeReader` writes it. Nil, unknown and any status a later iOS adds map to
    /// `.none`, so an unreported hinge never selects a Duo layout.
    @available(iOS 27.1, *)
    init(hingeStatus: Int?) {
        guard let hingeStatus, let value = UIHinge.Status(rawValue: hingeStatus) else {
            self = .none
            return
        }
        switch value {
        case .closed: self = .cover
        case .partiallyOpen: self = .book
        case .fullyOpen: self = .fullOpen
        case .unknown: self = .none
        @unknown default: self = .none
        }
    }
}

/// Reports a folding iPhone's hinge, from UIKit's `UIHingeInteraction`. SwiftUI has no equivalent, so this view bridges
/// it. The status is written as the `UIHinge.Status` raw value, and nil until UIKit reports one.
@available(iOS 27.1, *)
struct HingeReader: UIViewRepresentable {
    @Binding var status: Int?

    /// Whether the hinge is open: nil when UIKit has not reported a status, true when partially or fully open.
    static func isOpen(_ status: Int?) -> Bool? {
        guard let status, let value = UIHinge.Status(rawValue: status) else { return nil }
        switch value {
        case .unknown: return nil
        case .closed: return false
        case .partiallyOpen, .fullyOpen: return true
        @unknown default: return nil
        }
    }

    final class Coordinator {
        var status: Int?
        var write: (Int?) -> Void = { _ in }
    }

    func makeCoordinator() -> Coordinator { Coordinator() }

    func makeUIView(context: Context) -> UIView {
        let view = UIView()
        view.backgroundColor = .clear
        let binding = $status
        let coordinator = context.coordinator
        coordinator.write = { value in binding.wrappedValue = value }
        let interaction = UIHingeInteraction { _, update in
            if let hinge = update.hinge {
                hingeLog.info("hinge: status \(String(describing: hinge.status), privacy: .public), angle \(hinge.angle, privacy: .public)")
            } else {
                hingeLog.info("hinge: update has no hinge, keeping the last status")
            }
            let next = HingeStatusUpdate.next(current: coordinator.status, reported: update.hinge?.status.rawValue)
            coordinator.status = next
            coordinator.write(next)
        }
        view.addInteraction(interaction)
        hingeLog.info("hinge: interaction added")
        return view
    }

    func updateUIView(_ uiView: UIView, context: Context) {}
}
#endif
