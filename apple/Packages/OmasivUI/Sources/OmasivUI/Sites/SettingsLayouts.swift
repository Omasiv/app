/// The settings screens laid out through the registry (ADR 0113). The root lists the groups; the book's landscape shows
/// the selected page beside the list.
enum SettingsLayoutScreen: LayoutScreen {
    case root
}

enum SettingsLayouts {
    static let registry = LayoutRegistry<SettingsLayoutScreen>([
        .root: [
            .mac: FamilyLayout(landscape: .single, portrait: .single),
            .phone: FamilyLayout(landscape: .single, portrait: .single),
            .book: FamilyLayout(landscape: .split(.hinge), portrait: .single),
            // The Duo's full open and the iPad share this family. In landscape the root takes 40 per cent, as the Library's and
            // the Reader's lists do (ADR 0175). A page inside the iPad's sidebar detail column is not split again (ADR 0111).
            .tablet: FamilyLayout(landscape: .split(.fraction(0.4)), portrait: .single),
        ]
    ])
}
