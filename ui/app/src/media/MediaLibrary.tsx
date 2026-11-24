import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  errorText,
  unboundMediaOf,
  type Bridge,
  type StorageIdentity,
  type EntryRef,
  type MediaItem,
  type MediaMetadata,
  type MediaPage,
} from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { useOnline } from "../sync";
import { ImageEditor } from "./ImageEditor";
import { copyText, isRemovable, pathToCopy, RemoveDialog, SelectionBar } from "./MediaActions";
import { MediaDetail } from "./MediaDetail";
import {
  AddMediaDialog,
  isImageFile,
  toBase64,
  UploadProgress,
  type UploadOptions,
  type UploadRow,
} from "./UploadFlow";
import { AltTextEditor, FocalPointPicker } from "./MediaMetadataFields";
import { FileGlyph, isPDF, Thumb, useThumb } from "./Thumb";
import {
  folderOf,
  formatSize,
  isDotfile,
  isLarge,
  KIND_TABS,
  kindTab,
  mediaName,
  SORTS,
  sortItems,
  splitName,
  type KindTab,
  type SortKey,
} from "./mediaFacts";
import { Busy } from "../loading";

export interface MediaLibraryProps {
  bridge: Bridge;
  siteId: string;
  /** Changes after each background sync: the list reloads. */
  generation?: number;
  /** A metadata save started or changed a draft. */
  onChanged?(): void;
  /** Opens an entry that uses a file. */
  onOpenEntry?(ref: EntryRef): void;
}

const PAGE = 100;
type View = "grid" | "list";

