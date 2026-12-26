import OmasivKit
import SwiftUI

/// A collection's filters, as an icon button with a menu in the page's header, as the app's other filters are (ADR 0123,
/// 0182): the states, each field's values, and a date range when the collection shows dates. The icon fills in while a
/// filter is on. The text filter is the window's search field.
struct EntryFilterMenu: View {
    @Binding var filters: EntryQuery.Filters
    let rows: [EntrySummary]
    let fields: [FieldDefinition]
    let columns: [String]

    var body: some View {
        Menu {
            EntryFilterItems(filters: $filters, rows: rows, fields: fields, columns: columns)
        } label: {
            Label("Filter", systemImage: "line.3.horizontal.decrease")
                .labelStyle(.iconOnly)
                .symbolVariant(isFiltered ? .circle.fill : .none)
        }
        .menuIndicator(.hidden)
        .help("Filter the posts")
        .accessibilityLabel("Filter")
        .accessibilityValue(isFiltered ? EntryQuery.summary(filters, fields: fields) : "All posts")
    }

    /// A filter set from the menu; the search text does not count.
    private var isFiltered: Bool { Self.isFiltered(filters) }

    static func isFiltered(_ f: EntryQuery.Filters) -> Bool { !f.states.isEmpty || !f.fields.isEmpty || f.within != nil }
}

/// The filters in the menu, also in the phone's one menu (ADR 0216).
struct EntryFilterItems: View {
    @Binding var filters: EntryQuery.Filters
    let rows: [EntrySummary]
    let fields: [FieldDefinition]
    let columns: [String]

    var body: some View {
        Group {
            Section("State") {
                ForEach(EntryQuery.State.allCases) { state in
                    Toggle(state.rawValue, isOn: member(state))
                }
            }
            let filterable = EntryQuery.filterable(rows, fields: fields, columns: columns)
            if !filterable.isEmpty {
                Section("Fields") {
                    ForEach(filterable, id: \.self) { name in
                        Menu(EntryQuery.heading(name, fields: fields)) {
                            ForEach(EntryQuery.choices(rows, name).prefix(50), id: \.self) { value in
                                Toggle(value, isOn: member(EntryQuery.FieldFilter(name: name, value: value)))
                            }
                        }
                    }
                }
            }
            if columns.contains("date") {
                Picker("Date", selection: $filters.within) {
                    Text("Any Time").tag(EntryQuery.Within?.none)
                    ForEach(EntryQuery.Within.allCases) { Text($0.rawValue).tag(EntryQuery.Within?.some($0)) }
                }
                .pickerStyle(.inline)
            }
            if !filters.isEmpty {
                Divider()
                Button("Clear Filters") { filters = EntryQuery.Filters(text: filters.text) }
            }
        }
    }

    private func member(_ state: EntryQuery.State) -> Binding<Bool> {
        Binding(
            get: { filters.states.contains(state) },
            set: { if $0 { filters.states.insert(state) } else { filters.states.remove(state) } })
    }

    private func member(_ f: EntryQuery.FieldFilter) -> Binding<Bool> {
        Binding(
            get: { filters.fields.contains(f) },
            set: { on in
                filters.fields.removeAll { $0 == f }
                if on { filters.fields.append(f) }
            })
    }
}
