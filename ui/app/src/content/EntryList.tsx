import { useEffect, useMemo, useState } from "react";
import { PageHeader } from "../shell/PageHeader";
import type { Bridge, Collection, EntryList as List, EntryRef } from "@pressroom/bridge";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

export interface EntryListProps {
  bridge: Bridge;
  siteId: string;
  collection: Collection;
  onOpen(ref: EntryRef): void;
  onNew(): void;
  /** Changes after each background sync: the list re-fetches in place (the filter stays). */
  generation?: number;
}

/** A collection's entries, newest first, with a filter. */
export function EntryList({ bridge, siteId, collection, onOpen, onNew, generation = 0 }: EntryListProps) {
  const [list, setList] = useState<List | null>(null);
  const [error, setError] = useState("");
  const [filter, setFilter] = useState("");

  useEffect(() => {
    let live = true;
    setError("");
    bridge.listEntries(siteId, collection.name).then((l) => live && setList(l), (e) => live && setError(message(e)));
    return () => {
      live = false;
    };
  }, [bridge, siteId, collection.name, generation]);
  useEffect(() => setList(null), [siteId, collection.name]);

  const shown = useMemo(() => {
    const q = filter.trim().toLowerCase();
    const all = list?.entries ?? [];
    return q ? all.filter((e) => e.title.toLowerCase().includes(q) || e.slug.toLowerCase().includes(q)) : all;
  }, [list, filter]);

  const title = collection.label || collection.name;
  return (
    <section aria-label={title}>
      <PageHeader
        title={title}
        info={list && <span className="pr-header-note">{list.entries.length.toLocaleString("en-US")} {list.entries.length === 1 ? "entry" : "entries"}</span>}
        actions={<button type="button" className="pr-primary" onClick={onNew}>New entry</button>}
      />
      {error && (
        <p role="alert" className="pr-error">{error}</p>
      )}
      {!list && !error && <p className="pr-status">Loading…</p>}
      {list && list.entries.length === 0 && (
        <div className="pr-empty">
          <p>No entries yet.</p>
          <button type="button" onClick={onNew}>New entry</button>
        </div>
      )}
      {list && list.entries.length > 0 && (
        <>
          <label className="pr-field">
            <span>Filter entries</span>
            <input type="search" value={filter} onChange={(e) => setFilter(e.target.value)} />
          </label>
          {list.truncated && (
            <p className="pr-status">Showing the newest {list.entries.length.toLocaleString("en-US")} entries.</p>
          )}
          <ul className="pr-entries" aria-label="Entries">
            {shown.map((e) => (
              <li key={e.ref.path}>
                <button type="button" onClick={() => onOpen(e.ref)}>
                  <span className="pr-entry-title">{e.title}</span>
                  {e.pending === "delete" ? <span className="pr-badge pr-badge-danger">Deleting</span>
                    : e.pending === "move" ? <span className="pr-badge">Moving</span>
                    : e.draftOnly ? <span className="pr-badge">New</span> : e.hasDraft ? <span className="pr-badge">Draft</span> : null}
                  <span className="pr-entry-date">{e.date}</span>
                </button>
              </li>
            ))}
          </ul>
          {shown.length === 0 && <p className="pr-status">No entries match.</p>}
        </>
      )}
    </section>
  );
}
