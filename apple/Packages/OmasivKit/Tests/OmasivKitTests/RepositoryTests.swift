import Foundation
import Testing

@testable import OmasivKit

/// The real core, on this device only: nothing here uses the network.
@Suite("The Library and Reader repositories")
struct RepositoryTests {
    private let dir = FileManager.default.temporaryDirectory.appendingPathComponent(
        UUID().uuidString, isDirectory: true)
    private var client: SiteClient {
        SiteClient(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))
    }

    private func code(_ body: () async throws -> Void) async -> String? {
        do {
            try await body()
            return nil
        } catch {
            return (error as? OmasivError)?.code
        }
    }

    @Test(arguments: AccountRepository.allCases)
    func oneIsStartedAndRemovedOnThisDevice(kind: AccountRepository) async throws {
        #expect(try await client.status(kind) == RepositoryStatus(branch: ""))
        try await client.create(kind)
        #expect(try await client.status(kind) == RepositoryStatus(isSet: true))
        #expect(await code { try await client.remove(kind, onlyCopy: false) } == "invalid")
        try await client.remove(kind, onlyCopy: true)
        #expect(try await !client.status(kind).isSet)
    }

    /// Pressroom's own library and reader are in the folder above the app's.
    @Test(arguments: AccountRepository.allCases)
    func whatPressroomKeepsIsNotTouched(kind: AccountRepository) async throws {
        let theirs = dir.appendingPathComponent(kind.rawValue, isDirectory: true)
        try FileManager.default.createDirectory(at: theirs, withIntermediateDirectories: true)
        let file = theirs.appendingPathComponent("HEAD")
        let setting = dir.appendingPathComponent("\(kind.rawValue).json")
        for url in [file, setting] { try Data("theirs".utf8).write(to: url) }
        try await client.create(kind)
        try await client.remove(kind, onlyCopy: true)
        for url in [file, setting] { #expect(try String(contentsOf: url, encoding: .utf8) == "theirs") }
    }

    @Test func anAccountWithNoSignInIsNotAsked() async throws {
        try await client.create(.library)
        let url = "https://127.0.0.1:1/library.git"
        #expect(await code { try await client.attach(.library, url: url, account: UUID()) } == "auth")
        #expect(await code { try await client.use(.reader, url: url, account: UUID(), replacing: false) } == "auth")
        #expect(try await client.status(.library) == RepositoryStatus(isSet: true))
    }

    @Test func refusalsSayWhatToDo() {
        func text(_ code: String, attaching: Bool) -> String {
            AccountRepository.library.explained(OmasivError(code: code, message: "raw"), attaching: attaching).message
        }
        #expect(text("stale", attaching: true).contains("Choose an empty one"))
        #expect(text("stale", attaching: false) == "raw")
        #expect(text("notFound", attaching: false).contains("no main branch"))
        #expect(text("invalid", attaching: false) == "raw")
    }
}
