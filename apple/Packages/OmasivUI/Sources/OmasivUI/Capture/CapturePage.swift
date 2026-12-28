#if os(macOS)
    import AppKit
    import OmasivSync
    import SwiftUI

    /// The key that opens the capture window (ADR 0261).
    struct CapturePage: View {
        let model: AppModel
        @State private var monitor: Any?

        private var desk: CaptureDesk { model.capture }

        var body: some View {
            Form {
                Section {
                    RowWithActions {
                        LabeledContent("Shortcut") {
                            Text(desk.isRecording ? "Press a key…" : desk.key?.title ?? "None")
                                .foregroundStyle(Palette.muted)
                        }
                    } actions: {
                        if desk.isRecording {
                            Button("Cancel") { desk.stopRecording() }
                        } else {
                            Button(desk.key == nil ? "Record" : "Change") { desk.startRecording() }
                        }
                        Button("Clear") { desk.clear() }.disabled(desk.key == nil || desk.isRecording)
                    }
                } header: {
                    Text("Capture")
                } footer: {
                    Text(
                        "Opens a small window over any app while Omasiv is running. What you write there goes to the end of your Scratchpad."
                    )
                }
                .listRowBackground(Palette.sunk)
                if let problem = desk.keyProblem {
                    Section { StatusNote(text: problem, isProblem: true) }.listRowBackground(Palette.sunk)
                }
                if model.repositories[.library]?.isSet == false {
                    Section {
                        StatusNote(
                            text: "Your Library isn't set up yet. What you capture waits on this Mac until it is.")
                    }
                    .listRowBackground(Palette.sunk)
                }
            }
            .settingsForm()
            .navigationTitle("Capture")
            .task { await model.readRepository(.library) }
            .onChange(of: desk.isRecording) { _, isRecording in if isRecording { listen() } else { stopListening() } }
            .onDisappear {
                desk.stopRecording()
                stopListening()
            }
            // Another app is in front, and its keys are not for this page.
            .onReceive(NotificationCenter.default.publisher(for: NSApplication.didResignActiveNotification)) { _ in
                desk.stopRecording()
            }
        }

        /// Takes the next keys before the menus do.
        private func listen() {
            stopListening()
            monitor = NSEvent.addLocalMonitorForEvents(matching: .keyDown) { event in
                MainActor.assumeIsolated {
                    let held = event.modifierFlags.intersection([.command, .control, .option, .shift])
                    if event.keyCode == 53, held.isEmpty {
                        desk.stopRecording()
                    } else if !event.isARepeat, let key = CaptureKey(event) {
                        desk.record(key)
                    }
                }
                return nil
            }
        }

        private func stopListening() {
            if let monitor { NSEvent.removeMonitor(monitor) }
            monitor = nil
        }
    }
#endif
