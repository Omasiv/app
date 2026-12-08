import {
  ArrowUpIcon,
  Button,
  CheckboxGroup,
  type CheckboxGroupRows,
  Chip,
  GridIcon,
  IconButton,
  InfoIcon,
  ListIcon,
  PlusIcon,
  WarnIcon,
  FilePicker,
  DockedPanel,
  Menu,
  Notice,
  rangeSelection,
  Segmented,
  RowButton,
  Select,
  toast,
} from "@omasiv/components";
import { useCommands } from "@omasiv/commands";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  errorText,
  unboundMediaOf,
  type Bridge,
  type StorageIdentity,
  type EntryRef,
  type MediaItem,
  type MediaMetadata,
  type ConvertResult,
  type MediaPage,
  type MediaRef,
} from "@omasiv/bridge";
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
import { FileGlyph, FolderGlyph, isPDF, Thumb, useThumb } from "./Thumb";
import {
  commonFolder,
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
  storedEditPayload,
} from "./mediaFacts";
import { Busy, Skeleton } from "../loading";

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
  const [here, setHere] = useState(""); // the folder being browsed, relative to the shared root
  const [reveal, setReveal] = useState<string | null>(null); // the id of a file just uploaded
  const [view, setView] = useState<View>("grid");
  const [selectedId, setSelectedId] = useState<string | null>(null);
  const [loadingMore, setLoadingMore] = useState(false);
  const [reload, setReload] = useState(0);
  const [picked, setPicked] = useState<string[]>([]); // ids picked for a bulk action
  const [editing, setEditing] = useState<MediaItem | null>(null);
  const [removing, setRemoving] = useState<MediaItem[] | null>(null);
  const [desc, setDesc] = useState(false);
  const online = useOnline();
  const offTip = online ? undefined : "You're offline. This comes back when you reconnect.";
  const anchor = useRef<string | null>(null);
  // Object-storage sources with no fixed folder are only listed once you say so (the whole bucket is read).
  const bucketKey = `omasiv.media.bucket.${siteId}`;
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
    if (created) {
      setSelectedId(created);
      setReveal(created);
    }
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
  // Browsing: with no filter on, the grid shows one folder at a time, from the folder all the
  // files share. A filter (kind, unused, missing, large) turns it into one flat list of matches.
  const filtered = tab !== "all" || unusedOnly || missingOnly || largeOnly;
  const root = useMemo(() => commonFolder(base.map(folderOf)), [base]);
  // A file's folder relative to the root, "" for the root itself.
  const relative = useCallback(
    (item: MediaItem) => {
      const folder = folderOf(item);
      if (!root) return folder;
      return folder === root ? "" : folder.slice(root.length + 1);
    },
    [root],
  );
  // After an upload, browse to the folder the new file went into.
  useEffect(() => {
    const found = reveal ? items.find((i) => i.id === reveal) : undefined;
    if (!found) return;
    setHere(relative(found));
    setReveal(null);
  }, [reveal, items, relative]);
  const browse = useMemo(() => {
    const files: MediaItem[] = [];
    const folders = new Map<string, number>();
    for (const item of base) {
      const rel = relative(item);
      // below: the part of the file's folder under here ("" = directly in it), or null if outside.
      const below = !here
        ? rel
        : rel === here
          ? ""
          : rel.startsWith(`${here}/`)
            ? rel.slice(here.length + 1)
            : null;
      if (below === null) continue;
      if (below === "") files.push(item);
      else {
        const name = below.split("/")[0];
        folders.set(name, (folders.get(name) ?? 0) + 1);
      }
    }
    const subfolders = [...folders].sort(([a], [b]) => a.localeCompare(b));
    return { files, subfolders };
  }, [base, here, relative]);
  const shown = useMemo(() => {
    let out = filtered ? base : browse.files;
    if (tab !== "all") out = out.filter((i) => kindTab(i) === tab);
    if (unusedOnly) out = out.filter((i) => i.usage.length === 0);
    if (missingOnly) out = out.filter((i) => !i.exists);
    if (largeOnly) out = out.filter(isLarge);
    if (sort === "newest") return sortItems(out, sort, desc);
    const sorted = sortItems(out, sort);
    return desc ? [...sorted].reverse() : sorted;
  }, [base, browse, filtered, tab, unusedOnly, missingOnly, largeOnly, sort, desc]);
  const subfolders = filtered ? [] : browse.subfolders;
  const crumbs = here ? here.split("/") : [];
  const enter = (name: string) => {
    setHere(here ? `${here}/${name}` : name);
    setSelectedId(null);
  };
  const selected = items.find((i) => i.id === selectedId) ?? null;
  // The boxes on tiles and rows; the anchor is shared with a tile's modifier click (toggle).
  const boxes = {
    "aria-label": "Select media",
    items: shown.map((i) => ({ id: i.id, label: `Select ${mediaName(i)}` })),
    value: picked,
    anchor,
    onChange: (next: string[]) => {
      setPicked(next);
      setSelectedId(null);
    },
  };
  const toggle = (item: MediaItem, range = false) => {
    // The anchor is read before it moves; the updater builds on the latest pick, not this render's.
    const from = anchor.current;
    anchor.current = item.id;
    setPicked((prev) => rangeSelection(boxes.items, prev, item.id, range, from));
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
  const say = (text: string) => void toast({ title: text, kind: "success" });

  // What happens after an edit is saved, from the dialog or from the editor window.
  const afterEdit = (ref: MediaRef, r?: ConvertResult) => {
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
  };
  // The editor window (desktop) edits a stored image in its own window; its result comes back here.
  const windowEditor = bridge.imageEditor;
  const afterEditRef = useRef(afterEdit);
  afterEditRef.current = afterEdit;
  useEffect(
    () =>
      windowEditor?.onResult((result) => {
        if (result.kind === "saved") afterEditRef.current(result.ref as MediaRef);
        else if (result.kind === "converted") {
          const c = result.ref as ConvertResult;
          afterEditRef.current(c.media, c);
        }
      }),
    [windowEditor],
  );
  const editItem = (item: MediaItem) => {
    if (!windowEditor) {
      setEditing(item);
      return;
    }
    void windowEditor
      .open(storedEditPayload(siteId, item))
      .catch((e: unknown) =>
        toast({ title: "Could not open the image editor", body: errorText(e), kind: "error" }),
      );
  };
  const copy = (list: MediaItem[]) =>
    copyText(list.map(pathToCopy).join("\n")).then(
      () => say(list.length === 1 ? "Path copied" : `${list.length} paths copied`),
      () => say("Could not copy"),
    );
  useCommands([
    {
      id: "media.clear-picked",
      title: "Clear the selection",
      keys: "Escape",
      palette: false,
      allowInInputs: true,
      preventDefault: false,
      enabled: picked.length > 0 && !removing,
      run: () => setPicked([]),
    },
  ]);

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
            <FilePicker
              inputRef={picker}
              accept="image/*,.pdf,.txt,.csv,.zip"
              multiple
              label="Choose media"
              onFiles={offer}
            />
            <Segmented<"grid" | "list">
              compact
              label="View"
              value={view}
              onChange={setView}
              options={[
                { value: "grid", label: "Grid", iconOnly: true, icon: <GridIcon size={14} /> },
                { value: "list", label: "List", iconOnly: true, icon: <ListIcon size={14} /> },
              ]}
            />
            <Button
              variant="primary"
              size="pill"
              disabled={!online}
              title={offTip}
              onPress={() => picker.current?.click()}
              icon={<PlusIcon className="pr-plus" />}
            >
              Add media
            </Button>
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
      {error && <Notice kind="error">{error}</Notice>}
      {!page && !error && (
        <div className="md-grid" aria-busy="true" role="status" aria-label="Loading media">
          {Array.from({ length: 10 }, (_, i) => (
            <div key={i} className="md-skeleton-tile">
              <Skeleton className="md-th" h="auto" r={8} />
              <Skeleton w="70%" />
              <Skeleton w="45%" />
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
                <InfoIcon />
                {t.reason === "bucket-wide listing requires opt-in" ? (
                  <>
                    <span>
                      <b>“{t.target}” isn't listed yet.</b> It has no fixed folder, so showing its
                      files means reading the whole bucket.
                    </span>
                    <Button onPress={() => listBucket(t.target)}>List the bucket</Button>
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
              <WarnIcon />
              <span>
                <b>
                  {missing} {missing === 1 ? "file is" : "files are"} missing.
                </b>{" "}
                {missing === 1 ? "It is" : "They are"} referenced but not in the repository.
              </span>
              <Button onPress={() => setMissingOnly(true)}>
                Show {missing === 1 ? "it" : "them"}
              </Button>
            </div>
          )}
          {large > 0 && !largeOnly && (
            <div className="md-banner" role="status">
              <WarnIcon />
              <span>
                <b>
                  {large} {large === 1 ? "image is" : "images are"} over 500 KB.
                </b>{" "}
                Big images slow pages down; resize or compress {large === 1 ? "it" : "them"}.
              </span>
              <Button onPress={() => setLargeOnly(true)}>Show {large === 1 ? "it" : "them"}</Button>
            </div>
          )}
          <div className="md-bar">
            <Segmented<KindTab>
              compact
              label="Kind"
              value={tab}
              onChange={(k) => {
                setTab(k);
                setSelectedId(null);
              }}
              options={KIND_TABS.filter(([k]) => k === "all" || counts[k] > 0).map(
                ([k, label]) => ({ value: k, label, suffix: counts[k] }),
              )}
            />
            <Chip pressed={unusedOnly} count={unused} onPress={() => setUnusedOnly(!unusedOnly)}>
              Not used anywhere
            </Chip>
            {missing > 0 && (
              <Chip
                tone="danger"
                pressed={missingOnly}
                count={missing}
                onPress={() => setMissingOnly(!missingOnly)}
              >
                Missing
              </Chip>
            )}
            {large > 0 && (
              <Chip
                tone="warn"
                pressed={largeOnly}
                count={large}
                onPress={() => setLargeOnly(!largeOnly)}
              >
                Too large
              </Chip>
            )}
            <Chip pressed={hideDot} onPress={() => setHideDot(!hideDot)}>
              Hide dotfiles
            </Chip>
            <label className="md-sort">
              <span>Sort</span>
              <Select
                bare
                size="small"
                label="Sort by"
                value={sort}
                onChange={(v) => setSort(v as SortKey)}
                options={SORTS.map(([k, label]) => ({ value: k, label }))}
              />
              <IconButton
                label={
                  desc
                    ? "Sorted descending, switch to ascending"
                    : "Sorted ascending, switch to descending"
                }
                size="small"
                onPress={() => setDesc(!desc)}
              >
                <ArrowUpIcon
                  size={14}
                  strokeWidth={2}
                  style={{
                    transform: desc ? "scaleY(-1)" : undefined,
                    transition: "transform 160ms ease",
                  }}
                />
              </IconButton>
            </label>
          </div>
          {!filtered && (here !== "" || subfolders.length > 0) && (
            <nav className="md-crumbs" aria-label="Folder">
              <Button
                variant="ghost"
                size="small"
                disabled={here === ""}
                onPress={() => setHere("")}
              >
                {root || "Media"}
              </Button>
              {crumbs.map((name, i) => {
                const to = crumbs.slice(0, i + 1).join("/");
                return (
                  <span key={to} className="md-crumb">
                    <span aria-hidden="true">/</span>
                    <Button
                      variant="ghost"
                      size="small"
                      disabled={to === here}
                      onPress={() => setHere(to)}
                    >
                      {name}
                    </Button>
                  </span>
                );
              })}
            </nav>
          )}
          <div className={`md-body${selected ? " has-panel" : ""}`}>
            {shown.length === 0 && subfolders.length === 0 ? (
              <section className="pr-start" aria-labelledby="pr-start-title">
                <h2 id="pr-start-title">
                  {items.length === 0 ? "No media yet" : "Nothing matches"}
                </h2>
                <p>
                  {items.length === 0
                    ? "Add images or downloadable files here, or drop them on the window."
                    : hideDot
                      ? "Dotfiles are hidden. Turn off Hide dotfiles to see them, or try another kind."
                      : "Try another kind, or clear a filter."}
                </p>
              </section>
            ) : view === "grid" ? (
              <CheckboxGroup {...boxes}>
                {({ box }) => (
                  <ul className="md-grid" aria-label="Media">
                    {subfolders.map(([name, count]) => (
                      <li key={`folder:${here}/${name}`} className="md-cell md-dir">
                        <RowButton
                          appearance="tile"
                          vertical
                          aria-label={`Open folder ${name}`}
                          onClick={() => enter(name)}
                        >
                          <span className="md-th">
                            <FolderGlyph />
                          </span>
                          <span className="md-tn">
                            <span className="a">{name}</span>
                          </span>
                          <span className="md-tm">
                            {count} {count === 1 ? "file" : "files"}
                          </span>
                        </RowButton>
                      </li>
                    ))}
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
                        box={box}
                        onCopy={(i) => void copy([i])}
                      />
                    ))}
                  </ul>
                )}
              </CheckboxGroup>
            ) : (
              <CheckboxGroup {...boxes}>
                {({ box }) => (
                  <div className="md-table" role="table" aria-label="Media">
                    <div className="md-tr h" role="row">
                      <span />
                      <span>Name</span>
                      <span>Size</span>
                      <span>Format</span>
                      <span>Used in</span>
                      <span>Alt</span>
                    </div>
                    {subfolders.map(([name, count]) => (
                      <div key={`folder:${here}/${name}`} className="md-rw md-dir">
                        <span aria-hidden="true" />
                        <RowButton
                          appearance="mediaRow"
                          role="row"
                          aria-label={`Open folder ${name}`}
                          onClick={() => enter(name)}
                        >
                          <span className="md-th sm">
                            <FolderGlyph />
                          </span>
                          <span>
                            <b>{name}</b>
                          </span>
                          <span>
                            {count} {count === 1 ? "file" : "files"}
                          </span>
                          <span />
                          <span />
                          <span />
                        </RowButton>
                      </div>
                    ))}
                    {shown.map((item) => (
                      <Row
                        key={item.id}
                        bridge={bridge}
                        siteId={siteId}
                        item={item}
                        on={item.id === selectedId}
                        chosen={picked.includes(item.id)}
                        onPick={pick}
                        box={box}
                      />
                    ))}
                  </div>
                )}
              </CheckboxGroup>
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
                onEdit={(i) => editItem(i)}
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
                afterEdit(ref, r);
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
          {page.nextCursor && (
            <Button onPress={() => void more()} disabled={loadingMore}>
              <Busy busy={loadingMore} busyLabel="Loading…" label="Show more" />
            </Button>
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
  box,
  onCopy,
}: {
  bridge: Bridge;
  siteId: string;
  item: MediaItem;
  on: boolean;
  chosen: boolean;
  anyChosen: boolean;
  onPick(item: MediaItem, e?: PickEvent): void;
  box: CheckboxGroupRows["box"];
  onCopy(item: MediaItem): void;
}) {
  const name = mediaName(item);
  const { stem, ext } = splitName(name);
  return (
    <li className={`md-cell${chosen ? " chosen" : ""}${anyChosen ? " any" : ""}`}>
      <RowButton
        appearance="tile"
        pressed={on || chosen}
        active={on || chosen}
        vertical
        aria-label={name}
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
      </RowButton>
      {box({ id: item.id, label: `Select ${name}` }, "md-sel")}
      <span className="md-copy">
        <Button
          variant="ghost"
          size="small"
          aria-label={`Copy path of ${name}`}
          onPress={() => onCopy(item)}
        >
          Copy path
        </Button>
      </span>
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
  box,
}: {
  bridge: Bridge;
  siteId: string;
  item: MediaItem;
  on: boolean;
  chosen: boolean;
  onPick(item: MediaItem, e?: PickEvent): void;
  box: CheckboxGroupRows["box"];
}) {
  const name = mediaName(item);
  const alt = item.kind === "image" ? (item.metadata.alt !== null ? "ok" : "none") : "";
  return (
    <div className="md-rw">
      {box({ id: item.id, label: `Select ${name}` }, "md-sel inrow")}
      <RowButton
        appearance="mediaRow"
        role="row"
        active={on || chosen}
        aria-selected={chosen}
        aria-current={on ? "true" : undefined}
        aria-label={name}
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
      </RowButton>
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

  useCommands([
    {
      id: "media.close-details",
      title: "Close the details panel",
      keys: "Escape",
      palette: false,
      allowInInputs: true,
      preventDefault: false,
      // A textarea keeps its Escape (e.g. to leave a caption it is editing).
      run: () => {
        if (!(document.activeElement instanceof HTMLTextAreaElement)) onClose();
      },
    },
  ]);

  return (
    <DockedPanel className="md-panel" label={`Details for ${mediaName(item)}`}>
      <div className="md-ph">
        <b>
          {dirty && <span className="md-udot" role="img" aria-label="Unsaved changes" />}
          <span className="md-pn">{mediaName(item)}</span>
        </b>
        <IconButton label="Close" onPress={onClose}>
          ✕
        </IconButton>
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
          <Notice kind="warn">
            This image is {formatSize(item.size)}, over the 500 KB Health allows. Resize or compress
            it before publishing.
          </Notice>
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
        {error && <Notice kind="error">{error}</Notice>}
      </div>
      <FilePicker
        inputRef={replaceInput}
        accept="image/*"
        label="Choose the replacement file"
        onFiles={([f]) => void replace(f!)}
      />
      <div className="md-pf">
        <Menu
          label="More"
          placement="top"
          items={[
            { label: "Copy path", onSelect: () => onCopy(item) },
            ...(inRepo
              ? [
                  {
                    label: "Replace file…",
                    disabled: !online || replacing,
                    title: offTip,
                    onSelect: () => replaceInput.current?.click(),
                  },
                ]
              : []),
            ...(removable
              ? [
                  {
                    label: "Remove from site…",
                    danger: true,
                    disabled: !online,
                    title: offTip,
                    onSelect: () => onRemove(item),
                  },
                ]
              : []),
          ]}
        />
        <span style={{ flex: 1 }} />
        {editable && (
          <Button
            disabled={!online}
            title={offTip ?? "Convert, crop, resize, add a background"}
            onPress={() => onEdit(item)}
          >
            Edit image
          </Button>
        )}
        <Button onPress={onClose}>Close</Button>
        <Button
          variant="primary"
          disabled={!dirty || !!saving || !online}
          title={offTip}
          onPress={() => void save()}
        >
          <Busy busy={!!saving} busyLabel="Saving…" label="Save as draft" />
        </Button>
      </div>
    </DockedPanel>
  );
}
