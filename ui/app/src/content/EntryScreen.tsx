import { DrawerPills, IconButton, RefreshIcon } from "@omasiv/components";
import { serviceTabFor, type ServiceTab } from "../settings/settingsTabs";
import { useTempDrawer } from "./useTempDrawer";
import { ResizeHandle, useInspectorWidth } from "./inspectorWidth";
import {
  Badge,
  Button,
  Chip,
  Dialog,
  Disclosure,
  Kbd,
  Menu,
  Notice,
  TitleInput,
  Tooltip,
  toast,
} from "@omasiv/components";
import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import {
  conflictOf,
  errorText,
  isOffline,
  unboundMediaOf,
  type AtprotoOutcome,
  type Bridge,
  type Collection,
  type DraftRef,
  type Entry,
  type EntryAtproto,
  type EntryBluesky,
  type EntryCrosspost,
  type EntryLinks,
  type EntryRef,
  type FieldIssue,
  type PublishResult,
  type SaveResult,
  type SiteSummary,
  type SiteCopyChoices,
} from "@omasiv/bridge";
import {
  EntryForm,
  formDiff,
  MediaContext,
  SuggestionsContext,
  ValidationList,
  type MediaHooks,
} from "@omasiv/forms";
import { fileToBase64 } from "./media";
import {
  MarkdownEditor,
  OutlineRail,
  outline,
  Preview,
  StatusLine,
  type EditorCommand,
  type MediaPickerApi,
} from "@omasiv/editor";
import {
  ChecklistPanel,
  Inspector,
  LivePreviewPane,
  PreviewTab,
  RelationsPanel,
  type CheckRow,
  type InspectorTab,
} from "./panel";
import { useCommands } from "@omasiv/commands";
import { usePaletteSource } from "@omasiv/palette";
import { PageHeader } from "../shell/PageHeader";
import { ConflictDialog } from "./ConflictDialog";
import { MediaPicker } from "../media/MediaPicker";
import { useStoragePrompt } from "./useStoragePrompt";
import { useDirtyGuard } from "../shell/dirty";
import { DeployStatus } from "./DeployStatus";
import { EntryBanners } from "./EntryBanners";
import { PublishReview } from "./PublishReview";
import { keepMine } from "./resolveDraft";
import { explain, useOnline } from "../sync";
import { EntryHistory } from "./EntryHistory";
import { RepairImages } from "../media/RepairImages";
import { EntryOps } from "./EntryOps";
import { CrossPostCards, statusOf } from "../crosspost";
import { FediversePanel } from "./FediversePanel";
import { librarySource } from "../library/source";
import { notifyHeld } from "../held";
import { Busy, SkelEditor } from "../loading";
import { SiteCopyDialog } from "../sitecopy";
import { SITE_COPY_RESUME_KEY } from "../sitecopy/useSiteCopy";
import type { PreferenceStore } from "@omasiv/theme";
import {
  attachEntryToMap,
  findEntryResearch,
  type EntryResearch,
  PLAN_WORDS,
} from "../maps/planDraft";
import { ResearchPane } from "../maps/ResearchPane";
import type { Screen } from "../shell/nav";
import { CreateMapDialog } from "../maps/CreateMapDialog";

const message = errorText;
const offlineText = (e: unknown, needs: string) =>
  isOffline(e) ? explain(e, needs) : errorText(e);
const sameContent = (a: Entry, b: Entry) =>
  a.body === b.body &&
  JSON.stringify(a.fields) === JSON.stringify(b.fields) &&
  JSON.stringify(a.keys) === JSON.stringify(b.keys);

export interface EntryScreenProps {
  bridge: Bridge;
  siteId: string;
  collection: Collection;
  /** Named entryRef: `ref` is taken by React. */
  entryRef: EntryRef;
  onDirty(dirty: boolean): void;
  onSaved(result: SaveResult): void;
  /** Called after a publish, discard or direct save, so lists and counts refresh. */
  onChanged?(): void;
  /** The entry no longer exists (a new entry's draft was discarded). */
  onGone?(): void;
  /** Whether a direct save ("Save & publish") was already confirmed this session. */
  directConfirmed?: boolean;
  onDirectConfirmed?(): void;
  /** Goes up after each background sync: the screen checks whether the entry changed elsewhere. */
  generation?: number;
  /** A save, publish or discard is in flight. */
  onBusy?(busy: boolean): void;
  /** The site's collections, for moving an entry to another. */
  collections?: Collection[];
  /** Open another entry (a copy, a moved entry). */
  onOpen?(ref: EntryRef): void;
  /** Opens with this body line revealed (from Health). */
  initialLine?: number;
  /** Opens Settings > Services, to sign in to a cross-post destination again. */
  onOpenServices?(tab: ServiceTab): void;
  sites?: SiteSummary[];
  preferences?: PreferenceStore;
  onAddSite?(): void;
  onConfigureMedia?(siteId: string, collection: string, choices: Partial<SiteCopyChoices>): void;
  onOpenSiteEntry?(siteId: string, ref: DraftRef["entry"]): void;
  /** Opens a map in the Maps screen. */
  onOpenMap?(mapId: string): void;
  /** Opens a research item's own screen. */
  onOpenResearchPage?(screen: Screen): void;
}

/** The entry's cross-post skips: `crosspost: {bluesky: false}` (ADR 0056). */
const skipsOf = (fields: Record<string, unknown>): Record<string, unknown> =>
  typeof fields.crosspost === "object" && fields.crosspost !== null
    ? (fields.crosspost as Record<string, unknown>)
    : {};

/** Edit one entry: the form, the body and its preview, Save draft. */
/** The inspector's panels, as the editor's right rail lists them. */
const INSPECTOR_RAIL = [
  { id: "preview", label: "Preview", icon: "preview", title: "Show or hide the preview" },
  {
    id: "checklist",
    label: "Checklist",
    icon: "checklist",
    title: "What to check before publishing",
  },
  {
    id: "crosspost",
    label: "Cross-post",
    icon: "crosspost",
    title: "Where this entry is cross-posted",
  },
  {
    id: "links",
    label: "Links",
    icon: "links",
    title: "Links out of and into this entry",
  },
  {
    id: "relations",
    label: "Relations",
    icon: "relations",
    title: "Entries related to this one",
  },
  {
    id: "info",
    label: "Info",
    icon: "info",
    title: "Properties and earlier versions of this entry",
  },
] as const;

