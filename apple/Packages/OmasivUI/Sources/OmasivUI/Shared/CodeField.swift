import SwiftUI

/// A form row for a value written as code, such as a path, an address or a pattern: the label in the form's own font,
/// and the value monospaced beside it, in its own space, where a long value scrolls rather than running into the label.
struct CodeField: View {
    let label: String
    @Binding var text: String
    var prompt = ""

    init(_ label: String, text: Binding<String>, prompt: String = "") {
        self.label = label
        _text = text
        self.prompt = prompt
    }

    var body: some View {
        LabeledContent {
            TextField(label, text: $text, prompt: Text(prompt))
                .labelsHidden()
                .monospaced()
                .multilineTextAlignment(.trailing)
                .autocorrectionDisabled()
                #if os(iOS)
                    .textInputAutocapitalization(.never)
                #endif
        } label: {
            Text(label)
        }
    }
}
