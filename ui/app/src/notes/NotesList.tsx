import {
  Badge,
  Button,
  Card,
  CardGrid,
  Chip,
  Notice,
  RowButton,
  SearchPill,
  Segmented,
  Select,
} from "@pressroom/components";
import { useCommands } from "@pressroom/commands";
import {
  errorText,
  type Bridge,
  type LibraryNote,
  type NoteDiagnostic,
  type NoteSummary,
} from "@pressroom/bridge";
import { useEffect, useMemo, useRef, useState } from "react";
import { whenText } from "../library/badges";
import { libraryChanged } from "../library/changed";
import { excerptOf } from "./excerpt";

type Sort = "updated" | "created" | "title";
type View = "rows" | "cards";

/** The notes in the order asked: latest change, newest, or by title. */
export function sortNotes<T extends NoteSummary>(notes: T[], sort: Sort): T[] {
  const by: Record<Sort, (a: T, b: T) => number> = {
    updated: (a, b) => (a.updated < b.updated ? 1 : a.updated > b.updated ? -1 : 0),
    created: (a, b) => (a.created < b.created ? 1 : a.created > b.created ? -1 : 0),
    title: (a, b) => a.title.localeCompare(b.title),
  };
  return [...notes].sort((a, b) => by[sort](a, b) || a.title.localeCompare(b.title));
}

const VIEW_KEY = "pr-notes-view";
function loadView(): View {
  try {
    return localStorage.getItem(VIEW_KEY) === "cards" ? "cards" : "rows";
  } catch {
    return "rows";
  }
}

const RowsIcon = () => (
  <svg
    viewBox="0 0 16 16"
    width="16"
    height="16"
    fill="none"
    stroke="currentColor"
    strokeWidth="1.5"
    strokeLinecap="round"
    aria-hidden="true"
  >
    <path d="M2.5 4h11M2.5 8h11M2.5 12h11" />
  </svg>
);
const CardsIcon = () => (
  <svg
    viewBox="0 0 16 16"
    width="16"
    height="16"
    fill="none"
    stroke="currentColor"
    strokeWidth="1.5"
    strokeLinejoin="round"
    aria-hidden="true"
  >
    <rect x="2.5" y="2.5" width="4.5" height="4.5" rx="1" />
    <rect x="9" y="2.5" width="4.5" height="4.5" rx="1" />
    <rect x="2.5" y="9" width="4.5" height="4.5" rx="1" />
    <rect x="9" y="9" width="4.5" height="4.5" rx="1" />
  </svg>
);

/** What a note shows in a row or card: title, tags, a short excerpt and when it changed. */
function NoteFacts({ note }: { note: LibraryNote }) {
  const excerpt = excerptOf(note.body);
  return (
    <>
      <strong className="pr-card-title">{note.title}</strong>
      {note.tags.length > 0 && (
        <span className="pr-note-tags">
          {note.tags.map((t) => (
            <Badge key={t} state="neutral">
              {t}
            </Badge>
          ))}
        </span>
      )}
      {excerpt && <span className="pr-note-excerpt">{excerpt}</span>}
      <span className="pr-card-line">{whenText(note.updated)}</span>
    </>
  );
}

