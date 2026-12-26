import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("Choosing a post's pictures")
struct PictureFieldTests {
    private let shelf = MediaShelf(
        [
            asset("public/images/logo.png", url: "/images/logo.png"),
            asset("public/images/2026/big hill.jpg", url: "/images/2026/big%20hill.jpg"),
            asset("content/posts/trip/beach.jpg", url: "/x/beach.jpg"), asset("public/images/guide.pdf", kind: "pdf"),
            asset(key: "blog/lake.jpg", url: "https://cdn.example/blog/lake.jpg"),
        ],
        targets: [
            SchemaMedia(name: "images", input: "public/images", output: "/images"),
            SchemaMedia(
                name: "cdn", storage: "s3",
                s3: SchemaS3(endpoint: "https://s3.example.com", bucket: "b", publicUrl: "https://cdn.example")),
        ])

    private func path(_ address: String, from post: String = "content/posts/trip/index.md") -> String? {
        shelf.file(at: address, from: post).map { $0.path.isEmpty ? $0.key : $0.path }
    }

    @Test func aFieldsAddressFindsItsPicture() {
        #expect(path("/images/logo.png") == "public/images/logo.png")
        #expect(path("images/logo.png") == "public/images/logo.png", "a site can write it without the slash")
        #expect(path("/images/2026/big hill.jpg") == "public/images/2026/big hill.jpg")
        #expect(path("./beach.jpg") == "content/posts/trip/beach.jpg", "beside the post")
        #expect(path("../trip/beach.jpg") == "content/posts/trip/beach.jpg")
        #expect(path("https://cdn.example/blog/lake.jpg") == "blog/lake.jpg")
        #expect(path("https://elsewhere.example/images/logo.png") == nil && path("") == nil)
    }

    @Test func thePickerHasPicturesOnlyAndSearchesEveryFolder() {
        #expect(shelf.pictures.files.count == 4)
        #expect(shelf.pictures.search(" HILL ").map(MediaShelf.name) == ["big hill.jpg"])
    }

    @Test func aPictureThePostCouldLoseCannotBeChosen() {
        func bar(_ onBranch: Bool, _ drafts: [MediaDraftState], draft: String = "posts/mine") -> PictureBar? {
            shelf.bar(asset("public/images/a.jpg", onBranch: onBranch, drafts: drafts), draft: draft)
        }
        #expect(bar(true, []) == nil)
        #expect(bar(false, [.init(name: "posts/mine", deleted: false)]) == nil)
        #expect(bar(false, [.init(name: "posts/other", deleted: false)]) == .otherDraft)
        #expect(bar(false, [.init(name: "posts/other", deleted: false)], draft: "") == .otherDraft)
        #expect(bar(true, [.init(name: "posts/mine", deleted: true)]) == .otherDraft)
        #expect(shelf.bar(asset(key: "blog/lake.jpg"), draft: "") == nil)
        let closed = MediaShelf([], targets: [SchemaMedia(name: "cdn", storage: "s3")])
        #expect(closed.bar(asset(key: "blog/lake.jpg"), draft: "") == .noAddress)
    }

    @Test func aChosenPictureGoesInItsPlace() {
        let one = PictureSlot(field: FieldDefinition(name: "cover", type: "image"), path: [])
        #expect(one.value("/old.jpg", with: "/new.jpg") as? String == "/new.jpg")
        let many = FieldDefinition(name: "photos", type: "list", of: "image")
        let list = ["/a.jpg", "/b.jpg"]
        #expect(PictureSlot(field: many, path: []).value(list, with: "/c.jpg") as? [String] == ["/a.jpg", "/b.jpg", "/c.jpg"])
        #expect(PictureSlot(field: many, path: [], index: 0).value(list, with: "/c.jpg") as? [String] == ["/c.jpg", "/b.jpg"])
        #expect(PictureSlot(field: many, path: []).value(nil, with: "/c.jpg") as? [String] == ["/c.jpg"])
    }

    @MainActor @Test func picturesMoveInTheirList() {
        let list = ["a", "b", "c"]
        #expect(PicturesSection.moved(list, from: [1], to: 0) as? [String] == ["b", "a", "c"])
        #expect(PicturesSection.moved(list, from: [1], to: 3) as? [String] == ["a", "c", "b"])
    }

    @Test func pictureFieldsAreEdited() {
        let cover = FieldDefinition(name: "cover", type: "image")
        #expect(PostField.isEditable(cover) && PostField.isEditable(FieldDefinition(name: "p", type: "list", of: "image")))
        #expect(PostField.hasPictures([FieldDefinition(name: "seo", type: "object", fields: [cover])]))
        #expect(!PostField.hasPictures([FieldDefinition(name: "tags", type: "list")]))
    }
}
