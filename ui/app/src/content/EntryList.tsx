import { Badge, Button, CheckboxGroup, Notice, Select, Tooltip } from "@pressroom/components";
import { fileName } from "./list/fileName";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { PageHeader } from "../shell/PageHeader";
import { timeAgo } from "../drafts/Drafts";
import {
  errorText,
  type Bridge,
  type Collection,
  type DraftRef,
  type EntryList as List,
  type EntryRef,
  type CrossDest,
  type EntrySummary,
} from "@pressroom/bridge";
import { useCommands } from "@pressroom/commands";
import {
  applyQuery,
  EntryCard,
  entryTags,
  entryWarning,
  selectionRuns,
  recallList,
  rememberList,
  useSelection,
  ViewToggle,
  type EntryView,
  type Filters,
  type SortKey,
} from "./list";
import { SelectionBar } from "./list/SelectionBar";
import { FilterBar } from "./list/FilterBar";
import { BulkFlow, type BulkKind } from "./list/BulkFlow";
import { PublishMany } from "./PublishMany";
import { BulkReview, OutboxDialog, OutboxPill, useOutbox } from "../outbox";
import { Skeleton } from "../loading";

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

/** A collection's entries with filters, sort and bulk actions. */
export function EntryList({
  bridge,
  siteId,
  collection,
  onOpen,
  onNew,
  onCount,
  generation = 0,
  collections = [collection],
  term,
}: EntryListProps) {
  const key = `${siteId}:${collection.name}`;
  // The last list shows at once (even after a restart); the fresh one replaces it when read.
  const [list, setList] = useState<List | null>(() => recallEntries(key));
  const [error, setError] = useState("");
  const [filters, setFilters] = useState<Filters>(() => recallList(key).filters);
  const [sort, setSort] = useState<SortKey>(() => recallList(key).sort);
  const [view, setView] = useState<EntryView>(() => recallList(key).view ?? "list");
  const [limit, setLimit] = useState(PAGE);
  const [reload, setReload] = useState(0);
  // Publish N: the selected rows' drafts, found when the button is pressed.
  const notPublished = useRef<string[]>([]);
  const [many, setMany] = useState<{
    drafts: DraftRef[];
    skipped: Array<{ title: string; reason: string }>;
  } | null>(null);
  const now = Date.now();
  // Cross-post statuses by path, the Outbox, and what the list is filtered to.
  const [cross, setCross] = useState<Record<string, CrossDest[]>>({});
  const [crossing, setCrossing] = useState<EntryRef[] | null>(null);
  const [outboxOpen, setOutboxOpen] = useState(false);
  const outbox = useOutbox(bridge, siteId, () => setReload((n) => n + 1));

  useEffect(() => {
    let live = true;
    setError("");
    bridge.listEntries(siteId, collection.name).then(
      (l) => {
        if (!live) return;
        setList(l);
        keepEntries(key, l);
        onCount?.(l.entries.length);
      },
      (e) => live && setError(message(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, collection.name, generation, reload]);
  useEffect(() => {
    let live = true;
    bridge.listCrosspostStatus(siteId, collection.name).then(
      (r) => live && setCross(r),
      () => live && setCross({}),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, collection.name, generation, reload]);
  // Another collection: its own filters, from the top.
  useEffect(() => {
    const m = recallList(key);
    setList(recallEntries(key));
    setFilters(m.filters);
    setSort(m.sort);
    setView(m.view ?? "list");
    setLimit(PAGE);
  }, [key]);

  useEffect(() => {
    if (!term) return;
    setFilters({ text: "", states: [], fields: [{ name: term.field, value: term.value }] });
    setLimit(PAGE);
  }, [key, term?.field, term?.value]);

  const change = useCallback(
    (f: Filters, s: SortKey) => {
      setFilters(f);
      setSort(s);
      setLimit(PAGE);
      rememberList(key, { filters: f, sort: s, view });
    },
    [key, view],
  );
  const changeView = (v: EntryView) => {
    setView(v);
    rememberList(key, { filters, sort, view: v });
  };

  const rows = list?.entries ?? [];
  const shown = useMemo(() => applyQuery(rows, filters, sort), [rows, filters, sort]);
  const visible = useMemo(() => shown.slice(0, limit), [shown, limit]);
  // Rows picked for a bulk action; any change to what is shown starts the selection over.
  const sel = useSelection(shown, JSON.stringify([key, filters, sort]));
  // The row checkboxes: shift-click selects a range from the row clicked last (CheckboxGroup).
  const boxGroup = {
    "aria-label": "Entry selection",
    items: visible.map((e) => ({ id: e.ref.path, label: `Select ${e.title}` })),
    value: [...sel.selected],
    onChange: sel.set,
    anchor: sel.anchor,
  };
  const [bulk, setBulk] = useState<{ kind: BulkKind; rows: EntrySummary[] } | null>(null);
  // While a dialog is open the list's own shortcuts stand aside, so they cannot change what it applies to.
  const dialogOpen = !!bulk || !!many || !!crossing || outboxOpen;
  // The destinations any entry here has, for a bulk skip to name.
  const crossDests = useMemo(() => {
    const m = new Map<string, string>();
    for (const l of Object.values(cross)) for (const d of l) m.set(d.id, d.name);
    return [...m].map(([id, name]) => ({ id, name }));
  }, [cross]);
  const startBulk = (kind: BulkKind) =>
    setBulk({ kind, rows: shown.filter((e) => sel.has(e.ref.path)) });
  useCommands([
    {
      id: "list.cross-post-selected",
      title: "Cross-post selected…",
      group: "Edit",
      enabled: sel.selected.size > 0 && !dialogOpen && Object.keys(cross).length > 0,
      run: () => setCrossing(shown.filter((e) => sel.has(e.ref.path)).map((e) => e.ref)),
    },
    {
      id: "list.skip-cross-post-selected",
      title: "Skip cross-post on selected…",
      group: "Edit",
      enabled: sel.selected.size > 0 && !dialogOpen && Object.keys(cross).length > 0,
      run: () => startBulk("crossskip"),
    },
    {
      id: "list.select-all",
      title: "Select all entries",
      keys: "$mod+a",
      group: "Edit",
      enabled: !dialogOpen,
      run: () => sel.selectAll(),
    },
    {
      id: "list.clear-selection",
      title: "Clear selection",
      keys: "Escape",
      group: "Edit",
      allowInInputs: true,
      enabled: sel.selected.size > 0 && !dialogOpen,
      run: () => sel.clear(),
    },
  ]);
  const runs = selectionRuns(
    visible.map((e) => e.ref.path),
    sel.has,
  );
  const hasDescription = collection.fields.some((f) => f.name === "description");
  const SORT_LABELS: Record<SortKey, string> = { date: "date", title: "title", state: "state" };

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

  // The filter bar scrolls up under the header with the list; once it's gone, a floating pill
  // brings it back.
  const barRef = useRef<HTMLDivElement>(null);
  const [barGone, setBarGone] = useState(false);
  const hasList = !!list && list.entries.length > 0;
  useEffect(() => {
    const el = barRef.current;
    const root = el?.closest<HTMLElement>(".pr-main") ?? null;
    if (!el || typeof IntersectionObserver === "undefined") return;
    const io = new IntersectionObserver(([e]) => setBarGone(!e.isIntersecting), {
      root,
      rootMargin: "-56px 0px 0px 0px", // the header covers the top 56px
    });
    io.observe(el);
    return () => io.disconnect();
  }, [hasList]);

  const title = collection.label || collection.name;
  return (
    <section aria-label={title}>
      <PageHeader
        title={title}
        info={
          list && (
            <span
              className="pr-header-note"
              aria-label={`${list.entries.length} ${list.entries.length === 1 ? "entry" : "entries"}`}
            >
              {list.entries.length.toLocaleString("en-US")}
            </span>
          )
        }
        actions={
          <>
            <OutboxPill
              state={outbox.state}
              always={Object.keys(cross).length > 0}
              onOpen={() => setOutboxOpen(true)}
            />
            <ViewToggle value={view} onChange={changeView} />
            <Select
              bare
              size="small"
              label="Sort by"
              value={sort}
              onChange={(v) => change(filters, v as SortKey)}
              options={[
                { value: "date", label: "Sort: Date" },
                { value: "title", label: "Sort: Title" },
                { value: "state", label: "Sort: State" },
              ]}
            />
            <Button
              variant="primary"
              onPress={onNew}
              icon={
                <svg viewBox="0 0 24 24" aria-hidden="true" className="pr-plus">
                  <path d="M12 5v14M5 12h14" />
                </svg>
              }
            >
              New entry
            </Button>
          </>
        }
      />
      {error && <Notice kind="error">{error}</Notice>}
      {!list && !error && (
        <div className="pr-list-skel" role="status" aria-label="Loading entries">
          {[0, 1, 2, 3, 4, 5].map((i) => (
            <div key={i} className="pr-list-skel-row" aria-hidden="true">
              <Skeleton w={`${40 + ((i * 13) % 35)}%`} />
              <Skeleton w="18%" />
            </div>
          ))}
        </div>
      )}
      {list && list.entries.length === 0 && (
        <section className="pr-start" aria-labelledby="pr-start-title">
          <h2 id="pr-start-title">No {title.toLowerCase()} yet</h2>
          <p>
            Entries in this collection are the Markdown files in <code>{collection.path}</code>. Add
            one here, or commit files to that folder and they appear after the next sync.
          </p>
          <div>
            <Button variant="primary" onPress={onNew}>
              New entry
            </Button>
          </div>
        </section>
      )}
      {list && list.entries.length > 0 && (
        <div className="pr-list-layout">
          <div>
            <div ref={barRef}>
              <FilterBar
                key={key}
                collection={collection}
                rows={rows}
                filters={filters}
                onFilters={(f) => change(f, sort)}
              />
            </div>
            {barGone && (
              <div className="pr-filter-pill-wrap">
                <div className="pr-filter-pill">
                  <FilterBar
                    key={`${key}-float`}
                    collection={collection}
                    rows={rows}
                    filters={filters}
                    onFilters={(f) => change(f, sort)}
                  />
                </div>
              </div>
            )}
            {list.truncated && (
              <p className="pr-status">
                Showing the newest {list.entries.length.toLocaleString("en-US")} entries.
              </p>
            )}
            {sel.selected.size > 0 && (
              <SelectionBar
                count={sel.selected.size}
                busy={!!bulk}
                onTag={() => startBulk("tag")}
                onMove={() => startBulk("move")}
                onSetField={() => startBulk("set")}
                onDelete={() => startBulk("delete")}
                onPublish={() => void publishSelected()}
                onCrossPost={
                  Object.keys(cross).length > 0
                    ? () => setCrossing(shown.filter((e) => sel.has(e.ref.path)).map((e) => e.ref))
                    : undefined
                }
                onClear={sel.clear}
              />
            )}
            <div className={view === "cards" ? "pr-list-cards" : "pr-list-module"}>
              <p className="pr-list-line">
                <span>
                  Sorted by {SORT_LABELS[sort]} · <span className="pr-path">{collection.path}</span>
                </span>
                <span>
                  {shown.length.toLocaleString("en-US")} of {rows.length.toLocaleString("en-US")}
                </span>
              </p>
              {view === "cards" ? (
                <CheckboxGroup {...boxGroup}>
                  {({ box }) => (
                    <ul className="pr-cards" aria-label="Entries">
                      {visible.map((e) => (
                        <li key={e.ref.path} className="pr-card-cell">
                          {box({ id: e.ref.path, label: `Select ${e.title}` })}
                          <EntryCard
                            entry={e}
                            hasDescription={hasDescription}
                            selected={sel.has(e.ref.path)}
                            onOpen={() => onOpen(e.ref)}
                          />
                        </li>
                      ))}
                    </ul>
                  )}
                </CheckboxGroup>
              ) : (
                <CheckboxGroup {...boxGroup}>
                  {({ box }) => (
                    <ul className="pr-entries" aria-label="Entries">
                      {visible.map((e, i) => (
                        <li
                          key={e.ref.path}
                          className={`pr-draft-row${runs[i] ? ` pr-sel pr-sel-${runs[i]}` : ""}`}
                        >
                          {box({ id: e.ref.path, label: `Select ${e.title}` })}
                          <button
                            type="button"
                            className="pr-row-open"
                            onClick={() => onOpen(e.ref)}
                          >
                            <span className="pr-entry-main">
                              <span className="pr-entry-title" data-title>
                                {e.title}
                                {entryWarning(e, hasDescription) && (
                                  <Tooltip content={entryWarning(e, hasDescription)}>
                                    <svg
                                      className="pr-warn-icon"
                                      viewBox="0 0 24 24"
                                      aria-hidden="true"
                                    >
                                      <path d="M12 3l10 18H2z" />
                                      <path d="M12 10v4M12 17.5v.5" />
                                    </svg>
                                  </Tooltip>
                                )}
                              </span>
                              <span className="pr-path">{fileName(e)}</span>
                            </span>
                          </button>
                          <span className="pr-row-state">
                            {e.pending === "delete" ? (
                              <Badge state="error">Deleting</Badge>
                            ) : e.pending === "move" ? (
                              <Badge state="warn">Moving</Badge>
                            ) : e.draftOnly ? (
                              <Badge state="new">New</Badge>
                            ) : e.hasDraft ? (
                              <Badge state="draft">Draft</Badge>
                            ) : null}
                          </span>
                          <span className="pr-entry-date pr-row-date">{e.date}</span>
                          <RowTags tags={entryTags(e)} />
                          <span className="pr-entry-date pr-row-saved">
                            {e.editedAt ? `saved ${timeAgo(e.editedAt, now)}` : ""}
                          </span>
                        </li>
                      ))}
                    </ul>
                  )}
                </CheckboxGroup>
              )}
            </div>
            {shown.length === 0 && <p className="pr-status">No entries match.</p>}
            {shown.length > limit && (
              <Button onPress={() => setLimit(limit + PAGE)}>
                Show {Math.min(PAGE, shown.length - limit)} more
              </Button>
            )}
          </div>
        </div>
      )}
      {many && (
        <PublishMany
          bridge={bridge}
          siteId={siteId}
          drafts={many.drafts}
          skipped={many.skipped}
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
      {outboxOpen && <OutboxDialog outbox={outbox} onClose={() => setOutboxOpen(false)} />}
      {crossing && (
        <BulkReview
          bridge={bridge}
          siteId={siteId}
          refs={crossing}
          onClose={() => setCrossing(null)}
          onQueued={() => {
            void outbox.refresh();
            setOutboxOpen(true);
          }}
        />
      )}
      {bulk && (
        <BulkFlow
          kind={bulk.kind}
          rows={bulk.rows}
          collection={collection}
          collections={collections}
          bridge={bridge}
          siteId={siteId}
          crossDests={crossDests}
          onClose={(failed) => {
            setBulk(null);
            if (failed) {
              sel.keepOnly(failed);
              setReload((n) => n + 1);
            }
          }}
        />
      )}
    </section>
  );
}

// The last list of each collection, kept on this device so the screen never opens empty.
// A convenience only: storage may be full, blocked or cleared.
const ENTRIES_KEY = "pr-entries:";
function recallEntries(key: string): List | null {
  try {
    const raw = localStorage.getItem(ENTRIES_KEY + key);
    return raw ? (JSON.parse(raw) as List) : null;
  } catch {
    return null;
  }
}
function keepEntries(key: string, l: List) {
  try {
    const raw = JSON.stringify(l);
    if (raw.length < 1_500_000) localStorage.setItem(ENTRIES_KEY + key, raw);
  } catch {
    // not kept
  }
}

/** A row's tags: the first two, then "+N" with the full list on hover. */
function RowTags({ tags }: { tags: string[] }) {
  const shown = tags.slice(0, 2);
  const rest = tags.length - shown.length;
  return (
    <Tooltip content={tags.join(", ")}>
      <span className="pr-row-tags">
        {shown.join(", ")}
        {rest > 0 && ` +${rest}`}
      </span>
    </Tooltip>
  );
}
