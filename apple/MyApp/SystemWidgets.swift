import OmasivInbox
import OmasivUI
import WidgetKit

/// The widgets on this device's screens (ADR 0285).
final class SystemWidgets: WidgetCentre {
    func placedLists() async -> Set<String>? {
        let placed = await withCheckedContinuation { continuation in
            WidgetCenter.shared.getCurrentConfigurations { continuation.resume(returning: try? $0.get()) }
        }
        return placed.map { all in
            Set(all.filter { $0.kind == WidgetKind.reader }.map {
                $0.widgetConfigurationIntent(of: ReaderWidgetIntent.self)?.listID ?? WidgetSummary.List.everything
            })
        }
    }

    func reload() { WidgetCenter.shared.reloadAllTimelines() }
}
