import { Button, Notice, RowButton, SearchPill, Select } from "@pressroom/components";
import {
  errorText,
  type Bridge,
  type LibraryNote,
  type NoteDiagnostic,
  type NoteSummary,
} from "@pressroom/bridge";
import { useEffect, useMemo, useState } from "react";
import { libraryChanged } from "../library/changed";

export function NotesList({
  bridge,
  noteId,
  onOpen,
}: {
  bridge: Bridge;
  noteId?: string;
  onOpen(id?: string): void;
}) {
  const [notes, setNotes] = useState<LibraryNote[]>([]);
  const [diagnostics, setDiagnostics] = useState<NoteDiagnostic[]>([]);
  const [query, setQuery] = useState("");
  const [tag, setTag] = useState("");
  const [error, setError] = useState("");
  const [loaded, setLoaded] = useState(false);
  const reload = async () => {
    try {
      const list = await bridge.listNotes();
      setDiagnostics(list.diagnostics);
      setNotes(await Promise.all(list.notes.map((note: NoteSummary) => bridge.getNote(note.id))));
      setError("");
    } catch (e) {
      setError(errorText(e));
    } finally {
      setLoaded(true);
    }
  };
  useEffect(() => {
    void reload();
  }, [bridge]);
  const tags = useMemo(() => [...new Set(notes.flatMap((n) => n.tags))].sort(), [notes]);
  const shown = useMemo(() => {
    const term = query.trim().toLocaleLowerCase();
    return notes.filter(
      (n) =>
        (!tag || n.tags.includes(tag)) &&
        (!term || `${n.title}\n${n.body}\n${n.tags.join(" ")}`.toLocaleLowerCase().includes(term)),
    );
  }, [notes, query, tag]);
  const create = async () => {
    try {
      const note = await bridge.createNote({ title: "Untitled note" });
      libraryChanged();
      setNotes((all) => [note, ...all]);
      onOpen(note.id);
    } catch (e) {
      setError(errorText(e));
    }
  };
  return (
    <section className="pr-notes" aria-label="Library notes">
      {error && (
        <Notice kind="error">
          {error} <Button onPress={() => void reload()}>Retry</Button>
        </Notice>
      )}
      {!loaded && <p className="pr-status">Loading notes…</p>}
      {diagnostics.map((d) => (
        <Notice key={d.path} kind="error">
          <strong>{d.path}</strong>: {d.message}
        </Notice>
      ))}
      <div className="pr-notes-tools">
        <SearchPill label="Search notes" value={query} onChange={setQuery} />
        <Select
          label="Filter by tag"
          bare
          size="pill"
          value={tag}
          onChange={setTag}
          options={[{ value: "", label: "All tags" }, ...tags.map((t) => ({ value: t, label: t }))]}
        />
        {notes.length > 0 && (
          <Button size="small" variant="primary" onPress={() => void create()}>
            New note
          </Button>
        )}
      </div>
      {loaded && shown.length ? (
        <ul aria-label="Notes list" className="pr-notes-list">
          {shown.map((n) => (
            <li key={n.id}>
              <RowButton selected={n.id === noteId} align="top" onPress={() => onOpen(n.id)}>
                <span className="pr-note-row">
                  <strong>{n.title}</strong>
                  <span>{n.tags.join(" · ")}</span>
                  <small>{n.body.slice(0, 180).replace(/\s+/g, " ")}</small>
                </span>
              </RowButton>
            </li>
          ))}
        </ul>
      ) : loaded ? (
        <section className="pr-start pr-note-empty">
          <h2>{notes.length ? "No matching notes" : "No notes yet"}</h2>
          <p>
            {notes.length
              ? "Try another search or tag."
              : "Create a note to keep research and ideas with your saved reading."}
          </p>
          {!notes.length && (
            <Button size="small" variant="primary" onPress={() => void create()}>
              Create a note
            </Button>
          )}
        </section>
      ) : null}
    </section>
  );
}
