import Foundation
import Testing

@testable import OmasivKit

struct SchemaMediaTests {
    @Test func everyKeySurvivesADecodeAndEncode() throws {
        let json = """
            [{"name":"images","input":"public/images","output":"/images","storage":"repo","maxWidth":1600},
             {"name":"CDN","input":"","output":"","storage":"s3","inferred":true,
              "s3":{"endpoint":"https://x.r2.example","bucket":"b","publicUrl":"https://cdn.example","prefix":"{year}/{month}"}}]
            """
        let media = try JSONDecoder().decode([SchemaMedia].self, from: Data(json.utf8))
        let back = try JSONDecoder().decode([SchemaMedia].self, from: JSONEncoder().encode(media))
        #expect(back == media)
        #expect(media[0].maxWidth == 1600 && media[1].s3?.prefix == "{year}/{month}" && media[1].inferred)
    }

    @Test func aRefusedDeletionNamesThePostsThatUseTheFile() {
        let detail = #"{"files":[{"path":"a.png","uses":[{"collection":"posts","path":"posts/a.md","draft":""}]}]}"#
        let error = OmasivError(code: "inUse", message: "in use", detail: detail)
        #expect(error.mediaInUse == [MediaUsage(collection: "posts", path: "posts/a.md", draft: "")])
        #expect(OmasivError(code: "invalid", message: "", detail: detail).mediaInUse == nil)
    }
}
