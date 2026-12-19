import Foundation

/// Where the app keeps its data on this device: the Reader's repository, the Explore cache and the rest. The core gets
/// this folder as a plain path (ADR 0011).
///
/// A debug build reads and writes the development folder, so it never touches the real data (ADR 0097).
public enum OmasivPaths {
    /// The folder name under Application Support: "omasiv-dev" in a debug build, "Omasiv" in a release build.
    public static var folderName: String {
        #if DEBUG
            "omasiv-dev"
        #else
            "Omasiv"
        #endif
    }

    public static func dataDirectory() throws -> URL {
        let support = try FileManager.default.url(
            for: .applicationSupportDirectory, in: .userDomainMask, appropriateFor: nil, create: true)
        let dir = support.appendingPathComponent(folderName, isDirectory: true)
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        return dir
    }
}