export function EntryScreen({
  bridge,
  siteId,
  collection,
  entryRef,
  onDirty,
  onSaved,
  onChanged,
  onGone,
  directConfirmed = false,
  onDirectConfirmed,
  generation = 0,
  onBusy,
  collections = [],
  onOpen,
  initialLine,
  onOpenServices,
  sites = [],
  preferences,
  onAddSite,
  onConfigureMedia,
  onOpenSiteEntry,
  onOpenMap,
  onOpenResearchPage,
}: EntryScreenProps) {
  // A quote from the research pane, inserted at the cursor; a new object asks again.
  const [quote, setQuote] = useState<{ text: string } | null>(null);
  const references = useMemo(() => librarySource(bridge), [bridge]);
  const [mediaPick, setMediaPick] = useState<MediaPickerApi | null>(null);
  // An image field's "Choose image": the library picker, resolved with what the person chose.
  const [fieldPick, setFieldPick] = useState<{
    media?: string;
    done(v: string | "upload" | undefined): void;
  } | null>(null);
  // Values other entries of the collection use, for suggestions; none if they can't be read.
  const [used, setUsed] = useState<Record<string, string[]>>({});
  useEffect(() => {
    let live = true;
    void bridge.suggestValues(siteId, entryRef.collection).then(
      (vs) => live && setUsed(Object.fromEntries(vs.map((v) => [v.field, v.values]))),
      () => {},
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, entryRef.collection]);
  const [deployRev, setDeployRev] = useState("");
  const [entry, setEntry] = useState<Entry | null>(null);
  const [values, setValues] = useState<Record<string, unknown>>({});
  const [body, setBody] = useState("");
  const [bodyTouched, setBodyTouched] = useState(false);
  const [editorKey, setEditorKey] = useState(0);
  const [error, setError] = useState("");
  const [conflict, setConflict] = useState(false);
  const [kept, setKept] = useState<{ fields: Record<string, unknown>; body: string } | null>(null);
  const [status, setStatus] = useState("");
  const [saving, setSaving] = useState(false);
  const [inspector, setInspector] = useState<InspectorTab>("preview");
  const [cursorLine, setCursorLine] = useState(1);
  const [readingLine, setReadingLine] = useState<number | undefined>();
  const [savedAt, setSavedAt] = useState<Date | null>(null);
  const [repairRequest, setRepairRequest] = useState(0);
  const [opRequest, setOpRequest] = useState<
    { op: "duplicate" | "move" | "delete"; n: number } | undefined
  >();
  const askOp = (op: "duplicate" | "move" | "delete") =>
    setOpRequest((r) => ({ op, n: (r?.n ?? 0) + 1 }));
  const [brokenImages, setBrokenImages] = useState(0);
  const [focusMode, setFocusMode] = useState(false);
  // Fields and the preview are drawers beside the page, closed so the writing comes first; one at a
  // time.
  const [showInspector, setShowInspector] = useState(false);
  const [showFields, setShowFields] = useState(false);
  // The map this entry is on and what it links to: undefined while loading, null when on no map.
  // The rail's Research icon opens the pane; without a map the pane offers to make one.
  const [showResearch, setShowResearch] = useState(false);
  const [researchMaps, setResearchMaps] = useState<EntryResearch[] | null | undefined>(undefined);
  // The map the pane shows when the entry is on several; falls back to the first.
  const [pickedMapId, setPickedMapId] = useState<string | null>(null);
  const entryResearch =
    researchMaps === undefined || researchMaps === null
      ? researchMaps
      : (researchMaps.find((r) => r.mapId === pickedMapId) ?? researchMaps[0] ?? null);
  const [researchVersion, setResearchVersion] = useState(0);
  const [creatingMap, setCreatingMap] = useState(false);
  useEffect(() => {
    let live = true;
    setResearchMaps(undefined);
    findEntryResearch(bridge, siteId, entryRef.path).then(
      (r) => live && setResearchMaps(r.length > 0 ? r : null),
      () => live && setResearchMaps(null),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, entryRef.path, researchVersion]);
  useTempDrawer(
    showInspector || showFields,
    useCallback(() => {
      setShowInspector(false);
      setShowFields(false);
    }, []),
  );
  // Wide preview: the fields fold away and the body and the inspector split the window.
  const [widePreview, setWidePreview] = useState(false);
  const [inspectorWidth, setInspectorWidth] = useInspectorWidth();
  const workRef = useRef<HTMLDivElement>(null);
  // The body editor's formats and inserts, shown in the palette while this entry is open.
  const [editorActions, setEditorActions] = useState<EditorCommand[]>([]);
  // Its own group, which leads whenever ⌘K is opened from the text.
  usePaletteSource(
    useMemo(
      () => ({
        id: "editor",
        title: "Format and insert",
        focus: ".pe-editor-wrap",
        limit: 24,
        items: editorActions.map((a) => ({ id: a.id, title: a.title, on: a.active, run: a.run })),
      }),
      [editorActions],
    ),
  );

  const [links, setLinks] = useState<EntryLinks | null>(null);
  const [linksError, setLinksError] = useState("");
  const brokenLinks = links
    ? links.outgoing.filter((l) => l.status !== "ok" && l.status !== "unchecked").length
    : 0;
  // A rail tab opens the inspector on its panel; the open tab's button closes it.
  const openInspector = (id: InspectorTab) => {
    if (showInspector && inspector === id) {
      setShowInspector(false);
      return;
    }
    setInspector(id);
    setShowInspector(true);
    setShowFields(false);
  };
  // Moves the editor to a body line (from the publish review's fix-first list).
  const [reveal, setReveal] = useState<{ line: number } | undefined>(
    initialLine ? { line: initialLine } : undefined,
  );
  // The body the editor was mounted with; saves do not remount it.
  const [loadedBody, setLoadedBody] = useState("");
  const [draftName, setDraftName] = useState("");
  const [confirm, setConfirm] = useState<"" | "discard" | "direct" | "overwrite">("");
  const [copyPrompt, setCopyPrompt] = useState(false);
  const [copySource, setCopySource] = useState<Entry | null>(null);
  const [copyResume, setCopyResume] = useState<{
    siteId: string;
    collection: string;
    choices?: Partial<SiteCopyChoices>;
  } | null>(null);
  // The published file changed since this draft began (core: DraftChanges.behind).
  const [behind, setBehind] = useState(false);
  // The draft the publish review is open on (its tip when it opened), and whether the screen leaves when it closes.
  const [reviewing, setReviewing] = useState<DraftRef | null>(null);
  const goneOnClose = useRef(false);
  const online = useOnline();
  const [resolving, setResolving] = useState<DraftRef | null>(null);
  const [changedElsewhere, setChangedElsewhere] = useState(false);
  // An S3 media target with no storage identity on this device: the dialog
  // choosing one. Every upload waiting on a target shares one promise.
  const { ask: askForStorage, dialog: storageDialog } = useStoragePrompt(bridge, siteId);
  // The entry as of now, for uploads that finish after other changes.
  const entryNow = useRef<Entry | null>(null);
  entryNow.current = entry;
  // The base the next write must send. Writes that carry it (saves, uploads)
  // run one at a time and read it when they start, so overlapping ones never
  // send a stale base; each sets it as soon as it lands.
  const base = useRef("");
  const chain = useRef<Promise<unknown>>(Promise.resolve());
  const serial = useCallback(<T,>(job: () => Promise<T>): Promise<T> => {
    const p = chain.current.then(job, job);
    chain.current = p.catch(() => undefined);
    return p;
  }, []);
  // Revisions this screen wrote: a sync seeing them is not "changed elsewhere".
  const ownRevs = useRef(new Set<string>());
  const [uploading, setUploading] = useState(0);
  const changedRef = useRef(onChanged);
  changedRef.current = onChanged;
  // Preview and thumbnails: one fetch per image while the screen is open.
  const imageCache = useRef(new Map<string, Promise<string | undefined>>());

  const load = useCallback(
    async (ifClean = false) => {
      try {
        const e = await bridge.getEntry(siteId, entryRef);
        if (e.source === "draft") {
          const ds = await bridge.listDrafts(siteId);
          setDraftName(
            ds.find((d) => d.draft.rev === e.base)?.draft.name ??
              ds.find((d) => d.draft.entry.path === e.ref.path)?.draft.name ??
              "",
          );
        }
        if (ifClean && dirtyRef.current) {
          setChangedElsewhere(true);
          return false;
        }
        base.current = e.base;
        imageCache.current.clear();
        setEntry(e);
        setValues(structuredClone(e.fields));
        setBody(e.body);
        setLoadedBody(e.body);
        setBodyTouched(false);
        setEditorKey((k) => k + 1);
        setError("");
        setConflict(false);
        setChangedElsewhere(false);
        return true;
      } catch (e) {
        setError(message(e));
        return false;
      }
    },
    [bridge, siteId, entryRef],
  );

  useEffect(() => {
    setEntry(null);
    setKept(null);
    setStatus("");
    void load();
  }, [load]);

  useEffect(() => {
    if (!entry || !preferences || copySource) return;
    try {
      const resume = JSON.parse(preferences.get(SITE_COPY_RESUME_KEY) ?? "null") as {
        sourceSiteId: string;
        sourcePath: string;
        destinationSiteId: string;
        collection: string;
        choices?: Partial<SiteCopyChoices>;
      } | null;
      if (resume?.sourceSiteId === siteId && resume.sourcePath === entry.ref.path) {
        setCopyResume({
          siteId: resume.destinationSiteId,
          collection: resume.collection,
          choices: resume.choices,
        });
        setCopySource(entry);
      }
    } catch {
      /* a malformed local resume hint is ignored */
    }
  }, [entry, preferences, copySource, siteId]);

  // The body's images go to the body field's media target, if it names one.
  const bodyMedia = collection.fields.find(
    (f) => f.name === "body" && f.type === "markdown",
  )?.media;
  const diff = useMemo(
    () => (entry ? formDiff(entry.fields, values) : { fields: {}, delete: [] }),
    [entry, values],
  );
  const bodyChanged = !!entry && bodyTouched && body !== entry.body;
  // The rules the entry breaks as it stands (ADR 0033): asked of the core, which owns them, after a pause in typing.
  const [issues, setIssues] = useState<FieldIssue[]>([]);
  const asked = useRef(false);
  const validationKey = entry
    ? JSON.stringify([entry.ref.path, entry.base, diff, bodyChanged ? body : null])
    : "";
  useEffect(() => {
    if (!entry || entry.readOnly) return;
    const e = entry;
    const timer = setTimeout(
      () => {
        bridge
          .validateEntry(siteId, {
            ref: e.ref,
            base: e.base,
            fields: diff.fields,
            delete: diff.delete,
            body: bodyChanged ? body : undefined,
          })
          .then(setIssues, () => {});
      },
      asked.current ? 400 : 0,
    );
    asked.current = true;
    return () => clearTimeout(timer);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bridge, siteId, validationKey]);
  const dirty = Object.keys(diff.fields).length > 0 || diff.delete.length > 0 || bodyChanged;

  const busy = saving || uploading > 0;
  // The entry's atproto state; refreshed whenever the entry is (re)loaded.
  const [atp, setAtp] = useState<EntryAtproto | null>(null);
  const [alsoAtproto, setAlsoAtproto] = useState(false);
  // Where the entry goes and has gone, for every cross-post destination (ADR 0056).
  const [cross, setCross] = useState<EntryCrosspost | null>(null);
  // The entry's Bluesky state: its own, with no need for Standard.site (ADR 0055).
  const [bsky, setBsky] = useState<EntryBluesky | null>(null);
  const loadAtproto = useCallback(
    async (e: Entry) => {
      try {
        setAtp(
          await bridge.getEntryAtproto(siteId, e.ref, e.source === "draft" ? e.base : undefined),
        );
      } catch {
        setAtp(null); // the PDS is unreachable: the editor works without it
      }
    },
    [bridge, siteId],
  );
  const entryKey = entry ? `${entry.source}:${entry.base}` : "";
  const hasCross =
    !!entry && !entry.pending && !!cross?.destinations.some((d) => d.state !== "off");
  const crossNeeds = (cross?.destinations ?? []).filter(
    (d) => d.state !== "off" && statusOf(d, { draft: entry?.source === "draft" }).tone === "warn",
  ).length;
  useEffect(() => {
    if (entryNow.current) void loadAtproto(entryNow.current);
  }, [entryKey, loadAtproto]);
  useEffect(() => {
    if (!entryNow.current) return;
    let live = true;
    bridge.getEntryCrosspost(siteId, entryNow.current.ref).then(
      (c) => live && setCross(c),
      () => live && setCross(null),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, entryKey]);
  const loadBluesky = useCallback(
    async (e: Entry) => {
      setBsky(await bridge.getEntryBluesky(siteId, e.ref).catch(() => null));
    },
    [bridge, siteId],
  );
  useEffect(() => {
    if (entryNow.current) void loadBluesky(entryNow.current);
  }, [entryKey, loadBluesky]);
  const atprotoNote = (o?: AtprotoOutcome) =>
    !o
      ? ""
      : o.state === "published"
        ? " and on atproto"
        : o.state === "deleted"
          ? "; its atproto document was deleted too"
          : o.state === "pending"
            ? "; the atproto record is waiting (Retry)"
            : "; sign in to atproto to publish the record";
  useEffect(() => {
    onBusy?.(busy || !!reviewing);
  }, [busy, reviewing, onBusy]);
  // Leaving mid-action must not keep background sync paused.
  useEffect(() => () => onBusy?.(false), [onBusy]);

  // After a background sync: a clean screen reloads quietly; a dirty one keeps
  // its text and says the entry moved (the next save would be a conflict).
  // A published entry's base is the whole branch's revision, so it moves with
  // any commit: compare what the user sees instead.
  const seenGeneration = useRef(generation);
  const checkPending = useRef(false);
  const dirtyRef = useRef(dirty);
  dirtyRef.current = dirty;
  if (generation !== seenGeneration.current) {
    seenGeneration.current = generation;
    checkPending.current = true;
  }
  useEffect(() => {
    if (!checkPending.current || !entry || busy) return;
    checkPending.current = false;
    const opened = entry;
    bridge.getEntry(siteId, entryRef).then(
      (e) => {
        if (ownRevs.current.has(e.base)) return;
        const moved =
          e.source !== opened.source ||
          (e.source === "draft" ? e.base !== opened.base : !sameContent(e, opened));
        if (!moved) return;
        if (dirtyRef.current) setChangedElsewhere(true);
        else void load();
      },
      () => setChangedElsewhere(true),
    );
  }, [generation, entry, busy, bridge, siteId, entryRef, load]);

  const reported = useRef<boolean | null>(null);
  useEffect(() => {
    if (reported.current !== dirty) {
      reported.current = dirty;
      onDirty(dirty);
    }
  }, [dirty, onDirty]);

  const save = useCallback(async (): Promise<SaveResult | null> => {
    if (!entry || !dirty || saving || entry.readOnly) return null;
    setSaving(true);
    setError("");
    setStatus("");
    // What this save sends becomes the new baseline. The form is not reloaded,
    // so anything typed while the save is in flight stays (and stays dirty).
    const sentFields = Object.fromEntries(
      Object.entries(structuredClone(values)).filter(([, v]) => v !== undefined),
    );
    const sentBody = bodyChanged ? body : undefined;
    try {
      const r = await serial(async () => {
        const out = await bridge.saveDraft(siteId, {
          ref: entry.ref,
          base: base.current,
          fields: diff.fields,
          delete: diff.delete,
          // Only a body the user edited is sent, so untouched line endings stay as they are.
          body: sentBody,
        });
        base.current = out.draft.rev;
        ownRevs.current.add(out.draft.rev);
        return out;
      });
      setStatus(r.changed ? "Saved to draft" : "No changes");
      if (r.changed) setSavedAt(new Date());
      if (r.changed) setDraftName(r.draft.name);
      setKept(null);
      setEntry(
        (e) =>
          e && {
            ...e,
            fields: sentFields,
            keys: [
              ...e.keys.filter((k) => k in sentFields),
              ...Object.keys(sentFields).filter((k) => !e.keys.includes(k)),
            ],
            body: sentBody ?? e.body,
            base: r.draft.rev,
            source: r.changed ? "draft" : e.source,
          },
      );
      onSaved(r);
      saved.current = true;
      return r;
    } catch (e) {
      setError(message(e));
      setConflict(!!conflictOf(e));
      return null;
    } finally {
      setSaving(false);
    }
  }, [bridge, siteId, entry, dirty, saving, diff, bodyChanged, body, values, onSaved, serial]);
  const beginSiteCopy = async () => {
    if (!entry || entry.readOnly || entry.pending || (!onOpen && !onOpenSiteEntry)) return;
    if (dirty) {
      setCopyPrompt(true);
      return;
    }
    setCopySource(entry);
    setCopyPrompt(false);
  };
  const saveAndContinueCopy = async () => {
    const current = entry;
    if (!current) return;
    const out = await save();
    if (!out) return;
    setCopyPrompt(false);
    setCopySource({
      ...current,
      fields: structuredClone(values),
      body: bodyChanged ? body : current.body,
      base: out.draft.rev,
      source: "draft",
      readOnly: false,
    });
  };
  // Records or clears a skip on the entry from the publish review. The review only opens on a saved
  // draft, so this saves just that field, then points the review at the new draft revision.
  const setCrossSkip = async (id: string, skipped: boolean, review = true) => {
    if (!entry || dirty || saving) return;
    const next = { ...skipsOf(entry.fields) };
    if (skipped) next[id] = false;
    else delete next[id];
    const has = Object.keys(next).length > 0;
    setSaving(true);
    setError("");
    try {
      const r = await serial(async () => {
        const out = await bridge.saveDraft(siteId, {
          ref: entry.ref,
          base: base.current,
          fields: has ? { crosspost: next } : {},
          delete: has ? [] : ["crosspost"],
        });
        base.current = out.draft.rev;
        ownRevs.current.add(out.draft.rev);
        return out;
      });
      const fields = { ...entry.fields };
      if (has) fields.crosspost = next;
      else delete fields.crosspost;
      setValues(structuredClone(fields));
      if (r.changed) setDraftName(r.draft.name);
      setEntry(
        (e) =>
          e && {
            ...e,
            fields,
            keys: has
              ? e.keys.includes("crosspost")
                ? e.keys
                : [...e.keys, "crosspost"]
              : e.keys.filter((k) => k !== "crosspost"),
            base: r.draft.rev,
            source: r.changed ? "draft" : e.source,
          },
      );
      onSaved(r);
      if (review) setReviewing({ name: r.draft.name, rev: r.draft.rev, entry: entry.ref });
    } catch (e) {
      setError(message(e));
    } finally {
      setSaving(false);
    }
  };

  // Tells the app about unsaved work, so leaving or anything destructive asks first (Save draft, Discard, Cancel).
  const saved = useRef(true);
  useDirtyGuard(`entry:${entryRef.path}`, {
    dirty,
    label: typeof values.title === "string" && values.title ? values.title : entryRef.path,
    save: async () => {
      if (!dirty) return true;
      saved.current = false;
      await save();
      return saved.current;
    },
  });

  const media = useMemo<MediaHooks>(() => {
    const refused = (m: string) =>
      /answered 40[13]|InvalidAccessKeyId|SignatureDoesNotMatch/.test(m);
    const upload = async (
      file: File,
      target: string | undefined,
      retried: boolean,
      attachment?: boolean,
    ): Promise<string> => {
      const data = await fileToBase64(file);
      try {
        return await serial(async () => {
          const e = entryNow.current;
          if (!e) throw new Error("The entry is not loaded");
          const r = await bridge.addMedia(siteId, {
            entry: e.ref,
            base: base.current,
            name: file.name,
            data,
            attachment,
            ...(target ? { media: target } : {}),
          });
          if (r.draft) {
            const d = r.draft;
            base.current = d.rev;
            ownRevs.current.add(d.rev);
            // The image went into the entry's draft: that is the entry's new base. The form is not reloaded.
            setEntry((cur) => cur && { ...cur, base: d.rev, source: "draft" });
            setDraftName(d.name);
            changedRef.current?.();
          }
          if (r.warnings?.length) setStatus(r.warnings.join(" "));
          return r.url;
        });
      } catch (err) {
        const msg = isOffline(err) ? explain(err, "Uploading to object storage") : message(err);
        const unbound = unboundMediaOf(err);
        if (unbound !== null && !retried) {
          if (await askForStorage(unbound)) return upload(file, target, true, attachment);
          throw new Error("Upload cancelled: no storage chosen");
        }
        if (refused(msg))
          throw new Error(`${msg}. Check this storage's keys in Settings → Object storage.`);
        if (conflictOf(err)) {
          setError(msg);
          setConflict(true);
        }
        throw new Error(msg);
      }
    };
    return {
      upload: async (file, target, attachment) => {
        setUploading((n) => n + 1);
        try {
          return await upload(file, target, false, attachment);
        } finally {
          setUploading((n) => n - 1);
        }
      },
      pick: (target) => new Promise((done) => setFieldPick({ media: target, done })),
      resolve: (src) => {
        const e = entryNow.current;
        if (!e) return Promise.resolve(undefined);
        let hit = imageCache.current.get(src);
        if (!hit) {
          hit = bridge.getMedia(siteId, e.ref, src).then(
            (m) => `data:${m.mime};base64,${m.data}`,
            () => undefined,
          );
          imageCache.current.set(src, hit);
        }
        return hit;
      },
    };
  }, [bridge, siteId, serial, askForStorage]);

  const draftRef = (): DraftRef | null =>
    entry && entry.source === "draft" && draftName
      ? { name: draftName, rev: entry.base, entry: entry.ref }
      : null;

  // Whether the published file moved under this draft: checked after every load and sync.
  useEffect(() => {
    const d = draftRef();
    if (!d) {
      setBehind(false);
      return;
    }
    let live = true;
    bridge.getDraftChanges(siteId, d).then(
      (c) => live && setBehind(c.behind),
      () => live && setBehind(false),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, entry?.base, entry?.source, draftName, generation]);

  // Runs a publish-side action; a "path" conflict opens the dialog, "stale" offers Reload.
  const run = async (
    what: string,
    fn: () => Promise<void>,
    needs = "This",
    toastErrors = false,
  ) => {
    setSaving(true);
    setError("");
    setStatus("");
    setConfirm("");
    try {
      await fn();
      onChanged?.();
    } catch (e) {
      const c = conflictOf(e);
      if (c?.kind === "path" && draftRef()) setResolving(draftRef());
      else if (toastErrors && !c)
        toast({ title: `${what}: ${offlineText(e, needs)}`, kind: "error" });
      else {
        setError(`${what}: ${offlineText(e, needs)}`);
        setConflict(!!c);
      }
    } finally {
      setSaving(false);
    }
  };

  // Publishing goes through the review: what changes, then the push and the deploy.
  const openReview = () => {
    const d = draftRef();
    if (!d || dirty) return;
    setError("");
    setStatus("");
    setReviewing(d);
  };

  const published = async (r: PublishResult) => {
    setAlsoAtproto(false);
    setDeployRev(r.mainRev);
    onChanged?.();
    if (entry?.pending === "delete") {
      goneOnClose.current = true;
      return;
    }
    await load();
    setStatus(`Draft published${atprotoNote(r.atproto)}`);
  };

  const closeReview = () => {
    setReviewing(null);
    if (goneOnClose.current) {
      goneOnClose.current = false;
      onGone?.();
    }
  };

  const discard = () => {
    const d = draftRef();
    if (!d) return;
    void run(
      "Discard failed",
      async () => {
        await bridge.discardDraft(siteId, d);
        await afterDiscard();
      },
      "Discarding a draft that is on your host",
    );
  };

  const afterDiscard = async () => {
    setDraftName("");
    try {
      await bridge.getEntry(siteId, entryRef);
    } catch {
      onGone?.(); // a new entry: only its draft existed
      return;
    }
    await load();
    setStatus("Draft discarded");
  };

  const saveDirect = () => {
    if (!entry || !dirty) return;
    if (!directConfirmed && confirm !== "direct") {
      setConfirm("direct");
      return;
    }
    onDirectConfirmed?.();
    void run(
      "Save & publish failed",
      async () => {
        const r = await bridge.saveDirect(siteId, {
          ref: entry.ref,
          base: entry.base,
          fields: diff.fields,
          delete: diff.delete,
          body: bodyChanged ? body : undefined,
        });
        await load();
        notifyHeld();
        setStatus(
          `Saved. Not on your site yet — push changes when you're ready.${atprotoNote(r.atproto)}`,
        );
      },
      "Saving to the published site",
    );
  };

  useCommands([
    {
      id: "save",
      title: "Save draft",
      keys: "$mod+s",
      group: "Edit",
      allowInInputs: true,
      run: () => void save(),
    },
    {
      id: "copy-to-site",
      title: "Copy to another site",
      group: "Entry",
      enabled: !!entry && !entry.readOnly && !entry.pending,
      run: () => void beginSiteCopy(),
    },
    {
      id: "focus",
      title: focusMode ? "Leave focus mode" : "Focus mode",
      keys: "$mod+Shift+f",
      group: "Edit",
      allowInInputs: true,
      enabled: !entry?.readOnly,
      run: () => setFocusMode((v) => !v),
    },
    {
      id: "focus-exit",
      title: "Leave focus mode",
      keys: "Escape",
      group: "Edit",
      allowInInputs: true,
      enabled: focusMode,
      run: () => setFocusMode(false),
    },
  ]);

  const keepMineDraft = () => {
    const d = draftRef();
    if (!d || dirty) return;
    void run("Keep mine failed", async () => {
      await keepMine(bridge, siteId, d);
      await load();
      setStatus("Your draft is kept; publish it now");
    });
  };

  // "Keep editing this one" after another device saved a newer draft, once confirmed: the
  // next save makes the draft equal to what the user sees. Nothing is merged (ADR 0002).
  const overwriteNewer = async () => {
    setConfirm("");
    try {
      const newer = await bridge.getEntry(siteId, entryRef);
      base.current = newer.base;
      setEntry(newer);
      // The body is sent when it differs from the newer one, touched or not.
      if (body !== newer.body) setBodyTouched(true);
      setChangedElsewhere(false);
    } catch (e) {
      setError(message(e));
    }
  };

  useEffect(() => {
    if (inspector !== "links" || !entry) return;
    let live = true;
    setLinks(null);
    setLinksError("");
    bridge.entryLinks(siteId, entry.ref).then(
      (l) => live && setLinks(l),
      (e) => live && setLinksError(e instanceof Error ? e.message : String(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, entry?.ref.path, inspector]);

  const liveEdit = useMemo(
    () => ({ base: entry?.base ?? "", fields: values, body }),
    [entry?.base, values, body],
  );

  const reload = async () => {
    if (dirty) setKept({ fields: values, body });
    await load();
  };

  if (!entry) {
    return error ? <Notice kind="error">{error}</Notice> : <SkelEditor />;
  }
  const crlf = loadedBody.includes("\r\n");
  const title = typeof values.title === "string" && values.title ? values.title : entry.slug;
  // Keys the app owns for its own links: the form never shows them.
  const ownedKeys = [atp?.key, bsky?.key, cross?.key ?? "crosspost"].filter(
    (k): k is string => !!k,
  );
  // The title is written on the page itself, so the form leaves it out.
  const titleField = collection.fields.find((f) => f.name === "title" && f.type === "string");
  const formHidden = titleField ? [...ownedKeys, "title"] : ownedKeys;
  const hasFields =
    collection.fields.some(
      (f) => !(f.name === "body" && f.type === "markdown") && !ownedKeys.includes(f.name),
    ) ||
    entry.keys.some(
      (k) => k !== "body" && !collection.fields.some((f) => f.name === k) && !ownedKeys.includes(k),
    );
  // What to check before publishing. Each row says what is wrong and offers its fix where it can.
  const checks: CheckRow[] = [
    {
      id: "fields",
      label: "Fields are valid",
      state: issues.length > 0 ? "warn" : "ok",
      detail:
        issues.length > 0
          ? `${issues.length} ${issues.length === 1 ? "thing" : "things"} to fix`
          : "Nothing to fix in the fields",
      action:
        issues.length > 0 && hasFields
          ? {
              label: "Show fields",
              onPress: () => {
                setShowFields(true);
                setShowInspector(false);
              },
            }
          : undefined,
    },
    {
      id: "links",
      label: "Links work",
      state: linksError ? "warn" : !links ? "pending" : brokenLinks > 0 ? "warn" : "ok",
      detail: linksError
        ? "Could not check the links"
        : !links
          ? "Checking the links"
          : brokenLinks > 0
            ? `${brokenLinks} broken`
            : "No broken links",
      action:
        brokenLinks > 0
          ? { label: "Show links", onPress: () => openInspector("links") }
          : undefined,
    },
    {
      id: "images",
      label: "Images load",
      state: brokenImages > 0 ? "warn" : "ok",
      detail: brokenImages > 0 ? `${brokenImages} broken` : "No broken images",
      action:
        brokenImages > 0 && !entry.readOnly && !dirty && !busy
          ? { label: "Repair…", onPress: () => setRepairRequest((n) => n + 1) }
          : undefined,
    },
    {
      id: "saved",
      label: "Saved",
      state: dirty ? "warn" : "ok",
      detail: dirty ? "Unsaved changes" : "Nothing waiting to be saved",
    },
    ...(hasCross
      ? [
          {
            id: "cross",
            label: "Cross-posts sent",
            state: crossNeeds > 0 ? ("warn" as const) : ("ok" as const),
            detail: crossNeeds > 0 ? `${crossNeeds} waiting to be sent` : "Nothing waiting",
            action:
              crossNeeds > 0
                ? { label: "Show cross-posts", onPress: () => openInspector("crosspost") }
                : undefined,
          },
        ]
      : []),
  ];
  const checksToFix = checks.filter((c) => c.state === "warn").length;
  // The counts beside the rail's icons; a panel with no count shows none.
  const railCounts: Partial<Record<InspectorTab, number>> = {
    links: brokenLinks,
    checklist: checksToFix,
    crosspost: crossNeeds,
  };
  return (
    <section className="pr-entry" aria-label={title}>
      <PageHeader
        title={title}
        info={
          <>
            <Badge state={entry.source === "draft" ? "draft" : "published"}>
              {entry.source === "draft" ? "Draft" : "Published"}
            </Badge>
            {status && (
              <span role="status" className="pr-header-note">
                {status}
              </span>
            )}
            {deployRev && <DeployStatus bridge={bridge} siteId={siteId} rev={deployRev} />}
            {dirty && <span className="pr-header-note pr-header-dirty">Unsaved changes</span>}
            {atp?.enabled && atp.state === "published" && entry.source === "main" && (
              <Tooltip content={atp.uri ?? ""}>
                <Badge state="neutral">On atproto</Badge>
              </Tooltip>
            )}
            {bsky?.state === "posted" && (
              <Tooltip content={bsky.post?.url ?? ""}>
                <Badge state="neutral">On Bluesky</Badge>
              </Tooltip>
            )}
            {atp?.enabled &&
              (atp.state === "pending" || atp.state === "signed-out") &&
              entry.source === "main" && (
                <span className="pr-header-atp">
                  <span className="pr-header-note">
                    {atp.state === "pending"
                      ? "Atproto record waiting"
                      : "Sign in to atproto to publish the record"}
                  </span>
                  <span className="pr-header-atp-action">
                    <IconButton
                      size="small"
                      label="Retry the atproto record"
                      title={online ? "Retry the atproto record" : "Needs a connection"}
                      disabled={busy || !online}
                      onPress={() =>
                        void run(
                          "Atproto failed",
                          async () => {
                            const o = await bridge.retryAtproto(siteId, entry.ref);
                            await load();
                            setAtp(await bridge.getEntryAtproto(siteId, entry.ref));
                            setStatus(
                              o.state === "published"
                                ? "Published on atproto"
                                : `Atproto: ${o.detail ?? o.state}`,
                            );
                          },
                          "This",
                          true,
                        )
                      }
                    >
                      <RefreshIcon />
                    </IconButton>
                  </span>
                </span>
              )}
          </>
        }
        actions={
          <>
            {entry.pending === "delete" && draftName ? (
              <>
                <Button disabled={busy} onPress={() => setConfirm("discard")}>
                  Keep the entry
                </Button>
                <Button variant="danger" disabled={busy} onPress={openReview}>
                  Publish the deletion
                </Button>
              </>
            ) : (
              !entry.readOnly && (
                <>
                  <Button
                    variant={entry.source === "draft" ? "default" : "primary"}
                    onPress={() => void save()}
                    disabled={!dirty || !!saving}
                    title={
                      online
                        ? "Save draft (⌘S)"
                        : "Save draft (⌘S). You're offline: it is kept on this device and sent when you're back online"
                    }
                  >
                    <Busy busy={!!saving} busyLabel="Saving…" label="Save draft" />
                    <Kbd aria-hidden>⌘S</Kbd>
                  </Button>
                  <Menu
                    label="More actions"
                    items={[
                      ...(entry.source === "main"
                        ? [
                            {
                              label: "Save & publish",
                              disabled: !dirty || busy,
                              title:
                                "Save to the published version, without a draft; push changes to put it on your site",
                              onSelect: saveDirect,
                            },
                          ]
                        : []),
                      ...(entry.source === "draft" && draftName
                        ? [
                            {
                              label: "Discard draft",
                              disabled: busy,
                              onSelect: () => setConfirm("discard"),
                            },
                          ]
                        : []),
                      ...(!entry.pending
                        ? [
                            {
                              label: "Copy to another site…",
                              disabled: busy,
                              onSelect: () => void beginSiteCopy(),
                            },
                          ]
                        : []),
                      ...(entry.pending
                        ? []
                        : [
                            {
                              label: "Duplicate…",
                              disabled: busy || dirty,
                              onSelect: () => askOp("duplicate"),
                            },
                            {
                              label: "Rename or move…",
                              disabled: busy || dirty || entry.source !== "main",
                              title:
                                entry.source === "main"
                                  ? undefined
                                  : "Publish or discard the draft first",
                              onSelect: () => askOp("move"),
                            },
                          ]),
                      {
                        label: "Repair image…",
                        disabled: busy || dirty,
                        onSelect: () => setRepairRequest((n) => n + 1),
                      },
                      ...(entry.pending
                        ? []
                        : [
                            {
                              label: "Delete…",
                              danger: true,
                              disabled: busy || dirty || entry.source !== "main",
                              title:
                                entry.source === "main"
                                  ? undefined
                                  : "Publish or discard the draft first",
                              onSelect: () => askOp("delete"),
                            },
                          ]),
                    ]}
                  />
                  {entry.source === "draft" && draftName && (
                    <Button
                      variant="primary"
                      onPress={openReview}
                      disabled={dirty || !!busy}
                      title={
                        dirty
                          ? "Save first"
                          : uploading
                            ? "Wait for the images to upload"
                            : "Publish this draft"
                      }
                    >
                      Publish
                      <Kbd aria-hidden>⌘⇧P</Kbd>
                    </Button>
                  )}
                </>
              )
            )}
          </>
        }
      />
      <div className="pr-entry-bar">
        {!entry.readOnly && (
          <RepairImages
            bridge={bridge}
            siteId={siteId}
            entry={entry.ref}
            draft={draftName || undefined}
            disabled={dirty || busy}
            request={repairRequest}
            checkKey={entry.base}
            onBroken={setBrokenImages}
            onFixed={(result) => {
              ownRevs.current.add(result.draft.rev);
              setDraftName(result.draft.name);
              onSaved(result);
              void load(true);
            }}
          />
        )}
        {!entry.pending && (
          <EntryOps
            bridge={bridge}
            siteId={siteId}
            entry={entry}
            collections={collections}
            request={opRequest}
            onDone={(d, op) => {
              onChanged?.();
              if (op === "delete")
                void load().then(() =>
                  setStatus("Deletion saved as a draft; publish it to delete the entry"),
                );
              else onOpen?.(d.entry);
            }}
          />
        )}
      </div>

      {entry.pending === "delete" && (
        <p className="pr-warning">
          This entry is deleted from the site when you publish this draft
          {entry.ref.path.endsWith("/index.md") ? ", with every file in its folder" : ""}.
        </p>
      )}
      {entry.pending === "move" && (
        <p className="pr-warning">
          A draft moves this entry to <code>{entry.movedTo?.path}</code>. Publish or discard it
          there.{" "}
          {entry.movedTo && onOpen && (
            <Button variant="link" onPress={() => onOpen(entry.movedTo!)}>
              Open the moved entry
            </Button>
          )}
        </p>
      )}
      {error && (
        <Notice kind="error">
          <p>{error}</p>
          {conflict && (
            <Button onPress={() => void reload()}>
              Reload (your changes are kept below to copy)
            </Button>
          )}
        </Notice>
      )}
      <EntryBanners
        entry={entry}
        behind={behind}
        offline={!online}
        changedElsewhere={changedElsewhere && !error}
        busy={busy || dirty}
        onCompare={() => setResolving(draftRef())}
        onKeepMine={keepMineDraft}
        onStartAgain={() => setConfirm("discard")}
        onKeepEditing={() => setConfirm("overwrite")}
        onLoadNewer={() => void reload()}
      />
      {reviewing && (
        <PublishReview
          bridge={bridge}
          siteId={siteId}
          draft={reviewing}
          atproto={{
            show: !!atp?.enabled && atp.mode === "explicit" && !atp.optedIn,
            checked: alsoAtproto,
            onChange: setAlsoAtproto,
          }}
          crosspost={{
            onSkip: (id, skipped) => void setCrossSkip(id, skipped),
            onSignIn: (dest: string) => onOpenServices?.(serviceTabFor(dest)),
          }}
          onClose={closeReview}
          onOpenEntry={(r, line) => {
            if (r.path !== entry.ref.path || !line) return;
            setReveal({ line });
          }}
          onPublished={(r) => void published(r)}
          onConflict={() => setResolving(reviewing)}
          onStale={(m) => {
            setError(`Publish failed: ${m}`);
            setConflict(true);
          }}
        />
      )}
      {storageDialog}
      {mediaPick && (
        <MediaPicker
          bridge={bridge}
          siteId={siteId}
          entryPath={entryRef.path}
          draft={draftName || undefined}
          attachment={mediaPick.attachment}
          onPick={(c) => {
            mediaPick.insert(c);
            setMediaPick(null);
          }}
          onUpload={() => {
            mediaPick.upload();
            setMediaPick(null);
          }}
          onClose={() => setMediaPick(null)}
        />
      )}
      {fieldPick && (
        <MediaPicker
          bridge={bridge}
          siteId={siteId}
          entryPath={entryRef.path}
          draft={draftName || undefined}
          source={fieldPick.media}
          onPick={(c) => {
            fieldPick.done(c.url);
            setFieldPick(null);
          }}
          onUpload={() => {
            fieldPick.done("upload");
            setFieldPick(null);
          }}
          onClose={() => {
            fieldPick.done(undefined);
            setFieldPick(null);
          }}
        />
      )}
      {confirm === "discard" && (
        <Dialog
          alert
          open
          onOpenChange={(o) => !o && setConfirm("")}
          title="Discard this draft?"
          description="Its changes are deleted for every device."
          actions={
            <>
              <Button onPress={() => setConfirm("")}>Cancel</Button>
              <Button variant="danger" onPress={discard}>
                Discard draft
              </Button>
            </>
          }
        />
      )}
      {confirm === "overwrite" && (
        <Dialog
          alert
          open
          onOpenChange={(o) => !o && setConfirm("")}
          title="Replace the newer version?"
          description="Your version will replace the newer version saved on another device the next time you save."
          actions={
            <>
              <Button onPress={() => setConfirm("")}>Cancel</Button>
              <Button variant="danger" onPress={() => void overwriteNewer()}>
                Replace newer version
              </Button>
            </>
          }
        />
      )}
      {confirm === "direct" && (
        <Dialog
          alert
          open
          onOpenChange={(o) => !o && setConfirm("")}
          title="Save straight to the published version, without a draft?"
          description="It goes live when you push changes."
          actions={
            <>
              <Button onPress={() => setConfirm("")}>Cancel</Button>
              <Button variant="primary" onPress={saveDirect}>
                Save &amp; publish
              </Button>
            </>
          }
        />
      )}
      {copyPrompt && (
        <Dialog
          alert
          open
          onOpenChange={(open) => !open && setCopyPrompt(false)}
          title="Save changes before copying?"
          description="The copy starts from the saved version of this entry."
          actions={
            <>
              <Button onPress={() => setCopyPrompt(false)}>Cancel</Button>
              <Button
                variant="primary"
                disabled={saving}
                onPress={() => void saveAndContinueCopy()}
              >
                <Busy busy={!!saving} busyLabel="Saving…" label="Save and continue" />
              </Button>
            </>
          }
        />
      )}
      <CreateMapDialog
        bridge={bridge}
        sites={sites}
        open={creatingMap}
        intro="This entry is added to the map as its first node."
        onClose={() => setCreatingMap(false)}
        onCreated={(id) => {
          setCreatingMap(false);
          attachEntryToMap(bridge, id, siteId, entryRef.path, title)
            .then(() => setResearchVersion((v) => v + 1))
            .catch((e: unknown) =>
              toast({ title: PLAN_WORDS.researchAttachFailed, body: errorText(e), kind: "error" }),
            );
        }}
      />
      {copySource && onOpenSiteEntry && onAddSite && onConfigureMedia && (
        <SiteCopyDialog
          bridge={bridge}
          sourceSiteId={siteId}
          sourceEntry={copySource}
          collections={collections}
          sites={sites}
          preferences={preferences}
          onClose={() => {
            setCopySource(null);
            setCopyResume(null);
          }}
          onAddSite={onAddSite}
          initialDestination={copyResume ?? undefined}
          initialChoices={copyResume?.choices}
          onPrepared={() => {
            try {
              preferences?.set(SITE_COPY_RESUME_KEY, "null");
            } catch {}
            setCopyResume(null);
          }}
          onConfigureMedia={(id, copyCollection, choices) => {
            try {
              preferences?.set(
                SITE_COPY_RESUME_KEY,
                JSON.stringify({
                  sourceSiteId: siteId,
                  sourcePath: copySource.ref.path,
                  destinationSiteId: id,
                  collection: copyCollection,
                  choices,
                }),
              );
            } catch {}
            onConfigureMedia(id, copyCollection, choices);
          }}
          onCreated={(destinationSiteId, draft, result) => {
            onChanged?.();
            if (result)
              toast({
                title: "Destination draft ready",
                body: `Copied ${result.copied} media item(s), reused ${result.reused}.`,
                kind: "success",
              });
            try {
              preferences?.set(SITE_COPY_RESUME_KEY, "null");
            } catch {}
            setCopySource(null);
            setCopyResume(null);
            onOpenSiteEntry(destinationSiteId, draft.entry);
          }}
        />
      )}
      {resolving && (
        <ConflictDialog
          bridge={bridge}
          siteId={siteId}
          draft={resolving}
          onCancel={() => setResolving(null)}
          onResolved={(kind) => {
            setResolving(null);
            onChanged?.();
            void (async () => {
              if (kind === "discarded") await afterDiscard();
              else {
                await load();
                setStatus("Your draft is kept; publish it now");
              }
            })();
          }}
        />
      )}
      {entry.warnings?.map((w) => (
        <p key={w} className="pr-warning">
          {w}
        </p>
      ))}
      {kept && (
        <div className="pr-kept">
          <Disclosure summary="Your unsaved text" defaultOpen>
            <pre>{JSON.stringify(kept.fields, null, 2)}</pre>
            <pre>{kept.body}</pre>
          </Disclosure>
        </div>
      )}
      <div
        ref={workRef}
        className={`pr-work${focusMode ? " pr-focus" : ""}${showInspector ? "" : " pr-no-inspector"}${showFields ? " pr-fields-open" : ""}${widePreview && showInspector && !focusMode ? " pr-wide-preview" : ""}`}
      >
        {/* A file with no front matter fields (a raw collection, like notes) has nothing to put here. */}
        {(hasFields || issues.length > 0) && showFields && (
          <section className="pr-fields" aria-label="Fields">
            <MediaContext.Provider value={media}>
              <SuggestionsContext.Provider value={used}>
                <ValidationList
                  issues={issues}
                  onGoTo={(f) =>
                    document
                      .querySelector<HTMLElement>(
                        f === titleField?.name
                          ? "[data-page-title]"
                          : `[data-field="${CSS.escape(f)}"] input, [data-field="${CSS.escape(f)}"] textarea, [data-field="${CSS.escape(f)}"] select`,
                      )
                      ?.focus()
                  }
                />
                <EntryForm
                  fields={collection.fields}
                  values={values}
                  keys={entry.keys}
                  readOnly={entry.readOnly}
                  onChange={setValues}
                  hidden={formHidden}
                  issues={issues}
                />
              </SuggestionsContext.Provider>
            </MediaContext.Provider>
            <p className="pr-path pr-fields-file">{entry.ref.path}</p>
          </section>
        )}
        <section className="pr-body-module" aria-label="Body">
          <div className="pr-page-scroll">
            {titleField && (
              <TitleInput
                label={titleField.label || "Title"}
                invalid={issues.some((issue) => issue.field === titleField.name)}
                placeholder="Untitled"
                value={typeof values.title === "string" ? values.title : ""}
                readOnly={entry.readOnly}
                onChange={(v) => setValues({ ...values, title: v })}
              />
            )}
            <MarkdownEditor
              key={editorKey}
              value={loadedBody}
              insertRequest={quote ?? undefined}
              readOnly={entry.readOnly}
              writingSurface
              focus={focusMode}
              lineNumbers
              focusAction={{ active: focusMode, onToggle: () => setFocusMode(!focusMode) }}
              onExitFocus={() => setFocusMode(false)}
              revealLine={reveal}
              onCursor={setCursorLine}
              onReadingLine={setReadingLine}
              onActions={setEditorActions}
              uploadImage={(f) => media.upload(f, bodyMedia)}
              uploadAttachment={(f) => media.upload(f, bodyMedia, true)}
              references={references}
              pickMedia={setMediaPick}
              onAttachmentError={(m) => setError(`Attachment not added: ${m}`)}
              onUploadError={(m) => setError(`Image not added: ${m}`)}
              onChange={(v) => {
                // The editor joins lines with "\n"; a CRLF file keeps CRLF.
                setBody(crlf ? v.replace(/\r?\n/g, "\r\n") : v);
                setBodyTouched(true);
              }}
            />
          </div>
          {!focusMode && (
            <OutlineRail
              items={outline(body)}
              currentLine={readingLine ?? cursorLine}
              onSelect={(item) => setReveal({ line: item.line })}
            />
          )}
          <div className="pr-foot">
            {brokenImages > 0 && !entry.readOnly && (
              <Chip
                tone="warn"
                disabled={dirty || busy}
                title={dirty ? "Save first" : undefined}
                onPress={() => setRepairRequest((n) => n + 1)}
              >
                {brokenImages} broken {brokenImages === 1 ? "image" : "images"} · Repair…
              </Chip>
            )}
            <span className="pr-spacer" />
            <StatusLine body={body} />
            {(dirty || savedAt) && (
              <span className="pr-foot-item">
                {dirty
                  ? "Not saved yet"
                  : `Saved ${savedAt!.toLocaleTimeString([], { hour: "2-digit", minute: "2-digit" })}`}
              </span>
            )}
          </div>
        </section>
        {showResearch && entryResearch !== undefined && !focusMode && (
          <ResearchPane
            bridge={bridge}
            context={entryResearch?.context ?? null}
            noMap={PLAN_WORDS.researchNoMapEntry}
            onInsertQuote={entry.readOnly ? undefined : (text) => setQuote({ text })}
            onOpenPage={onOpenResearchPage}
            onCreateMap={() => setCreatingMap(true)}
            onOpenMap={
              entryResearch && onOpenMap ? () => onOpenMap(entryResearch.mapId) : undefined
            }
            mapChoices={researchMaps?.map((r) => ({ id: r.mapId, title: r.context.mapTitle }))}
            mapId={entryResearch?.mapId}
            onPickMap={setPickedMapId}
          />
        )}
        {showInspector && !focusMode && !widePreview && (
          <ResizeHandle
            work={workRef}
            onResize={setInspectorWidth}
            onReset={() => setInspectorWidth(0)}
          />
        )}
        <aside
          className="pr-inspector"
          aria-label="Inspector"
          hidden={!showInspector}
          style={inspectorWidth && !widePreview ? { flexBasis: inspectorWidth } : undefined}
        >
          <Inspector
            tab={inspector}
            links={links}
            linksError={linksError}
            onReveal={(line) => setReveal({ line })}
            onOpenEntry={(r, line) => {
              if (line && r.path === entry.ref.path) setReveal({ line });
              else onOpen?.(r);
            }}
            relations={
              <RelationsPanel
                bridge={bridge}
                siteId={siteId}
                fields={collection.fields}
                values={values}
                onOpen={(r) => onOpen?.(r)}
              />
            }
            checklist={<ChecklistPanel rows={checks} />}
            crosspost={
              hasCross ? (
                <div className="pr-crosspost">
                  <h3>Cross-posts</h3>
                  <p className="pr-muted">
                    Where this entry has been announced, and where it can go.
                  </p>
                  <CrossPostCards
                    bridge={bridge}
                    siteId={siteId}
                    entryRef={entry.ref}
                    draftInProgress={entry.source === "draft" || dirty}
                    refreshKey={`${entryKey}:${JSON.stringify(skipsOf(entry.fields))}`}
                    onSkip={(id, skipped) => setCrossSkip(id, skipped, false)}
                    onOpenServices={onOpenServices}
                    onChanged={() => {
                      onChanged?.();
                      void load();
                      void loadBluesky(entry);
                    }}
                    untitled
                    detail={(d) =>
                      d.id === "fediverse" && entry.source === "main" ? (
                        <FediversePanel
                          compact
                          bridge={bridge}
                          siteId={siteId}
                          entryRef={entry.ref}
                          onChanged={onChanged}
                        />
                      ) : null
                    }
                  />
                </div>
              ) : null
            }
            info={
              <EntryHistory
                bridge={bridge}
                siteId={siteId}
                entry={entry}
                collectionLabel={collection.label || collection.name}
                onRestored={() => {
                  setInspector("preview");
                  onChanged?.();
                  void load().then(() =>
                    setStatus("Old version restored as a draft; publish it to make it live"),
                  );
                }}
              />
            }
            preview={
              <PreviewTab
                wide={widePreview}
                onWide={() => setWidePreview((w) => !w)}
                clean={
                  <Preview
                    source={body}
                    onLink={(url) => void bridge.openUrl(url).catch(() => {})}
                    resolveImage={media.resolve}
                  />
                }
                site={
                  <LivePreviewPane
                    bridge={bridge}
                    siteId={siteId}
                    entryRef={entry.ref}
                    edit={liveEdit}
                  />
                }
              />
            }
          />
        </aside>
        <nav
          className="pr-rail"
          aria-label="Panels"
          data-open={showFields || showInspector || showResearch ? "" : undefined}
        >
          <DrawerPills
            variant="rail"
            pills={[
              {
                icon: "map" as const,
                label: PLAN_WORDS.researchLabel,
                title: PLAN_WORDS.researchPillTitle,
                open: showResearch,
                onToggle: () => setShowResearch(!showResearch),
              },
              ...(hasFields || issues.length > 0
                ? [
                    {
                      icon: "fields" as const,
                      label: "Fields",
                      title: "Show or hide the fields",
                      open: showFields,
                      onToggle: () => {
                        setShowFields(!showFields);
                        setShowInspector(false);
                      },
                    },
                  ]
                : []),
              ...INSPECTOR_RAIL.filter((t) => t.id !== "crosspost" || hasCross).map((t) => ({
                icon: t.icon,
                label: t.label,
                title: t.title,
                open: showInspector && inspector === t.id,
                count: railCounts[t.id],
                alert: t.id === "links" || t.id === "checklist",
                onToggle: () => openInspector(t.id),
              })),
            ]}
          />
        </nav>
      </div>
    </section>
  );
}
