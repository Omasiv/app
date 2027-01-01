import SwiftUI
import WidgetKit

@main
struct AllWidgets: WidgetBundle {
    var body: some Widget {
        ScratchpadWidget()
        WritingWidget()
        ReaderWidget()
        if #available(iOS 18, macOS 26, *) {
            ScratchpadControl()
            NewNoteControl()
        }
    }
}

@available(iOS 18, macOS 26, *)
struct ScratchpadControl: ControlWidget {
    var body: some ControlWidgetConfiguration {
        StaticControlConfiguration(kind: WidgetKind.scratchpadControl) {
            ControlWidgetButton(action: OpenScratchpad()) { Label("Scratchpad", systemImage: "square.and.pencil") }
        }
        .displayName("Scratchpad")
        .description("Opens your Scratchpad, ready to type.")
    }
}

@available(iOS 18, macOS 26, *)
struct NewNoteControl: ControlWidget {
    var body: some ControlWidgetConfiguration {
        StaticControlConfiguration(kind: WidgetKind.newNoteControl) {
            ControlWidgetButton(action: StartNote()) { Label("New Note", systemImage: "note.text.badge.plus") }
        }
        .displayName("New Note")
        .description("Starts a note in your Library.")
    }
}
