import Foundation

/// What changed between an earlier version of a post and the post as it is now (ADR 0222).
enum PostChanges {
    enum Line: Equatable {
        case same(String)
        case added(String)
        case removed(String)
        /// Unchanged lines that are not shown.
        case gap(Int)
    }

    struct Field: Equatable, Identifiable {
        let name: String
        let was: String
        let now: String
        var id: String { name }
    }

    /// The lines removed and added since `old`, with `context` unchanged lines round each change; empty when none changed.
    static func lines(from old: String, to now: String, context: Int = 2) -> [Line] {
        let (was, new) = (old.components(separatedBy: "\n"), now.components(separatedBy: "\n"))
        var (removed, added) = (Set<Int>(), Set<Int>())
        for change in new.difference(from: was) {
            switch change {
            case .remove(let at, _, _): removed.insert(at)
            case .insert(let at, _, _): added.insert(at)
            }
        }
        guard !removed.isEmpty || !added.isEmpty else { return [] }
        var all: [Line] = []
        var (i, j) = (0, 0)
        while i < was.count || j < new.count {
            if removed.contains(i) {
                all.append(.removed(was[i]))
                i += 1
            } else if added.contains(j) {
                all.append(.added(new[j]))
                j += 1
            } else {
                all.append(.same(new[j]))
                i += 1
                j += 1
            }
        }
        var near = Set<Int>()
        for (at, line) in all.enumerated() {
            if case .same = line { continue }
            near.formUnion(max(0, at - context)...min(all.count - 1, at + context))
        }
        var out: [Line] = []
        var hidden = 0
        for (at, line) in all.enumerated() {
            if near.contains(at) {
                if hidden > 0 { out.append(.gap(hidden)) }
                hidden = 0
                out.append(line)
            } else {
                hidden += 1
            }
        }
        if hidden > 0 { out.append(.gap(hidden)) }
        return out
    }

    /// The fields whose values differ, by name. A field named body is the text, which `lines` compares.
    static func fields(from old: [String: Any], to now: [String: Any]) -> [Field] {
        Set(old.keys).union(now.keys).subtracting(["body"]).sorted().compactMap { name in
            let (was, new) = (PostField.text(old[name]), PostField.text(now[name]))
            return was == new ? nil : Field(name: name, was: was, now: new)
        }
    }
}
