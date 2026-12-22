import Testing

@testable import OmasivUI

@Suite("A post's pictures")
struct PostPicturesTests {
    @Test func altTextComesFromTheName() {
        #expect(PostPictures.alt(fromName: "holiday-photo.jpg") == "holiday photo")
        #expect(PostPictures.alt(fromName: "[draft]_cover.png") == "draft cover")
        #expect(PostPictures.alt(fromName: ".png") == "Picture")
    }

    @Test func theLineShowsThePicture() {
        #expect(PostPictures.markdown(url: "/images/a.jpg", name: "a.jpg") == "![a](/images/a.jpg)")
        #expect(PostPictures.markdown(url: "/images/a b.jpg", name: "a b.jpg") == "![a b](</images/a b.jpg>)")
    }
}
