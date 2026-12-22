import Foundation
import Testing

@testable import OmasivKit

struct SchemaCollectionTests {
    @Test func everyKeySurvivesADecodeAndEncode() throws {
        let json = """
            {"name":"posts","label":"Posts","icon":"book","path":"content/posts","filename":"{slug}.md","url":"/p/{slug}/",
             "urlGuess":"/g/{slug}/","format":"toml-frontmatter",
             "fields":[{"name":"title","label":"Title","type":"string","required":true,"min":3,"max":80,"pattern":"^A",
               "partial":true,"unique":true,"message":"Say it","options":["a"],"of":"select","media":"images",
               "to":"notes","file":"data/x.yml","key":"people",
               "fields":[{"name":"inner","type":"number"}]}],
             "view":{"fields":["title"],"sort":["date"],"search":["summary"],"default":{"sort":"date","order":"desc"}}}
            """
        let c = try JSONDecoder().decode(SchemaCollection.self, from: Data(json.utf8))
        let back = try JSONDecoder().decode(SchemaCollection.self, from: JSONEncoder().encode(c))
        #expect(back == c)
        let f = c.fields[0]
        #expect(f.min == 3 && f.max == 80 && f.partial && f.unique && f.key == "people" && f.fields[0].type == "number")
        #expect(c.view?.defaultOrder?.order == "desc" && c.urlGuess == "/g/{slug}/")
        // The encoded keys are the core's.
        let keys = try JSONSerialization.jsonObject(with: JSONEncoder().encode(c)) as? [String: Any]
        #expect((keys?["view"] as? [String: Any])?["default"] != nil)
    }
}
