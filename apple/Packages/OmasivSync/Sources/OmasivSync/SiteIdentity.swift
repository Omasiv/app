import CryptoKit
import Foundation

/// A site's id, derived from its repository (ADR 0109). The same repository, branch and drafts folder give the same
/// id on every device, so the sync keeps one record for it.
public enum SiteIdentity {
    /// The namespace of every site id. A fixed random UUID, chosen once: changing it changes every id.
    static let namespace = UUID(uuidString: "6F1C2B8E-4D3A-4B7E-9C5F-0A1E2D3C4B5A")!

    public static func id(url: String, branch: String, prefix: String) -> UUID {
        uuidV5(namespace: namespace, name: Data("\(normalized(url))\n\(branch)\n\(prefix)".utf8))
    }

    /// The address as the same repository writes it: no surrounding space, no trailing slash or `.git`, lowercase.
    public static func normalized(_ url: String) -> String {
        var text = url.trimmingCharacters(in: .whitespacesAndNewlines).lowercased()
        while text.hasSuffix("/") { text.removeLast() }
        if text.hasSuffix(".git") { text.removeLast(4) }
        return text
    }

    /// RFC 4122 version 5: SHA-1 of the namespace and the name, with the version and variant bits set.
    static func uuidV5(namespace: UUID, name: Data) -> UUID {
        let space = withUnsafeBytes(of: namespace.uuid) { Data($0) }
        let hash = Array(Insecure.SHA1.hash(data: space + name))
        return UUID(
            uuid: (
                hash[0], hash[1], hash[2], hash[3], hash[4], hash[5],
                (hash[6] & 0x0F) | 0x50, hash[7],
                (hash[8] & 0x3F) | 0x80, hash[9],
                hash[10], hash[11], hash[12], hash[13], hash[14], hash[15]
            ))
    }
}

extension DeviceState {
    /// Replaces each active site whose id is not derived from its repository (ADR 0109). The old record is removed, so
    /// the removal syncs. A derived record that already exists is not duplicated. `moves` lists each old id and the
    /// id it moves to, so the clone folder can follow.
    public func migratingSiteIDs(now: Date) -> (state: DeviceState, moves: [(from: UUID, to: UUID)]) {
        var result = self
        var moves: [(from: UUID, to: UUID)] = []
        for site in activeSites {
            let derived = SiteIdentity.id(url: site.url, branch: site.branch, prefix: site.prefix)
            guard derived != site.id else { continue }
            var retired = site
            retired.removed = true
            retired.updatedAt = now
            result.upsert(retired)
            if !result.activeSites.contains(where: { $0.id == derived }) {
                result.upsert(
                    SyncedSite(
                        id: derived, name: site.name, url: site.url, liveURL: site.liveURL,
                        branch: site.branch, prefix: site.prefix, deployHost: site.deployHost,
                        deployProject: site.deployProject, updatedAt: now))
            }
            moves.append((from: site.id, to: derived))
        }
        return (result, moves)
    }
}
