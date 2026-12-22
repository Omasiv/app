import OmasivKit
import Testing

@testable import OmasivUI

struct BuildMarkerStateTests {
    private func status(supported: Bool = true, enabled: Bool = true, state: String = "neutral") -> BuildMarkerStatus {
        BuildMarkerStatus(generator: "astro", supported: supported, enabled: enabled, state: state, message: "")
    }

    @Test func theMarkersStateReadsAsWords() {
        #expect(BuildMarkerState(status(supported: false)).word == "Not available")
        #expect(BuildMarkerState(status(enabled: false, state: "success")) == .off)
        #expect(BuildMarkerState(status(state: "success")).word == "Live")
        #expect(BuildMarkerState(status(state: "pending")).word == "Waiting for the deploy")
        #expect(BuildMarkerState(status(state: "unknown")).word == "Couldn't check")
        #expect(BuildMarkerState(status()) == .on)
    }
}
