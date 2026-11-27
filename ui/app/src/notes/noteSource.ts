import type { Bridge, LibraryNote } from "@pressroom/bridge";
import type { ReferenceSource } from "@pressroom/editor";

export type NoteLink = { kind: "note"; id: string } | { kind: "saved"; id: string };

/** Markdown destination inserted by the Reference picker for a Library note. */
export function noteReferencePath(id: string, fromScratchpad: boolean): string {
  return fromScratchpad ? `notes/${encodeURIComponent(id)}.md` : `${encodeURIComponent(id)}.md`;
}

/** Resolve a relative note/saved-item path against the document that contains the link. */
export function resolveNoteLink(path: string, source: "scratchpad" | LibraryNote): NoteLink | null {
  let clean: string;
  try {
    clean = decodeURIComponent(path.split(/[?#]/, 1)[0]).replace(/^\.\//, "");
  } catch {
    return null;
  }
  if (clean.startsWith("/") || clean.includes("..") || clean.includes("\\")) return null;
  const match = /^(?:notes\/)?([a-z0-9-]+)\.md$/i.exec(clean);
  if (match) return { kind: "note", id: match[1] };
  const saved = /^saved\/([a-z0-9-]+)(?:\/.*)?$/i.exec(clean);
  if (saved) return { kind: "saved", id: saved[1] };
  // Note-to-note references are in the same directory; scratchpad references use notes/.
  void source;
  return null;
}

/** Notes and saved items in the app's Markdown reference picker. */
export function noteReferences(
  bridge: Bridge,
  source: "scratchpad" | LibraryNote,
): ReferenceSource {
  return {
    async list() {
      const [notes, saved] = await Promise.all([bridge.listNotes(), bridge.listSaved()]);
      const fromScratchpad = source === "scratchpad";
      return [
        ...notes.notes.map((note) => ({
          id: `note:${note.id}`,
          title: note.title,
          url: noteReferencePath(note.id, fromScratchpad),
          site: "Library note",
        })),
        ...saved.map((item) => ({
          id: `saved:${item.id}`,
          title: item.title,
          url: `saved/${encodeURIComponent(item.id)}/index.md`,
          site: item.site,
        })),
      ];
    },
    async copy(id) {
      if (id.startsWith("note:"))
        return { text: (await bridge.getNote(id.slice(5))).body, highlights: [] };
      const item = await bridge.getSaved(id.replace(/^saved:/, ""));
      return { text: item.copyText, highlights: item.highlightList.map((h) => h.text) };
    },
  };
}
