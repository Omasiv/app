import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { PageHeader } from "../shell/PageHeader";
import { useWidth, WIDE } from "../shell/useWidth";
import { timeAgo } from "../drafts/Drafts";
import { errorText, type Bridge, type Collection, type DraftRef, type EntryList as List, type EntryRef, type EntrySummary } from "@pressroom/bridge";
import { ConflictDialog } from "./ConflictDialog";
import { PublishReview } from "./PublishReview";
import { useCommands } from "@pressroom/commands";
import { Badge } from "@pressroom/components";
import { applyQuery, EntryCard, entryTags, entryWarning, selectionRuns, recallList, rememberList, useSelection, ViewToggle, type EntryView, type Filters, type SortKey } from "./list";
import { SelectionBar } from "./list/SelectionBar";
import { DetailPanel } from "./list/DetailPanel";
import { FilterBar } from "./list/FilterBar";
import { BulkFlow, type BulkKind } from "./list/BulkFlow";
import { PublishMany } from "./PublishMany";

const PAGE = 200;
const message = errorText;

export interface EntryListProps {
  bridge: Bridge;
  siteId: string;
  collection: Collection;
  onOpen(ref: EntryRef): void;
  onNew(): void;
  /** How many entries the collection has, whenever the list loads (the sidebar shows it). */
  onCount?(n: number): void;
  /** Changes after each background sync: the list re-fetches in place (the filters stay). */
  generation?: number;
  term?: { field: string; value: string };
  /** The site's collections, for moving entries to another. */
  collections?: Collection[];
}