export function NotesList({
  bridge,
  noteId,
  onOpen: openNote,
}: {
  bridge: Bridge;
  noteId?: string;
  onOpen(id?: string): void;
}) {
  // One open per press: a click and the Enter command can both arrive for the same note.
  const lastOpen = useRef({ id: "", at: 0 });
  const onOpen = (id?: string) => {
    const now = Date.now();
    if (id && lastOpen.current.id === id && now - lastOpen.current.at < 400) return;
    lastOpen.current = { id: id ?? "", at: now };
    openNote(id);
  };
  const [notes, setNotes] = useState<LibraryNote[]>([]);
  const [diagnostics, setDiagnostics] = useState<NoteDiagnostic[]>([]);
  const [query, setQuery] = useState("");
  const [tags, setTags] = useState<string[]>([]);
  const [sort, setSort] = useState<Sort>("updated");
  const [view, setView] = useState<View>(loadView);
  const [active, setActive] = useState(-1);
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
  const allTags = useMemo(() => [...new Set(notes.flatMap((n) => n.tags))].sort(), [notes]);
  const shown = useMemo(() => {
    const term = query.trim().toLocaleLowerCase();
    return sortNotes(
      notes.filter(
        (n) =>
          tags.every((t) => n.tags.includes(t)) &&
          (!term ||
            `${n.title}\n${n.body}\n${n.tags.join(" ")}`.toLocaleLowerCase().includes(term)),
      ),
      sort,
    );
  }, [notes, query, tags, sort]);
  const chooseView = (v: View) => {
    setView(v);
    try {
      localStorage.setItem(VIEW_KEY, v);
    } catch {
      /* kept for this session only */
    }
  };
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

  // Up and down move through the list, Enter opens: through the command registry, which leaves
  // typing in the search box alone.
  const move = (by: number) =>
    setActive((i) => (shown.length ? Math.min(shown.length - 1, Math.max(0, i + by)) : -1));
  useEffect(() => setActive(-1), [query, tags, sort]);
  useCommands([
    { id: "notes.next", title: "Next note", keys: "ArrowDown", palette: false, run: () => move(1) },
    {
      id: "notes.previous",
      title: "Previous note",
      keys: "ArrowUp",
      palette: false,
      run: () => move(-1),
    },
    {
      id: "notes.open-active",
      title: "Open note",
      keys: "Enter",
      palette: false,
      enabled: active >= 0 && !!shown[active],
      run: () => {
        // A focused row is a button that Enter also clicks: it opens that note, and the guard in
        // onOpen makes the click and this command one open.
        const focused = document.activeElement?.closest("[data-note-id]");
        const id = focused?.getAttribute("data-note-id") ?? shown[active]?.id;
        if (id) onOpen(id);
      },
    },
  ]);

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
      {notes.length > 0 && (
        <div className="pr-notes-tools">
          <SearchPill label="Search notes" value={query} onChange={setQuery} />
          <Select
            label="Filter by tag"
            bare
            size="pill"
            value=""
            onChange={(t) => t && setTags((all) => (all.includes(t) ? all : [...all, t]))}
            options={[
              { value: "", label: "Add a tag filter" },
              ...allTags.filter((t) => !tags.includes(t)).map((t) => ({ value: t, label: t })),
            ]}
          />
          <Select
            label="Sort notes"
            bare
            size="pill"
            value={sort}
            onChange={(v) => setSort(v as Sort)}
            options={[
              { value: "updated", label: "Recently updated" },
              { value: "created", label: "Newest" },
              { value: "title", label: "Title" },
            ]}
          />
          <Segmented<View>
            compact
            tall
            label="View"
            value={view}
            onChange={chooseView}
            options={[
              { value: "rows", label: "Rows", icon: <RowsIcon />, iconOnly: true },
              { value: "cards", label: "Cards", icon: <CardsIcon />, iconOnly: true },
            ]}
          />
          <Button size="pill" variant="primary" onPress={() => void create()}>
            New note
          </Button>
        </div>
      )}
      {tags.length > 0 && (
        <div className="pr-notes-chips" role="group" aria-label="Tag filters">
          {tags.map((t) => (
            <Chip
              key={t}
              check
              pressed
              onPress={() => setTags((all) => all.filter((x) => x !== t))}
            >
              {t}
            </Chip>
          ))}
        </div>
      )}
      {loaded && shown.length && view === "cards" ? (
        <div className="pr-notes-cards">
          <CardGrid label="Notes list">
            {shown.map((n, i) => (
              <Card
                key={n.id}
                openLabel={`Open ${n.title}`}
                onOpen={() => onOpen(n.id)}
                selected={i === active || n.id === noteId}
              >
                <NoteFacts note={n} />
              </Card>
            ))}
          </CardGrid>
        </div>
      ) : loaded && shown.length ? (
        <ul aria-label="Notes list" className="pr-notes-list">
          {shown.map((n, i) => (
            <li
              key={n.id}
              data-note-id={n.id}
              className={i === active ? "pr-note-active" : undefined}
            >
              <RowButton
                selected={n.id === noteId || i === active}
                align="top"
                onPress={() => onOpen(n.id)}
              >
                <span className="pr-note-row">
                  <NoteFacts note={n} />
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
          {notes.length > 0 ? (
            <Button
              onPress={() => {
                setQuery("");
                setTags([]);
              }}
            >
              Clear search and tags
            </Button>
          ) : (
            <Button variant="primary" onPress={() => void create()}>
              Create a note
            </Button>
          )}
        </section>
      ) : null}
    </section>
  );
}
