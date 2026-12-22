import OmasivKit
import Testing

@testable import OmasivUI

@Suite("The General page's public folder")
struct PublicFolderSectionTests {
    private func settings(_ folder: String, guess: String, folders: [String]) -> PublicSettings {
        PublicSettings(source: "omasiv.yml", folder: folder, inferred: folder == guess, guess: guess, folders: folders)
    }

    @Test func theRootComesFirstAndADeeperFolderIsKept() {
        #expect(PublicFolderSection.choices(settings("static", guess: "static", folders: ["content", "static"]))
            == [".", "content", "static"])
        #expect(PublicFolderSection.choices(settings("site/www", guess: ".", folders: ["site"]))
            == [".", "site", "site/www"])
    }

    @Test func theGuessIsMarked() {
        #expect(PublicFolderSection.label("static", guess: "static") == "static (guessed)")
        #expect(PublicFolderSection.label(".", guess: "static") == "Site root")
        #expect(PublicFolderSection.label(".", guess: ".") == "Site root (guessed)")
    }
}
