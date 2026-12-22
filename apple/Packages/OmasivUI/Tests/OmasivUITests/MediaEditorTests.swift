import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

struct MediaEditorTests {
    private func info(_ media: [SchemaMedia], source: String = "omasiv.yml") -> MediaSchemaInfo {
        MediaSchemaInfo(source: source, opened: "[]", media: media, defaultMaxWidth: 2400)
    }

    @Test func reorderingOrEditingIsAChangeAndAReloadKeepsIdentities() {
        var e = MediaEditor()
        e.reset(info([SchemaMedia(name: "images", input: "public/images"), SchemaMedia(name: "cdn", storage: "s3")]))
        #expect(!e.isChanged)
        let id = e.items[1].id
        DragToken.move(&e.items, from: 1, to: 0)
        #expect(e.isChanged && e.media.first?.name == "cdn")
        e.reset(info([SchemaMedia(name: "cdn", storage: "s3"), SchemaMedia(name: "images", input: "public/images")]))
        #expect(e.items[0].id == id && !e.isChanged)
    }

    @Test func anAddedTargetHasAFreeName() {
        var e = MediaEditor()
        e.reset(info([]))
        #expect(e.add().media.name == "images")
        let second = e.add()
        #expect(second.media.name == "media2" && second.media.input == "public/media2" && second.media.storage == "repo")
    }

    @Test func guessedTargetsSayThatSavingWritesThem() {
        var e = MediaEditor()
        e.reset(info([SchemaMedia(name: "images", input: "public/images", inferred: true)]))
        #expect(e.sourceNote?.contains("worked out from the site's folders") == true)
        e.reset(info([SchemaMedia(name: "images", input: "public/images")]))
        #expect(e.sourceNote == nil)
    }

    @Test func aTargetIsDescribedByWhereItPutsFiles() {
        #expect(MediaEditor.place(SchemaMedia(name: "i", input: "public/images")) == "public/images")
        #expect(MediaEditor.place(SchemaMedia(name: "c", storage: "s3", s3: SchemaS3(bucket: "b"))) == "Object storage · b")
    }
}