/** The site's media: every image and file the entries use or could use, with what refers to it. */
export function MediaLibrary({
  bridge,
  siteId,
  generation = 0,
  onChanged,
  onOpenEntry,
}: MediaLibraryProps) {
  const [items, setItems] = useState<MediaItem[]>([]);
  const [page, setPage] = useState<Pick<
    MediaPage,
    "nextCursor" | "targetStatuses" | "usageIncomplete"
  > | null>(null);
  const [error, setError] = useState("");
  const [tab, setTab] = useState<KindTab>("all");
  const [unusedOnly, setUnusedOnly] = useState(false);
  const [missingOnly, setMissingOnly] = useState(false);
  const [largeOnly, setLargeOnly] = useState(false);
  const [hideDot, setHideDot] = useState(true);
  const [sort, setSort] = useState<SortKey>("listed");
  const [view, setView] = useState<View>("grid");
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [reload, setReload] = useState(0);
  const [picked, setPicked] = useState<string[]>([]); // ids picked for a bulk action
  const [editing, setEditing] = useState<MediaItem | null>(null);
  const [removing, setRemoving] = useState<MediaItem[] | null>(null);
  const [desc, setDesc] = useState(false);
  const [toast, setToast] = useState("");
  const online = useOnline();
  const offTip = online ? undefined : "You're offline. This comes back when you reconnect.";
  const anchor = useRef<string | null>(null);
  // Object-storage sources with no fixed folder are only listed once you say so (the whole bucket is read).
  const bucketKey = `pressroom.media.bucket.${siteId}`;
  const [bucketWide, setBucketWide] = useState<string[]>(() => {
    try {
      return JSON.parse(localStorage.getItem(bucketKey) ?? "[]") as string[];
    } catch {
      return [];
    }
  });
  const listBucket = (target: string) => {
    const next = [...new Set([...bucketWide, target])];
    setBucketWide(next);
    try {
      localStorage.setItem(bucketKey, JSON.stringify(next));
    } catch {
      /* not remembered */
    }
  };
  const [adding, setAdding] = useState<File[] | null>(null); // files waiting for a target and folder
  const [rows, setRows] = useState<UploadRow[]>([]);
  const [dragging, setDragging] = useState(false);
  const [identities, setIdentities] = useState<StorageIdentity[]>([]);
  const picker = useRef<HTMLInputElement>(null);
  const nextRow = useRef(0);

  useEffect(() => {
    let live = true;
    setError("");
    setPage(null);
    bridge.listMedia(siteId, { limit: PAGE, bucketWideTargets: bucketWide }).then(
      (p) => {
        if (!live) return;
        setItems(p.items);
        setPage(p);
      },
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, generation, reload, bucketWide]);

  const more = async () => {
    if (!page?.nextCursor) return;
    setLoadingMore(true);
    try {
      const p = await bridge.listMedia(siteId, {
        limit: PAGE,
        cursor: page.nextCursor,
        bucketWideTargets: bucketWide,
      });
      setItems((all) => [...all, ...p.items]);
      setPage(p);
    } catch (e) {
      setError(errorText(e));
    } finally {
      setLoadingMore(false);
    }
  };

  const run = async (list: UploadRow[], options: UploadOptions) => {
    let created = "";
    for (const row of list) {
      setRows((all) => all.map((r) => (r.id === row.id ? { ...r, state: "working" } : r)));
      try {
        const ref = await bridge.uploadMedia(siteId, {
          name: row.file.name,
          data: await toBase64(row.file),
          attachment: /\.(pdf|txt|csv|zip)$/i.test(row.file.name) || !isImageFile(row.file),
          media: options.media || undefined,
          folder: options.folder || undefined,
        });
        if (ref.path) created = `git:${ref.path}`;
        setRows((all) => all.map((r) => (r.id === row.id ? { ...r, state: "done", ref } : r)));
      } catch (e) {
        const unbound = unboundMediaOf(e);
        if (unbound) bridge.listStorage().then(setIdentities, () => undefined);
        setRows((all) =>
          all.map((r) =>
            r.id === row.id
              ? {
                  ...r,
                  state: "failed",
                  message: unbound
                    ? `No storage is chosen for “${unbound}” on this device.`
                    : errorText(e),
                  unbound: unbound ?? undefined,
                }
              : r,
          ),
        );
      }
    }
    setReload((n) => n + 1);
    onChanged?.();
    if (created) setSelectedId(created);
  };
  const start = (files: File[], options: UploadOptions) => {
    const list: UploadRow[] = files.map((file) => ({
      id: nextRow.current++,
      file,
      options,
      state: "waiting",
    }));
    setAdding(null);
    setRows((all) => [...all.filter((r) => r.state !== "done"), ...list]);
    void run(list, options);
  };
  const retry = (row: UploadRow) => {
    const again = { ...row, state: "waiting" as const, message: undefined };
    setRows((all) => all.map((r) => (r.id === row.id ? again : r)));
    if (again.options) void run([again], again.options);
  };
  const bindAndRetry = async (row: UploadRow, storageId: string) => {
    try {
      await bridge.bindStorage(siteId, row.unbound ?? row.options?.media ?? "", storageId);
      retry({ ...row, unbound: undefined });
    } catch (e) {
      setRows((all) => all.map((r) => (r.id === row.id ? { ...r, message: errorText(e) } : r)));
    }
  };
  const offer = (files: File[]) => {
    if (files.length) setAdding(files);
  };

  const base = useMemo(
    () => (hideDot ? items.filter((i) => !isDotfile(i)) : items),
    [items, hideDot],
  );
  const counts = useMemo(() => {
    const c: Record<KindTab, number> = {
      all: base.length,
      image: 0,
      video: 0,
      document: 0,
      other: 0,
    };
    for (const i of base) c[kindTab(i)]++;
    return c;
  }, [base]);
  const unused = base.filter((i) => i.usage.length === 0 && i.exists).length;
  const missing = base.filter((i) => !i.exists).length;
  const large = base.filter(isLarge).length;
  const shown = useMemo(() => {
    let out = tab === "all" ? base : base.filter((i) => kindTab(i) === tab);
    if (unusedOnly) out = out.filter((i) => i.usage.length === 0);
    if (missingOnly) out = out.filter((i) => !i.exists);
    if (largeOnly) out = out.filter(isLarge);
    if (sort === "newest") return sortItems(out, sort, desc);
    const sorted = sortItems(out, sort);
    return desc ? [...sorted].reverse() : sorted;
  }, [base, tab, unusedOnly, missingOnly, largeOnly, sort, desc]);
  const selected = items.find((i) => i.id === selectedId) ?? null;
  const toggle = (item: MediaItem, range = false) => {
    setPicked((all) => {
      if (range && anchor.current) {
        const ids = shown.map((i) => i.id);
        const [a, b] = [ids.indexOf(anchor.current), ids.indexOf(item.id)];
        if (a >= 0 && b >= 0)
          return [...new Set([...all, ...ids.slice(Math.min(a, b), Math.max(a, b) + 1)])];
      }
      return all.includes(item.id) ? all.filter((x) => x !== item.id) : [...all, item.id];
    });
    anchor.current = item.id;
    setSelectedId(null);
  };
  // With files picked, a plain click adds to the pick; otherwise it opens the file.
  const pick = (
    item: MediaItem,
    e?: { metaKey?: boolean; ctrlKey?: boolean; shiftKey?: boolean },
  ) => {
    if (picked.length > 0 || e?.metaKey || e?.ctrlKey || e?.shiftKey)
      return toggle(item, !!e?.shiftKey);
    setSelectedId(item.id === selectedId ? null : item.id);
  };
  const pickedItems = items.filter((i) => picked.includes(i.id));
  const say = (text: string) => {
    setToast(text);
    setTimeout(() => setToast(""), 2200);
  };
  const copy = (list: MediaItem[]) =>
    copyText(list.map(pathToCopy).join("\n")).then(
      () => say(list.length === 1 ? "Path copied" : `${list.length} paths copied`),
      () => say("Could not copy"),
    );
  useEffect(() => {
    if (picked.length === 0) return;
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !removing) setPicked([]);
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [picked.length, removing]);

  return (
    <section
      aria-label="Media library"
      className={`pr-media md-lib${dragging ? " dragging" : ""}`}
      onDragOver={(e) => {
        if (e.dataTransfer.types.includes("Files")) {
          e.preventDefault();
          setDragging(true);
        }
      }}
      onDragLeave={(e) => {
        if (e.currentTarget === e.target) setDragging(false);
      }}
      onDrop={(e) => {
        e.preventDefault();
        setDragging(false);
        offer([...e.dataTransfer.files]);
      }}
    >
      <PageHeader
        title="Media"
        info={
          page && (
            <span className="pr-header-note">
              {items.length.toLocaleString("en-US")}
              {page.nextCursor ? "+" : ""} {items.length === 1 ? "file" : "files"}
            </span>
          )
        }
        actions={
          <>
            <input
              ref={picker}
              type="file"
              accept="image/*,.pdf,.txt,.csv,.zip"
              multiple
              hidden
              aria-label="Choose media"
              onChange={(e) => {
                offer([...(e.target.files ?? [])]);
                e.target.value = "";
              }}
            />
            <button
              type="button"
              className="pr-primary"
              disabled={!online}
              title={offTip}
              onClick={() => picker.current?.click()}
            >
              <svg viewBox="0 0 24 24" aria-hidden="true" className="pr-plus">
                <path d="M12 5v14M5 12h14" />
              </svg>
              Add media
            </button>
            <div className="md-views" role="group" aria-label="View">
              <button
                type="button"
                aria-label="Grid"
                title="Grid view"
                aria-pressed={view === "grid"}
                onClick={() => setView("grid")}
              >
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z" />
                </svg>
              </button>
              <button
                type="button"
                aria-label="List"
                title="List view"
                aria-pressed={view === "list"}
                onClick={() => setView("list")}
              >
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <path d="M4 6h16M4 12h16M4 18h16" />
                </svg>
              </button>
            </div>
          </>
        }
      />
      {adding && (
        <AddMediaDialog
          bridge={bridge}
          siteId={siteId}
          files={adding}
          items={items}
          onCancel={() => setAdding(null)}
          onStart={start}
        />
      )}
      {rows.length > 0 && (
        <UploadProgress
          rows={rows}
          identities={identities}
          onRetry={retry}
          onBind={(row, id) => void bindAndRetry(row, id)}
          onDismiss={() => setRows([])}
        />
      )}
      {dragging && (
        <div className="md-dropnote" aria-hidden="true">
          Drop files to add them
        </div>
      )}
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {!page && !error && (
        <div className="md-grid" aria-busy="true" role="status" aria-label="Loading media">
          {Array.from({ length: 10 }, (_, i) => (
            <div key={i} className="md-tile">
              <div className="md-th md-shim" />
              <span className="md-skel md-shim" style={{ width: "70%" }} />
              <span className="md-skel md-shim" style={{ width: "45%" }} />
            </div>
          ))}
        </div>
      )}
      {page && (
        <>
          {page.targetStatuses
            .filter((t) => !t.complete)
            .map((t) => (
              <div key={t.target} className="md-banner info" role="status">
                <svg viewBox="0 0 24 24" aria-hidden="true">
                  <circle cx="12" cy="12" r="9" />
                  <path d="M12 8v5M12 16.5v.5" />
                </svg>
                {t.reason === "bucket-wide listing requires opt-in" ? (
                  <>
                    <span>
                      <b>“{t.target}” isn't listed yet.</b> It has no fixed folder, so showing its
                      files means reading the whole bucket.
                    </span>
                    <button type="button" onClick={() => listBucket(t.target)}>
                      List the bucket
                    </button>
                  </>
                ) : (
                  <span>
                    <b>“{t.target}” could not be listed:</b> {t.reason}.
                  </span>
                )}
              </div>
            ))}
          {missing > 0 && !missingOnly && (
            <div className="md-banner" role="status">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <path d="M12 3l10 18H2z" />
                <path d="M12 10v4M12 17.5v.5" />
              </svg>
              <span>
                <b>
                  {missing} {missing === 1 ? "file is" : "files are"} missing.
                </b>{" "}
                {missing === 1 ? "It is" : "They are"} referenced but not in the repository.
              </span>
              <button type="button" onClick={() => setMissingOnly(true)}>
                Show {missing === 1 ? "it" : "them"}
              </button>
            </div>
          )}
          {large > 0 && !largeOnly && (
            <div className="md-banner" role="status">
              <svg viewBox="0 0 24 24" aria-hidden="true">
                <path d="M12 3l10 18H2z" />
                <path d="M12 10v4M12 17.5v.5" />
              </svg>
              <span>
                <b>
                  {large} {large === 1 ? "image is" : "images are"} over 500 KB.
                </b>{" "}
                Big images slow pages down; resize or compress {large === 1 ? "it" : "them"}.
              </span>
              <button type="button" onClick={() => setLargeOnly(true)}>
                Show {large === 1 ? "it" : "them"}
              </button>
            </div>
          )}
          <div className="md-bar">
            <div className="md-seg" role="tablist" aria-label="Kind">
              {KIND_TABS.filter(([k]) => k === "all" || counts[k] > 0).map(([k, label]) => (
                <button
                  key={k}
                  type="button"
                  role="tab"
                  aria-selected={tab === k}
                  onClick={() => {
                    setTab(k);
                    setSelectedId(null);
                  }}
                >
                  {label} <span className="c">{counts[k]}</span>
                </button>
              ))}
            </div>
            <button
              type="button"
              className="md-chip-btn"
              aria-pressed={unusedOnly}
              onClick={() => setUnusedOnly(!unusedOnly)}
            >
              Not used anywhere <span className="c">{unused}</span>
            </button>
            {missing > 0 && (
              <button
                type="button"
                className="md-chip-btn r"
                aria-pressed={missingOnly}
                onClick={() => setMissingOnly(!missingOnly)}
              >
                Missing <span className="c">{missing}</span>
              </button>
            )}
            {large > 0 && (
              <button
                type="button"
                className="md-chip-btn w"
                aria-pressed={largeOnly}
                onClick={() => setLargeOnly(!largeOnly)}
              >
                Too large <span className="c">{large}</span>
              </button>
            )}
            <button
              type="button"
              className="md-chip-btn"
              aria-pressed={hideDot}
              onClick={() => setHideDot(!hideDot)}
            >
              <span className={`md-cb${hideDot ? " on" : ""}`} aria-hidden="true" />
              Hide dotfiles
            </button>
            <label className="md-sort">
              <span>Sort</span>
              <select
                aria-label="Sort by"
                value={sort}
                onChange={(e) => setSort(e.target.value as SortKey)}
              >
                {SORTS.map(([k, label]) => (
                  <option key={k} value={k}>
                    {label}
                  </option>
                ))}
              </select>
              <button
                type="button"
                className="md-dir"
                aria-label={
                  desc
                    ? "Sorted descending, switch to ascending"
                    : "Sorted ascending, switch to descending"
                }
                aria-pressed={desc}
                onClick={() => setDesc(!desc)}
              >
                <svg
                  viewBox="0 0 24 24"
                  aria-hidden="true"
                  style={{ transform: desc ? "scaleY(-1)" : undefined }}
                >
                  <path d="M12 19V5M6 11l6-6 6 6" />
                </svg>
              </button>
            </label>
          </div>
          <div className={`md-body${selected ? " has-panel" : ""}`}>
            {shown.length === 0 ? (
              <div className="md-drop">
                <div className="md-emark">
                  <svg viewBox="0 0 24 24" aria-hidden="true">
                    <rect x="3" y="4" width="18" height="16" rx="2" />
                    <circle cx="9" cy="10" r="2" />
                    <path d="M21 17l-5-5-9 8" />
                  </svg>
                </div>
                <h2>{items.length === 0 ? "No media yet" : "Nothing matches"}</h2>
                <span>
                  {items.length === 0
                    ? "Add images or downloadable files here."
                    : "Try another kind, or clear a filter."}
                </span>
              </div>
            ) : view === "grid" ? (
              <ul className="md-grid" aria-label="Media">
                {shown.map((item) => (
                  <Tile
                    key={item.id}
                    bridge={bridge}
                    siteId={siteId}
                    item={item}
                    on={item.id === selectedId}
                    chosen={picked.includes(item.id)}
                    anyChosen={picked.length > 0}
                    onPick={pick}
                    onToggle={toggle}
                    onCopy={(i) => void copy([i])}
                  />
                ))}
              </ul>
            ) : (
              <div className="md-table" role="table" aria-label="Media">
                <div className="md-tr h" role="row">
                  <span />
                  <span>Name</span>
                  <span>Size</span>
                  <span>Format</span>
                  <span>Used in</span>
                  <span>Alt</span>
                </div>
                {shown.map((item) => (
                  <Row
                    key={item.id}
                    bridge={bridge}
                    siteId={siteId}
                    item={item}
                    on={item.id === selectedId}
                    chosen={picked.includes(item.id)}
                    onPick={pick}
                    onToggle={toggle}
                  />
                ))}
              </div>
            )}
            {selected && (
              <MediaPanel
                key={selected.id}
                bridge={bridge}
                siteId={siteId}
                item={selected}
                page={page}
                onOpenEntry={onOpenEntry}
                online={online}
                offTip={offTip}
                onCopy={(i) => void copy([i])}
                onRemove={(i) => setRemoving([i])}
                onEdit={(i) => setEditing(i)}
                onReplaced={() => {
                  setReload((n) => n + 1);
                  onChanged?.();
                  say("File replaced");
                }}
                onSaved={(next) => {
                  setItems((all) => all.map((i) => (i.id === next.id ? next : i)));
                  onChanged?.();
                }}
                onClose={() => setSelectedId(null)}
              />
            )}
          </div>
          {picked.length > 0 && (
            <SelectionBar
              count={picked.length}
              offline={!online}
              onCopy={() => void copy(pickedItems)}
              onRemove={() => setRemoving(pickedItems)}
              onClear={() => setPicked([])}
            />
          )}
          {editing && (
            <ImageEditor
              bridge={bridge}
              siteId={siteId}
              item={editing}
              online={online}
              onClose={() => setEditing(null)}
              onSaved={(ref, r) => {
                setEditing(null);
                setReload((n) => n + 1);
                onChanged?.();
                if (ref.path) setSelectedId(`git:${ref.path}`);
                say(
                  !r
                    ? "Saved as a copy"
                    : r.drafts.length === 0
                      ? "Saved as a copy"
                      : `Saved. ${r.drafts.length} ${r.drafts.length === 1 ? "entry is" : "entries are"} a draft now${r.skipped.length ? `, ${r.skipped.length} skipped (already drafts)` : ""}`,
                );
              }}
            />
          )}
          {removing && (
            <RemoveDialog
              bridge={bridge}
              siteId={siteId}
              items={removing}
              onCancel={() => setRemoving(null)}
              onDone={() => {
                setRemoving(null);
                setPicked([]);
                setSelectedId(null);
                setReload((n) => n + 1);
                onChanged?.();
                say("Removed");
              }}
            />
          )}
          {toast && (
            <span className="md-toast" role="status">
              {toast}
            </span>
          )}
          {page.nextCursor && (
            <button
              type="button"
              className="md-more"
              onClick={() => void more()}
              disabled={loadingMore}
            >
              <Busy busy={loadingMore} busyLabel="Loading…" label="Show more" />
            </button>
          )}
        </>
      )}
    </section>
  );
}

function Badges({ item }: { item: MediaItem }) {
  return (
    <>
      {item.usage.length > 0 && (
        <span
          className="md-bd"
          title={`Used in ${item.usage.length} ${item.usage.length === 1 ? "entry" : "entries"}`}
        >
          {item.usage.length}
        </span>
      )}
      {item.usage.length === 0 && item.exists && <span className="md-bd u">Unused</span>}
      {isLarge(item) && (
        <span className="md-bd big" title="Over 500 KB">
          Large
        </span>
      )}
      {item.lfs && <span className="md-bd l">LFS</span>}
    </>
  );
}

type PickEvent = { metaKey?: boolean; ctrlKey?: boolean; shiftKey?: boolean };

function Tile({
  bridge,
  siteId,
  item,
  on,
  chosen,
  anyChosen,
  onPick,
  onToggle,
  onCopy,
}: {
  bridge: Bridge;
  siteId: string;
  item: MediaItem;
  on: boolean;
  chosen: boolean;
  anyChosen: boolean;
  onPick(item: MediaItem, e?: PickEvent): void;
  onToggle(item: MediaItem, range?: boolean): void;
  onCopy(item: MediaItem): void;
}) {
  const name = mediaName(item);
  const { stem, ext } = splitName(name);
  return (
    <li className={`md-cell${chosen ? " chosen" : ""}${anyChosen ? " any" : ""}`}>
      <button
        type="button"
        className={`md-tile${on || chosen ? " on" : ""}`}
        aria-label={name}
        aria-pressed={on || chosen}
        onClick={(e) => onPick(item, e)}
      >
        <span className={`md-th${item.exists ? "" : " miss"}`}>
          {!item.exists ? (
            <span className="md-missing">Not in repository</span>
          ) : item.kind === "image" || isPDF(item) ? (
            <Thumb
              bridge={bridge}
              siteId={siteId}
              item={item}
              fallback={<FileGlyph item={item} />}
            />
          ) : (
            <FileGlyph item={item} />
          )}
          <span className="md-ov">
            <Badges item={item} />
          </span>
        </span>
        <span className="md-tn">
          <span className="a">{stem}</span>
          <span className="b">{ext}</span>
        </span>
        <span className="md-tm">{formatSize(item.size)}</span>
      </button>
      <input
        type="checkbox"
        className="md-sel"
        aria-label={`Select ${name}`}
        checked={chosen}
        onChange={() => {}}
        onClick={(e) => onToggle(item, e.shiftKey)}
      />
      <button
        type="button"
        className="md-copy"
        aria-label={`Copy path of ${name}`}
        onClick={() => onCopy(item)}
      >
        Copy path
      </button>
    </li>
  );
}

function Row({
  bridge,
  siteId,
  item,
  on,
  chosen,
  onPick,
  onToggle,
}: {
  bridge: Bridge;
  siteId: string;
  item: MediaItem;
  on: boolean;
  chosen: boolean;
  onPick(item: MediaItem, e?: PickEvent): void;
  onToggle(item: MediaItem, range?: boolean): void;
}) {
  const name = mediaName(item);
  const alt = item.kind === "image" ? (item.metadata.alt !== null ? "ok" : "none") : "";
  return (
    <div className="md-rw">
      <input
        type="checkbox"
        className="md-sel inrow"
        aria-label={`Select ${name}`}
        checked={chosen}
        onChange={() => {}}
        onClick={(e) => onToggle(item, e.shiftKey)}
      />
      <button
        type="button"
        role="row"
        className={`md-tr${on || chosen ? " on" : ""}`}
        aria-label={name}
        aria-pressed={on || chosen}
        onClick={(e) => onPick(item, e)}
      >
        <span className="md-th sm">
          {(item.kind === "image" || isPDF(item)) && item.exists ? (
            <Thumb
              bridge={bridge}
              siteId={siteId}
              item={item}
              fallback={<FileGlyph item={item} />}
            />
          ) : (
            <FileGlyph item={item} />
          )}
        </span>
        <span>
          <b>{name}</b>
          <small>{folderOf(item)}</small>
        </span>
        <span className={isLarge(item) ? "warn" : ""}>{formatSize(item.size)}</span>
        <span>{splitName(name).ext.slice(1).toUpperCase()}</span>
        <span>
          {item.usage.length === 0
            ? "Unused"
            : `${item.usage.length} ${item.usage.length === 1 ? "entry" : "entries"}`}
        </span>
        <span className={alt === "ok" ? "ok" : ""}>
          {alt === "ok" ? "✓" : alt === "none" ? "—" : ""}
        </span>
      </button>
    </div>
  );
}

function MediaPanel({
  bridge,
  siteId,
  item,
  page,
  onOpenEntry,
  online,
  offTip,
  onCopy,
  onRemove,
  onEdit,
  onReplaced,
  onSaved,
  onClose,
}: {
  bridge: Bridge;
  siteId: string;
  item: MediaItem;
  page: Pick<MediaPage, "targetStatuses" | "usageIncomplete">;
  onOpenEntry?(ref: EntryRef): void;
  online: boolean;
  offTip?: string;
  onCopy(item: MediaItem): void;
  onRemove(item: MediaItem): void;
  onEdit(item: MediaItem): void;
  onReplaced(): void;
  onSaved(next: MediaItem): void;
  onClose(): void;
}) {
  const [menu, setMenu] = useState(false);
  const [replacing, setReplacing] = useState(false);
  const replaceInput = useRef<HTMLInputElement>(null);
  const inRepo = item.source === "repo" && item.exists;
  const removable = isRemovable(item);
  const editable =
    item.exists &&
    item.kind === "image" &&
    (item.source === "s3"
      ? !!item.key && !!item.targets[0] && /\.(jpe?g|png|webp|avif)$/i.test(item.key)
      : inRepo && !/\.(svg|gif)$/i.test(item.path));
  const replace = async (file: File) => {
    setReplacing(true);
    setError("");
    try {
      await bridge.replaceMedia(siteId, { path: item.path, data: await toBase64(file) });
      onReplaced();
    } catch (e) {
      setError(errorText(e));
    } finally {
      setReplacing(false);
    }
  };
  const [meta, setMeta] = useState<MediaMetadata>(item.metadata);
  const [dims, setDims] = useState<{ id: string; width: number; height: number } | null>(null);
  const [error, setError] = useState("");
  const [saving, setSaving] = useState(false);
  const dirty = JSON.stringify(meta) !== JSON.stringify(item.metadata);
  const { box, src } = useThumb(bridge, siteId, item);
  const isImage = item.kind === "image";

  const save = useCallback(async () => {
    setSaving(true);
    setError("");
    try {
      const d = await bridge.saveMediaMetadata(siteId, {
        id: item.id,
        base: item.metadataBase,
        owner: item.metadataOwner,
        metadata: meta,
      });
      onSaved({ ...item, metadata: meta, metadataBase: d.rev, metadataOwner: d.name });
    } catch (e) {
      setError(errorText(e));
    } finally {
      setSaving(false);
    }
  }, [bridge, siteId, item, meta, onSaved]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !(e.target instanceof HTMLTextAreaElement)) onClose();
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose]);

  return (
    <aside className="md-panel" role="dialog" aria-label={`Details for ${mediaName(item)}`}>
      <div className="md-ph">
        <b>
          {dirty && <span className="md-udot" role="img" aria-label="Unsaved changes" />}
          <span className="md-pn">{mediaName(item)}</span>
        </b>
        <button type="button" className="md-x" aria-label="Close" onClick={onClose}>
          ✕
        </button>
      </div>
      <div className="md-pb">
        {isImage && item.exists && (
          <span
            ref={box as React.RefObject<HTMLSpanElement>}
            className="md-pv"
            aria-hidden="true"
            onClick={(e) => {
              const r = e.currentTarget.getBoundingClientRect();
              if (r.width > 0 && r.height > 0)
                setMeta({
                  ...meta,
                  focal: {
                    x: Math.min(1, Math.max(0, (e.clientX - r.left) / r.width)),
                    y: Math.min(1, Math.max(0, (e.clientY - r.top) / r.height)),
                  },
                });
            }}
          >
            {src ? (
              <img
                src={src}
                alt=""
                onLoad={(e) => {
                  const { naturalWidth: width, naturalHeight: height } = e.currentTarget;
                  if (width > 0 && height > 0) setDims({ id: item.id, width, height });
                }}
              />
            ) : (
              <FileGlyph item={item} />
            )}
            {meta.focal && (
              <span
                className="md-fdot"
                style={{ left: `${meta.focal.x * 100}%`, top: `${meta.focal.y * 100}%` }}
              />
            )}
          </span>
        )}
        {!isImage && isPDF(item) && item.exists && (
          <span ref={box} className="md-pv">
            {src ? <img src={src} alt="First page of the PDF" /> : <FileGlyph item={item} />}
          </span>
        )}
        {isLarge(item) && (
          <p className="md-note warn">
            This image is {formatSize(item.size)}, over the 500 KB Health allows. Resize or compress
            it before publishing.
          </p>
        )}
        <MediaDetail
          item={item}
          dimensions={dims?.id === item.id ? dims : undefined}
          targetStatuses={page.targetStatuses}
          usageIncomplete={page.usageIncomplete}
          onOpenEntry={onOpenEntry}
        />
        {isImage && (
          <AltTextEditor value={meta.alt} onChange={(alt) => setMeta({ ...meta, alt })} />
        )}
        {isImage && (
          <FocalPointPicker
            value={meta.focal}
            onChange={(focal) => setMeta({ ...meta, focal })}
            src={src}
          />
        )}
        {replacing && (
          <p role="status" className="md-hint">
            Replacing the file…
          </p>
        )}
        {error && (
          <p role="alert" className="pr-error">
            {error}
          </p>
        )}
      </div>
      <input
        ref={replaceInput}
        type="file"
        accept="image/*"
        hidden
        aria-label="Choose the replacement file"
        onChange={(e) => {
          const f = e.target.files?.[0];
          e.target.value = "";
          if (f) void replace(f);
        }}
      />
      <div className="md-pf">
        <div className="md-more-wrap">
          <button
            type="button"
            className="md-dots"
            aria-label="More"
            aria-expanded={menu}
            onClick={() => setMenu(!menu)}
          >
            •••
          </button>
          {menu && (
            <div className="md-menu" role="menu" onMouseLeave={() => setMenu(false)}>
              <button
                type="button"
                role="menuitem"
                onClick={() => {
                  setMenu(false);
                  onCopy(item);
                }}
              >
                Copy path
              </button>
              {inRepo && (
                <button
                  type="button"
                  role="menuitem"
                  disabled={!online || replacing}
                  title={offTip}
                  onClick={() => {
                    setMenu(false);
                    replaceInput.current?.click();
                  }}
                >
                  Replace file…
                </button>
              )}
              {removable && (
                <button
                  type="button"
                  role="menuitem"
                  className="d"
                  disabled={!online}
                  title={offTip}
                  onClick={() => {
                    setMenu(false);
                    onRemove(item);
                  }}
                >
                  Remove from site…
                </button>
              )}
            </div>
          )}
        </div>
        <span style={{ flex: 1 }} />
        {editable && (
          <button
            type="button"
            disabled={!online}
            title={offTip ?? "Convert, crop, resize, add a background"}
            onClick={() => onEdit(item)}
          >
            Edit image
          </button>
        )}
        <button type="button" onClick={onClose}>
          Close
        </button>
        <button
          type="button"
          className="md-primary"
          disabled={!dirty || saving || !online}
          title={offTip}
          onClick={() => void save()}
        >
          <Busy busy={!!saving} busyLabel="Saving…" label="Save as draft" />
        </button>
      </div>
    </aside>
  );
}
