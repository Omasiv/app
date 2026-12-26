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
        #expect(PostPictures.markdown(.init(url: "/images/a.jpg", alt: "a")) == "![a](/images/a.jpg)")
        #expect(PostPictures.markdown(.init(url: "/images/a b.jpg", alt: "a b")) == "![a b](</images/a b.jpg>)")
        #expect(PostPictures.markdown(.init(url: "/a_(1).jpg", alt: "The [old]\nhill")) == "![The \\[old\\] hill](</a_(1).jpg>)")
    }
}
