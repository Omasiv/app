import { Button, Notice } from "@pressroom/components";
import {
  errorText,
  type Bridge,
  type LibraryNote,
  type NoteDiagnostic,
  type NoteSummary,
} from "@pressroom/bridge";
import { useEffect, useMemo, useState } from "react";
import { PageHeader } from "../shell/PageHeader";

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
  const reload = async () => {
    try {
      const list = await bridge.listNotes();
      setDiagnostics(list.diagnostics);
      setNotes(await Promise.all(list.notes.map((note: NoteSummary) => bridge.getNote(note.id))));
      setError("");
    } catch (e) {
      setError(errorText(e));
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
      setNotes((all) => [note, ...all]);
      onOpen(note.id);
    } catch (e) {
      setError(errorText(e));
    }
  };
  return (
    <section className="pr-notes" aria-label="Library notes">
      <PageHeader
        title="Notes"
        actions={
          <Button variant="primary" onPress={() => void create()}>
            New note
          </Button>
        }
      />
      {error && <Notice kind="error">{error}</Notice>}
      {diagnostics.map((d) => (
        <Notice key={d.path} kind="error">
          <strong>{d.path}</strong>: {d.message}
        </Notice>
      ))}
      <div className="pr-notes-tools">
        <label>
          Search notes
          <input
            aria-label="Search notes"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
          />
        </label>
        <label>
          Filter by tag
          <select aria-label="Filter by tag" value={tag} onChange={(e) => setTag(e.target.value)}>
            <option value="">All tags</option>
            {tags.map((t) => (
              <option key={t}>{t}</option>
            ))}
          </select>
        </label>
        <Button onPress={() => onOpen()}>All notes</Button>
      </div>
      {shown.length ? (
        <ul aria-label="Notes list" className="pr-notes-list">
          {shown.map((n) => (
            <li key={n.id}>
              <button
                type="button"
                aria-current={n.id === noteId ? "page" : undefined}
                onClick={() => onOpen(n.id)}
              >
                <strong>{n.title}</strong>
                <span>{n.tags.join(" · ")}</span>
                <small>{n.body.slice(0, 180).replace(/\s+/g, " ")}</small>
              </button>
            </li>
          ))}
        </ul>
      ) : (
        <section className="pr-start">
          <h2>{notes.length ? "No matching notes" : "No notes yet"}</h2>
          <p>
            {notes.length
              ? "Try another search or tag."
              : "Create a note to keep research and ideas with your saved reading."}
          </p>
          {!notes.length && (
            <Button variant="primary" onPress={() => void create()}>
              Create a note
            </Button>
          )}
        </section>
      )}
    </section>
  );
}