/** A collection's entries with filters, sort and a details panel. */
export function EntryList({ bridge, siteId, collection, onOpen, onNew, onCount, generation = 0, collections = [collection], term }: EntryListProps) {
  const key = `${siteId}:${collection.name}`;
  const [list, setList] = useState<List | null>(null);
  const [error, setError] = useState("");
  const [filters, setFilters] = useState<Filters>(() => recallList(key).filters);
  const [sort, setSort] = useState<SortKey>(() => recallList(key).sort);
  const [view, setView] = useState<EntryView>(() => recallList(key).view ?? "list");
  const [limit, setLimit] = useState(PAGE);
  const [detail, setDetail] = useState<string | null>(null);
  // null: follow the window (shown when wide); true/false: the user chose.
  const [paneChoice, setPaneChoice] = useState<boolean | null>(null);
  const wide = useWidth() >= WIDE;
  const [reviewing, setReviewing] = useState<DraftRef | null>(null);
  const [resolving, setResolving] = useState<DraftRef | null>(null);
  const [reload, setReload] = useState(0);
  // Publish N: the selected rows' drafts, found when the button is pressed.
  const notPublished = useRef<string[]>([]);
  const [many, setMany] = useState<{ drafts: DraftRef[]; skipped: Array<{ title: string; reason: string }> } | null>(null);
  const now = Date.now();

  useEffect(() => {
    let live = true;
    setError("");
    bridge.listEntries(siteId, collection.name).then((l) => { if (!live) return; setList(l); onCount?.(l.entries.length); }, (e) => live && setError(message(e)));
    return () => {
      live = false;
    };
  }, [bridge, siteId, collection.name, generation, reload]);
  // Another collection: its own filters, from the top.
  useEffect(() => {
    const m = recallList(key);
    setList(null);
    setFilters(m.filters);
    setSort(m.sort);
    setView(m.view ?? "list");
    setLimit(PAGE);
    setDetail(null);
  }, [key]);

  useEffect(() => {
    if (!term) return;
    setFilters({ text: "", states: [], fields: [{ name: term.field, value: term.value }] });
    setLimit(PAGE);
  }, [key, term?.field, term?.value]);

  const change = useCallback((f: Filters, s: SortKey) => {
    setFilters(f);
    setSort(s);
    setLimit(PAGE);
    rememberList(key, { filters: f, sort: s, view });
  }, [key, view]);
  const changeView = (v: EntryView) => {
    setView(v);
    rememberList(key, { filters, sort, view: v });
  };

  const rows = list?.entries ?? [];
  const shown = useMemo(() => applyQuery(rows, filters, sort), [rows, filters, sort]);
  const visible = useMemo(() => shown.slice(0, limit), [shown, limit]);
  // Rows picked for a bulk action; any change to what is shown starts the selection over.
  const sel = useSelection(shown, JSON.stringify([key, filters, sort]));
  const [bulk, setBulk] = useState<{ kind: BulkKind; rows: EntrySummary[] } | null>(null);
  // While a dialog is open the list's own shortcuts stand aside, so they cannot change what it applies to.
  const dialogOpen = !!bulk || !!many || !!reviewing || !!resolving;
  const startBulk = (kind: BulkKind) => setBulk({ kind, rows: shown.filter((e) => sel.has(e.ref.path)) });
  useCommands([
    { id: "list.select-all", title: "Select all entries", keys: "$mod+a", group: "Edit", enabled: !dialogOpen, run: () => sel.selectAll() },
    { id: "list.clear-selection", title: "Clear selection", keys: "Escape", group: "Edit", allowInInputs: true, enabled: sel.selected.size > 0 && !dialogOpen, run: () => sel.clear() },
  ]);
  const runs = selectionRuns(visible.map((e) => e.ref.path), sel.has);
  const hasDescription = collection.fields.some((f) => f.name === "description");
  const SORT_LABELS: Record<SortKey, string> = { date: "date", title: "title", state: "state" };
  const paneOn = paneChoice ?? wide;
  const focused = detail ? rows.find((e) => e.ref.path === detail) ?? (paneOn ? visible[0] : undefined) : paneOn ? visible[0] : undefined;

  // The draft behind a row, found when the user asks to review it.
  const review = async (e: EntrySummary) => {
    try {
      const d = (await bridge.listDrafts(siteId)).find((x) => x.draft.entry.path === e.ref.path);
      if (d) setReviewing(d.draft);
      else setError("This entry has no draft to publish.");
    } catch (err) {
      setError(message(err));
    }
  };

  const publishSelected = async () => {
    const chosen = shown.filter((e) => sel.has(e.ref.path));
    try {
      const drafts = await bridge.listDrafts(siteId);
      const found: DraftRef[] = [];
      const skipped: Array<{ title: string; reason: string }> = [];
      for (const e of chosen) {
        const d = e.hasDraft ? drafts.find((x) => x.draft.entry.path === e.ref.path) : undefined;
        if (d) found.push(d.draft);
        else skipped.push({ title: e.title, reason: "no draft to publish" });
      }
      if (found.length === 0) setError("None of the selected entries has a draft to publish.");
      else {
        notPublished.current = [];
        setMany({ drafts: found, skipped });
      }
    } catch (err) {
      setError(message(err));
    }
  };

  const title = collection.label || collection.name;
  return (
    <section aria-label={title}>
      <PageHeader
        title={title}
        info={list && <span className="pr-header-note" aria-label={`${list.entries.length} ${list.entries.length === 1 ? "entry" : "entries"}`}>{list.entries.length.toLocaleString("en-US")}</span>}
        actions={<>
          <ViewToggle value={view} onChange={changeView} />
          <button type="button" className="pr-pane-icon" aria-label="Detail panel" title="Show or hide the details pane" aria-pressed={!!focused} onClick={() => { setPaneChoice(!focused); if (focused) setDetail(null); }}>
            <svg viewBox="0 0 24 24" aria-hidden="true"><rect x="3" y="4" width="18" height="16" rx="3" /><path d="M15 4v16" /></svg>
          </button>
          <label className="pr-sort-icon" title="Sort">
            <svg viewBox="0 0 24 24" aria-hidden="true"><path d="M7 4v16M3 16l4 4 4-4M17 20V4M13 8l4-4 4 4" /></svg>
            <select aria-label="Sort by" value={sort} onChange={(e) => change(filters, e.target.value as SortKey)}>
              <option value="date">Sort: Date</option>
              <option value="title">Sort: Title</option>
              <option value="state">Sort: State</option>
            </select>
          </label>
          <button type="button" className="pr-primary" onClick={onNew}><svg viewBox="0 0 24 24" aria-hidden="true" className="pr-plus"><path d="M12 5v14M5 12h14" /></svg>New entry</button>
        </>}
      />
      {error && <p role="alert" className="pr-error">{error}</p>}
      {!list && !error && <p className="pr-status">Loading…</p>}
      {list && list.entries.length === 0 && (
        <div className="pr-empty">
          <p>No entries yet.</p>
          <button type="button" onClick={onNew}>New entry</button>
        </div>
      )}
      {list && list.entries.length > 0 && (
        <div className={focused ? "pr-list-layout pr-list-with-detail" : "pr-list-layout"}>
          <div>
            <FilterBar key={key} collection={collection} rows={rows} filters={filters} onFilters={(f) => change(f, sort)} />
            {list.truncated && <p className="pr-status">Showing the newest {list.entries.length.toLocaleString("en-US")} entries.</p>}
            {sel.selected.size > 0 && (
              <SelectionBar
                count={sel.selected.size} busy={!!bulk}
                onTag={() => startBulk("tag")} onMove={() => startBulk("move")} onSetField={() => startBulk("set")}
                onDelete={() => startBulk("delete")} onPublish={() => void publishSelected()} onClear={sel.clear}
              />
            )}
            <div className={view === "cards" ? "pr-list-cards" : "pr-list-module"}>
            <p className="pr-list-line">
              <span>Sorted by {SORT_LABELS[sort]} · <span className="pr-path">{collection.path}</span></span>
              <span>{shown.length.toLocaleString("en-US")} of {rows.length.toLocaleString("en-US")}</span>
            </p>
            {view === "cards" ? (
              <ul className="pr-cards" aria-label="Entries">
                {visible.map((e) => (
                  <li key={e.ref.path} className="pr-card-cell">
                    <input type="checkbox" aria-label={`Select ${e.title}`} checked={sel.has(e.ref.path)} onChange={() => {}} onClick={(ev) => sel.toggle(e.ref.path, { range: ev.shiftKey })} />
                    <EntryCard entry={e} selected={sel.has(e.ref.path)} onOpen={() => onOpen(e.ref)} />
                    <button type="button" className="pr-card-details" aria-pressed={detail === e.ref.path} onClick={() => setDetail(detail === e.ref.path ? null : e.ref.path)}>Details</button>
                  </li>
                ))}
              </ul>
            ) : (
              <ul className="pr-entries" aria-label="Entries">
                {visible.map((e, i) => (
                  <li
                    key={e.ref.path}
                    className={`pr-draft-row${runs[i] ? ` pr-sel pr-sel-${runs[i]}` : ""}${detail === e.ref.path ? " pr-focus-row" : ""}`}
                    onClick={(ev) => {
                      // A click on the row, not on its checkbox or title, shows its details.
                      if ((ev.target as HTMLElement).closest("input, .pr-row-open")) return;
                      setDetail(detail === e.ref.path ? null : e.ref.path);
                    }}
                  >
                    <input type="checkbox" aria-label={`Select ${e.title}`} checked={sel.has(e.ref.path)} onChange={() => {}} onClick={(ev) => sel.toggle(e.ref.path, { range: ev.shiftKey })} />
                    <button type="button" className="pr-row-open" onClick={() => onOpen(e.ref)}>
                      <span className="pr-entry-main">
                        <span className="pr-entry-title" data-title>
                          {e.title}
                          {entryWarning(e, hasDescription) && (
                            <svg className="pr-warn-icon" viewBox="0 0 24 24" role="img" aria-label={entryWarning(e, hasDescription)}><path d="M12 3l10 18H2z" /><path d="M12 10v4M12 17.5v.5" /></svg>
                          )}
                        </span>
                        <span className="pr-path">{e.slug}</span>
                      </span>
                    </button>
                    <span className="pr-row-state">
                      {e.pending === "delete" ? <Badge state="error">Deleting</Badge>
                        : e.pending === "move" ? <Badge state="warn">Moving</Badge>
                        : e.draftOnly ? <Badge state="new">New</Badge> : e.hasDraft ? <Badge state="draft">Draft</Badge> : null}
                    </span>
                    <span className="pr-entry-date pr-row-date">{e.date}</span>
                    <span className="pr-row-tags">{entryTags(e).map((t) => <span key={t} className="pr-badge">{t}</span>)}</span>
                    <span className="pr-entry-date pr-row-saved">{e.editedAt ? `saved ${timeAgo(e.editedAt, now)}` : ""}</span>
                    {/* Reachable by keyboard; a mouse user clicks the row instead. */}
                    <button type="button" className="pr-row-kb" aria-pressed={detail === e.ref.path} onClick={() => setDetail(detail === e.ref.path ? null : e.ref.path)}>Details</button>
                  </li>
                ))}
              </ul>
            )}
            </div>
            {shown.length === 0 && <p className="pr-status">No entries match.</p>}
            {shown.length > limit && (
              <button type="button" onClick={() => setLimit(limit + PAGE)}>Show {Math.min(PAGE, shown.length - limit)} more</button>
            )}
          </div>
          {focused && (
            <DetailPanel
              entry={focused} collection={collection}
              onOpen={() => onOpen(focused.ref)} onReview={() => void review(focused)} onClose={() => { setDetail(null); setPaneChoice(false); }}
            />
          )}
        </div>
      )}
      {many && (
        <PublishMany
          bridge={bridge} siteId={siteId} drafts={many.drafts} skipped={many.skipped}
          onClose={() => {
            setMany(null);
            sel.keepOnly(notPublished.current);
            setReload((n) => n + 1);
          }}
          onPublished={(failed) => {
            notPublished.current = failed;
            setReload((n) => n + 1);
          }}
        />
      )}
      {bulk && (
        <BulkFlow
          kind={bulk.kind} rows={bulk.rows} collection={collection} collections={collections}
          bridge={bridge} siteId={siteId}
          onClose={(failed) => {
            setBulk(null);
            if (failed) {
              sel.keepOnly(failed);
              setReload((n) => n + 1);
            }
          }}
        />
      )}
      {reviewing && (
        <PublishReview
          bridge={bridge} siteId={siteId} draft={reviewing}
          onClose={() => {
            setReviewing(null);
            setReload((n) => n + 1);
          }}
          onOpenEntry={(r) => onOpen(r)}
          onPublished={() => setReload((n) => n + 1)}
          onQueued={() => setReload((n) => n + 1)}
          onConflict={() => setResolving(reviewing)}
        />
      )}
      {resolving && (
        <ConflictDialog
          bridge={bridge} siteId={siteId} draft={resolving}
          onCancel={() => setResolving(null)}
          onResolved={() => {
            setResolving(null);
            setReload((n) => n + 1);
          }}
        />
      )}
    </section>
  );
}
