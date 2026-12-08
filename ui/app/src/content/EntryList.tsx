import { Text } from "@tamagui/core";
import {
  ArrowDownIcon,
  ArrowUpIcon,
  Badge,
  Button,
  CheckboxGroup,
  Notice,
  PlusIcon,
  RowButton,
  Tooltip,
  WarnIcon,
} from "@omasiv/components";
import { fileName } from "./list/fileName";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { PageHeader } from "../shell/PageHeader";
import { timeAgo } from "../time";
import {
  errorText,
  type Bridge,
  type Collection,
  type DraftRef,
  type EntryList as List,
  type EntryRef,
  type CrossDest,
  type EntrySummary,
} from "@omasiv/bridge";
import { useCommands } from "@omasiv/commands";
import {
  applyQuery,
  cellText,
  listColumns,
  entryWarning,
  openingOrder,
  searchFields,
  sortableBy,
  selectionRuns,
  recallList,
  rememberList,
  useSelection,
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
  const [filters, setFilters] = useState<Filters>(
    () => recallList(key, openingOrder(collection)).filters,
  );
  const [sort, setSort] = useState<SortKey>(() => recallList(key, openingOrder(collection)).sort);
  const [desc, setDesc] = useState<boolean>(
    () => recallList(key, openingOrder(collection)).desc ?? false,
  );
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
    const m = recallList(key, openingOrder(collection));
    setList(recallEntries(key));
    setFilters(m.filters);
    setSort(m.sort);
    setDesc(m.desc ?? false);
    setLimit(PAGE);
  }, [key]);

  useEffect(() => {
    if (!term) return;
    setFilters({ text: "", states: [], fields: [{ name: term.field, value: term.value }] });
    setLimit(PAGE);
  }, [key, term?.field, term?.value]);

  const change = useCallback(
    (f: Filters, s: SortKey, d = desc) => {
      setFilters(f);
      setSort(s);
      setDesc(d);
      setLimit(PAGE);
      rememberList(key, { filters: f, sort: s, desc: d });
    },
    [key, desc],
  );
  // A column header: a new column starts in its natural order (newest first for the date, A to Z
  // for the rest); the column already sorted turns around.
  const sortBy = (k: SortKey) => change(filters, k, k === sort ? !desc : k === "date");

  const rows = list?.entries ?? [];
  const shown = useMemo(
    () => applyQuery(rows, filters, sort, desc, searchFields(collection)),
    [rows, filters, sort, desc, collection],
  );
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
  const columns = listColumns(collection);
  // The table's columns: the checkbox, title, state, one for each shown field, saved time.
  // The title takes the most room but never less than 180px; the other columns share the rest.
  const gridCols = `28px minmax(180px, 2fr) 72px ${columns
    .map(() => "minmax(72px, 1fr)")
    .join(" ")} 96px`;
  const headers = tableColumns(collection);
  const sortName = (headers.find((h) => h.key === sort)?.label ?? sort).toLowerCase();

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
            <Button
              variant="primary"
              size="pill"
              onPress={onNew}
              icon={<PlusIcon className="pr-plus" />}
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
            <div className="pr-list-module">
              <p className="pr-list-line">
                <span>
                  Sorted by {sortName} · <span className="pr-path">{collection.path}</span>
                </span>
                <span>
                  {shown.length.toLocaleString("en-US")} of {rows.length.toLocaleString("en-US")}
                </span>
              </p>
              <>
                <TableHead
                  columns={headers}
                  gridCols={gridCols}
                  sort={sort}
                  desc={desc}
                  canSort={(k) => sortableBy(collection, k)}
                  onSort={sortBy}
                />
                <CheckboxGroup {...boxGroup}>
                  {({ box }) => (
                    <ul className="pr-entries" aria-label="Entries">
                      {visible.map((e, i) => (
                        <li
                          key={e.ref.path}
                          className={`pr-draft-row${runs[i] ? ` pr-sel pr-sel-${runs[i]}` : ""}`}
                          // One 140px column for each list column, between the date and the save time.
                          style={{ gridTemplateColumns: gridCols }}
                        >
                          {box({ id: e.ref.path, label: `Select ${e.title}` })}
                          <RowButton flush quiet onPress={() => onOpen(e.ref)}>
                            <span className="pr-entry-main">
                              <span className="pr-entry-title" data-title>
                                {e.title}
                                {entryWarning(e, hasDescription) && (
                                  <Tooltip content={entryWarning(e, hasDescription)}>
                                    <WarnIcon
                                      className="pr-warn-icon"
                                      style={{ display: "inline-block" }}
                                    />
                                  </Tooltip>
                                )}
                              </span>
                              <span className="pr-path">{fileName(e)}</span>
                            </span>
                          </RowButton>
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
                          {columns.map((n) => (
                            <RowCell key={n} text={cellText(e.fields[n])} />
                          ))}
                          <span className="pr-entry-date pr-row-saved">
                            {e.editedAt ? `saved ${timeAgo(e.editedAt, now)}` : ""}
                          </span>
                        </li>
                      ))}
                    </ul>
                  )}
                </CheckboxGroup>
              </>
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
/** A table column: sorted by `key`, or not sortable when it has none. */
interface HeadCol {
  key?: SortKey;
  label: string;
}

/** The table's columns, in the order the rows show them. */
function tableColumns(c: Collection): HeadCol[] {
  return [
    { key: "title", label: "Title" },
    { key: "state", label: "State" },
    ...listColumns(c).map((n) => ({
      key: n,
      label: c.fields.find((f) => f.name === n)?.label || n,
    })),
    { label: "Saved" },
  ];
}

/** The list's column headers: a click sorts by that column, and a second click turns it round. */
function TableHead({
  columns,
  gridCols,
  sort,
  desc,
  canSort,
  onSort,
}: {
  columns: HeadCol[];
  gridCols: string;
  sort: SortKey;
  desc: boolean;
  /** Whether the view lets a reader sort by this column. */
  canSort(k: SortKey): boolean;
  onSort(k: SortKey): void;
}) {
  return (
    <div className="pr-table-head" style={{ gridTemplateColumns: gridCols }}>
      <span aria-hidden="true" />
      {columns.map((h, i) => {
        // The words are set in the text colour themselves: a heading is not muted.
        const words = (
          <Text
            className="pr-th-text"
            fontFamily="body"
            fontSize={12}
            fontWeight="600"
            color="$text"
          >
            {h.label}
          </Text>
        );
        if (!h.key || !canSort(h.key)) return <span key={i}>{words}</span>;
        const active = h.key === sort;
        const k = h.key;
        return (
          <Button
            key={i}
            variant="heading"
            aria-label={`Sort by ${h.label}${active ? (desc ? ", descending" : ", ascending") : ""}`}
            onPress={() => onSort(k)}
          >
            {words}
            {active && (desc ? <ArrowDownIcon size={12} /> : <ArrowUpIcon size={12} />)}
          </Button>
        );
      })}
    </div>
  );
}

function RowCell({ text }: { text: string }) {
  return text ? (
    <Tooltip content={text}>
      <span className="pr-row-tags">{text}</span>
    </Tooltip>
  ) : (
    <span className="pr-row-tags" />
  );
}
