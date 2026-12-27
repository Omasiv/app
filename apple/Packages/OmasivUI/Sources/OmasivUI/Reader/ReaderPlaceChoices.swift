import OmasivKit
import SwiftUI

/// The Reader's lists in a menu: the user's own posts, all feeds, those of people followed, folders and feeds.
struct ReaderPlaceChoices: View {
    let model: AppModel
    let place: ReaderPlace
    /// Shows a list; with true or false, also with or without the read posts.
    let show: (ReaderPlace, Bool?) -> Void

    private var reader: ReaderModel { model.reader }

    var body: some View {
        if !model.myPosts.accounts.isEmpty {
            Section {
                choice("My Posts", symbol: "person.crop.rectangle.stack", isOn: place == .myPosts) {
                    show(.myPosts, nil)
                }
            }
        }
        Section {
            choice("Unread", symbol: "circle.fill", isOn: place == .everything && !reader.showsRead) {
                show(.everything, false)
            }
            choice("All posts", symbol: "tray.full", isOn: place == .everything && reader.showsRead) {
                show(.everything, true)
            }
        }
        if !reader.following.isEmpty {
            Section("Following") {
                ForEach(reader.following, id: \.id) { feedChoice($0) }
            }
        }
        ForEach(reader.folders, id: \.self) { folder in
            Menu {
                choice("Everything in \(folder)", symbol: "folder", isOn: place == .folder(folder)) {
                    show(.folder(folder), nil)
                }
                ForEach(reader.feeds(in: folder), id: \.id) { feedChoice($0) }
            } label: {
                Label(counted(folder, .folder(folder)), systemImage: "folder")
            }
        }
        Section {
            ForEach(reader.feeds(in: ""), id: \.id) { feedChoice($0) }
        }
    }

    private func feedChoice(_ feed: ReaderSource) -> some View {
        choice(counted(ReaderModel.name(feed), .feed(feed.id)), symbol: nil, isOn: place == .feed(feed.id)) {
            show(.feed(feed.id), nil)
        }
    }

    private func counted(_ name: String, _ place: ReaderPlace) -> String {
        let unread = reader.unread(place)
        return unread == 0 ? name : "\(name) (\(unread))"
    }

    private func choice(
        _ title: String, symbol: String?, isOn: Bool, choose: @escaping () -> Void
    ) -> some View {
        Button(action: choose) {
            if isOn {
                Label(title, systemImage: "checkmark")
            } else if let symbol {
                Label(title, systemImage: symbol)
            } else {
                Text(title)
            }
        }
        .accessibilityAddTraits(isOn ? .isSelected : [])
    }
}

/// The title of the Reader's list, which chooses another.
struct ReaderTitleMenu<Choices: View>: View {
    let title: String
    var isOn = true
    @ViewBuilder let choices: Choices

    var body: some View {
        Menu {
            choices
        } label: {
            HStack(spacing: 5) {
                Text(title)
                if isOn {
                    Image(systemName: "chevron.down").font(.footnote.weight(.bold)).foregroundStyle(Palette.muted)
                        .accessibilityHidden(true)
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .menuIndicator(.hidden)
        .disabled(!isOn)
        .accessibilityHint("Chooses whose posts are shown")
    }
}
