import { DrawerPills } from "@omasiv/components";
import { useTempDrawer } from "./useTempDrawer";
import { Button, Notice, PlusIcon, TextField, TitleInput, Tooltip } from "@omasiv/components";
import { useCallback, useEffect, useRef, useState } from "react";
import {
  isOffline,
  unboundMediaOf,
  type Bridge,
  type Collection,
  type DraftRef,
  type EntryRef,
  type SiteSummary,
} from "@omasiv/bridge";
import { EntryForm, SuggestionsContext } from "@omasiv/forms";
import {
  ENTRY_PLACEHOLDER,
  MarkdownEditor,
  OutlineRail,
  outline,
  Preview,
  StatusLine,
  type MediaPickerApi,
} from "@omasiv/editor";
import { PageHeader } from "../shell/PageHeader";
import { useDirtyGuard } from "../shell/dirty";
import { explain } from "../sync";
import { fileToBase64 } from "./media";
import { MediaPicker } from "../media/MediaPicker";
import { useStoragePrompt } from "./useStoragePrompt";
import { useEditorPrefs, useInstalledFonts } from "./editorPrefs";
import { Busy } from "../loading";
import { PLAN_WORDS, type PlanContext } from "../maps/planDraft";
import { ResearchPane } from "../maps/ResearchPane";
import type { Screen } from "../shell/nav";
import { CreateMapDialog } from "../maps/CreateMapDialog";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
/** What a pattern without {slug} comes to if the draft were made now: the date and time tokens
 *  filled in, a field token filled from what is typed so far. */
function exampleName(pattern: string, values: Record<string, unknown>): string {
  const now = new Date();
  const two = (n: number) => String(n).padStart(2, "0");
  const known: Record<string, string> = {
    year: String(now.getFullYear()),
    month: two(now.getMonth() + 1),
    day: two(now.getDate()),
    hour: two(now.getHours()),
    minute: two(now.getMinutes()),
    second: two(now.getSeconds()),
  };
  return pattern.replace(/\{([^{}]+)\}/g, (tok, raw: string) => {
    const key = raw.replace(/^fields\./, "");
    if (known[key]) return known[key]!;
    const v = values[key];
    return v === undefined || v === "" ? tok : slugOf(String(v));
  });
}

/** Path used by the media picker while a new entry has not been saved yet. */
export function newEntryMediaPath(
  collection: Collection,
  values: Record<string, unknown>,
  slug: string,
): string {
  const filename = exampleName(collection.filename || "{slug}.md", {
    ...values,
    slug: slugOf(slug) || "new",
  });
  return `${collection.path}/${filename}`;
}

/** Slug characters as the user types: accents dropped, other runs become "-"; ends kept. */
export const slugTyping = (s: string) =>
  s
    .normalize("NFKD")
    .replace(/\p{M}/gu, "")
    .toLowerCase()
    .replace(/[^a-z0-9_-]+/g, "-")
    .replace(/-{2,}/g, "-");
/** A finished slug: as slugTyping, without dashes at the ends. */
export const slugOf = (s: string) => slugTyping(s).replace(/^-+|-+$/g, "");

export interface NewEntryProps {
  bridge: Bridge;
  siteId: string;
  collection: Collection;
  onCreated(ref: EntryRef): void;
  onDirty?(dirty: boolean): void;
  /** A planned idea this draft is made from: its title prefills the form, its research sits beside the body. */
  plan?: PlanContext;
  /** Called once the draft file exists, with the title it was saved under. */
  /** `attachMapId` is the map a draft made without a planned idea is to join, when one was made. */
  onDraftMade?(entry: EntryRef, title: string, attachMapId?: string): Promise<void>;
  /** The sites, for making a map from the research pane. */
  sites?: SiteSummary[];
  /** Opens the map the planned idea is on. */
  onOpenMap?(): void;
  /** Opens a research item's own screen. */
  onOpenResearchPage?(screen: Screen): void;
}

/** A new entry in the same layout as an open one: fields, the body editor (focused at once) and a preview. */
export function NewEntry({
  bridge,
  siteId,
  collection,
  onCreated,
  onDirty,
  plan,
  onDraftMade,
  onOpenMap,
  onOpenResearchPage,
  sites = [],
}: NewEntryProps) {
  // A quote from the research pane, inserted at the cursor; a new object asks again.
  const [quote, setQuote] = useState<{ text: string } | null>(null);
  const [values, setValues] = useState<Record<string, unknown>>(() =>
    plan?.title && collection.fields.some((f) => f.name === "title" && f.type === "string")
      ? { title: plan.title }
      : {},
  );
  const [slug, setSlug] = useState("");
  const [slugEdited, setSlugEdited] = useState(false);
  const [body, setBody] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const { ask: askForStorage, dialog: storageDialog } = useStoragePrompt(bridge, siteId);
  // The first pasted image needs a draft to belong to: it is created then, and the screen hands over to the open entry once the image is in the text.
  const draft = useRef<Promise<DraftRef> | null>(null);
  const tail = useRef<Promise<unknown>>(Promise.resolve());
  const [handoff, setHandoff] = useState<{ ref: EntryRef; base: string; url: string } | null>(null);
  const handedOff = useRef(false);
  const [cursorLine, setCursorLine] = useState(1);
  const [readingLine, setReadingLine] = useState<number | undefined>();
  const [focusMode, setFocusMode] = useState(false);
  const [editorPrefs, setEditorPrefs] = useEditorPrefs();
  const installedFonts = useInstalledFonts(bridge);
  // Fields and the preview are drawers beside the page, closed so the writing comes first.
  const [showPreview, setShowPreview] = useState(false);
  const [showFields, setShowFields] = useState(false);
  // The research pane opens only with a planned draft, and can be hidden and shown again from the
  // footer. Without a planned idea it stays closed and can make a map; the draft joins that map
  // when the draft is first created.
  const [showResearch, setShowResearch] = useState(() => !!plan);
  const [creatingMap, setCreatingMap] = useState(false);
  const [pendingMap, setPendingMap] = useState<{ id: string; title: string } | null>(null);
  useTempDrawer(
    showPreview || showFields,
    useCallback(() => {
      setShowPreview(false);
      setShowFields(false);
    }, []),
  );
  // A constant request: reveal line 1, which also focuses the editor when it mounts.
  const titleField = collection.fields.find((f) => f.name === "title" && f.type === "string");
  // Required fields still empty. A draft doesn't need them (publishing does), so they only mark
  // the fields and the Fields button's tooltip.
  const missing = collection.fields.filter((f) => {
    if (!f.required || f.name === "title" || (f.name === "body" && f.type === "markdown"))
      return false;
    const v = values[f.name];
    return v === undefined || v === "" || v === null || (Array.isArray(v) && v.length === 0);
  });
  const [focusBody, setFocusBody] = useState(() => ({ line: 1 }));
  const [used, setUsed] = useState<Record<string, string[]>>({});
  useEffect(() => {
    let live = true;
    void bridge.suggestValues(siteId, collection.name).then(
      (vs) => live && setUsed(Object.fromEntries(vs.map((v) => [v.field, v.values]))),
      () => {},
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, collection.name]);
  const latest = useRef({ values, body: "", slug: "" });
  const shownSlug = slugEdited
    ? slug
    : slugOf(typeof values.title === "string" ? values.title : "");
  latest.current = { values, body, slug: slugOf(shownSlug) };
  // A collection whose file names don't use {slug} (a timestamp, say) needs no slug typed: the
  // name is made from the pattern. Empty means the default, "{slug}.md".
  const needsSlug = !collection.filename || collection.filename.includes("{slug}");
  const nameReady = !needsSlug || !!slugOf(shownSlug);
  const dirty =
    Object.values(values).some((v) => v !== undefined && v !== "") ||
    (slugEdited && slug !== "") ||
    body !== "";
  useEffect(() => {
    onDirty?.(dirty);
  }, [dirty, onDirty]);

  const [mediaPick, setMediaPick] = useState<MediaPickerApi | null>(null);
  const bodyMedia = collection.fields.find(
    (f) => f.name === "body" && f.type === "markdown",
  )?.media;
  const uploadImage = (file: File, attachment = false): Promise<string> => {
    const run = async (): Promise<string> => {
      const data = await fileToBase64(file);
      const { values: v, body: b, slug: sl } = latest.current;
      if (!draft.current) {
        if (needsSlug && !sl)
          throw new Error(
            "Give the entry a title or a slug first, then add the image: the image needs a draft to belong to.",
          );
        const fields = Object.fromEntries(Object.entries(v).filter(([, x]) => x !== undefined));
        draft.current = bridge
          .saveDraft(siteId, {
            ref: { collection: collection.name, path: "" },
            base: "",
            new: true,
            slug: sl,
            fields,
            body: b,
          })
          .then(async (r) => {
            await onDraftMade?.(
              r.draft.entry,
              typeof v.title === "string" ? v.title : "",
              pendingMap?.id,
            );
            return r.draft;
          });
        draft.current.catch(() => {
          draft.current = null;
        });
      }
      const d = await draft.current;
      try {
        const send = (base: string) =>
          bridge.addMedia(siteId, {
            entry: d.entry,
            base,
            name: file.name,
            data,
            attachment,
            ...(bodyMedia ? { media: bodyMedia } : {}),
          });
        let r;
        try {
          r = await send(d.rev);
        } catch (e) {
          // A storage target nobody has picked an identity for on this device: ask once, then try again.
          const unbound = unboundMediaOf(e);
          if (unbound === null) throw e;
          if (!(await askForStorage(unbound)))
            throw new Error("Upload cancelled: no storage chosen");
          r = await send(d.rev);
        }
        if (r.draft) draft.current = Promise.resolve(r.draft);
        const rev = (r.draft ?? d).rev;
        setHandoff({ ref: d.entry, base: rev, url: r.url });
        return r.url;
      } catch (e) {
        throw new Error(isOffline(e) ? explain(e, "Uploading to object storage") : message(e));
      }
    };
    // One at a time: each upload continues the draft the last one made.
    const next = tail.current.then(run, run);
    tail.current = next.catch(() => {});
    return next;
  };
  // Once the image's Markdown is in the body, save the body to the draft and open it as an entry.
  useEffect(() => {
    if (!handoff || handedOff.current || !body.includes(handoff.url)) return;
    handedOff.current = true;
    const fields = Object.fromEntries(Object.entries(values).filter(([, v]) => v !== undefined));
    bridge.saveDraft(siteId, { ref: handoff.ref, base: handoff.base, fields, body }).then(
      () => {
        onDirty?.(false);
        onCreated(handoff.ref);
      },
      (e) => {
        handedOff.current = false;
        setError(message(e));
      },
    );
  }, [handoff, body, values, bridge, siteId, onCreated, onDirty]);

  // `stay`: save the draft but do not open it; used when the app is saving on the way somewhere else.
  const create = async (stay = false): Promise<boolean> => {
    setError("");
    setBusy(true);
    const fields = Object.fromEntries(Object.entries(values).filter(([, v]) => v !== undefined));
    try {
      let entry: EntryRef;
      if (draft.current) {
        // An image already made the draft: this saves to it instead of making another.
        const d = await draft.current;
        await bridge.saveDraft(siteId, { ref: d.entry, base: d.rev, fields, body });
        entry = d.entry;
      } else {
        entry = (
          await bridge.saveDraft(siteId, {
            ref: { collection: collection.name, path: "" },
            base: "",
            new: true,
            slug: slugOf(shownSlug),
            fields,
            body,
          })
        ).draft.entry;
        await onDraftMade?.(
          entry,
          typeof values.title === "string" ? values.title : "",
          pendingMap?.id,
        );
      }
      onDirty?.(false);
      if (!stay) onCreated(entry);
      return true;
    } catch (e) {
      setError(message(e));
      return false;
    } finally {
      setBusy(false);
    }
  };
  useDirtyGuard("new-entry", {
    dirty,
    label: typeof values.title === "string" && values.title ? values.title : "the new entry",
    // Without a title or slug there is no file name to save under: only Discard works then.
    ...(nameReady || draft.current ? { save: () => create(true) } : {}),
  });

  return (
    <section className="pr-entry" aria-label="New entry">
      <PageHeader
        title={
          plan
            ? typeof values.title === "string" && values.title.trim()
              ? values.title
              : PLAN_WORDS.draftTitle
            : "New entry"
        }
        actions={
          <>
            {nameReady ? (
              <Button
                variant="primary"
                size="pill"
                icon={<PlusIcon size={14} />}
                onPress={() => void create()}
                disabled={!!busy || !nameReady}
              >
                <Busy busy={!!busy} busyLabel="Creating…" label="Create draft" />
              </Button>
            ) : (
              // A disabled button takes no pointer events, so the tooltip wraps it. It is only here
              // while the button is disabled, so an enabled button keeps its own role.
              <Tooltip content="Title required">
                <Button
                  variant="primary"
                  size="pill"
                  icon={<PlusIcon size={14} />}
                  onPress={() => void create()}
                  disabled={!!busy || !nameReady}
                >
                  <Busy busy={!!busy} busyLabel="Creating…" label="Create draft" />
                </Button>
              </Tooltip>
            )}
          </>
        }
      />
      {error && <Notice kind="error">{error}</Notice>}
      <div
        className={`pr-work${focusMode ? " pr-focus" : ""}${showPreview ? "" : " pr-no-inspector"}${showFields ? " pr-fields-open" : ""}`}
      >
        {showFields && (
          <section className="pr-fields" aria-label="Fields">
            <SuggestionsContext.Provider value={used}>
              <EntryForm
                fields={collection.fields}
                values={values}
                keys={[]}
                readOnly={false}
                onChange={setValues}
                hidden={titleField ? ["title"] : undefined}
              />
            </SuggestionsContext.Provider>
            {needsSlug ? (
              <TextField
                label="Slug (used in the file name)"
                value={shownSlug}
                onChange={(v) => {
                  setSlug(slugTyping(v));
                  setSlugEdited(true);
                }}
              />
            ) : (
              <div className="pr-field pr-filename">
                <span>File name</span>
                <code>{exampleName(collection.filename ?? "", values)}</code>
                <small className="pr-muted">
                  Made from the time you create the draft, as this collection's pattern says:{" "}
                  <code>{collection.filename}</code>
                </small>
              </div>
            )}
          </section>
        )}
        <section className="pr-body-module" aria-label="Body">
          <div className="pr-page-scroll">
            {plan && (
              <div className="pr-plan-context">
                <p>{PLAN_WORDS.fromIdea(plan.title, plan.mapTitle)}</p>
                {onOpenMap && (
                  <Button size="small" variant="link" onPress={onOpenMap}>
                    {PLAN_WORDS.openIdea}
                  </Button>
                )}
              </div>
            )}
            {titleField && (
              <TitleInput
                label={titleField.label || "Title"}
                placeholder="Untitled"
                autoFocus
                value={typeof values.title === "string" ? values.title : ""}
                onChange={(v) => setValues({ ...values, title: v })}
              />
            )}
            <MarkdownEditor
              placeholder={ENTRY_PLACEHOLDER}
              value=""
              insertRequest={quote ?? undefined}
              readOnly={false}
              writingSurface
              focus={focusMode}
              prefs={editorPrefs}
              onPrefsChange={setEditorPrefs}
              installedFonts={installedFonts}
              focusAction={{ active: focusMode, onToggle: () => setFocusMode(!focusMode) }}
              onExitFocus={() => setFocusMode(false)}
              onChange={setBody}
              onCursor={setCursorLine}
              onReadingLine={setReadingLine}
              revealLine={focusBody}
              uploadImage={uploadImage}
              uploadAttachment={(f) => uploadImage(f, true)}
              pickMedia={setMediaPick}
              onAttachmentError={(m) => setError(`Attachment not added: ${m}`)}
              onUploadError={(m) => setError(`Image not added: ${m}`)}
            />
          </div>
          {!focusMode && (
            <OutlineRail
              items={outline(body)}
              currentLine={readingLine ?? cursorLine}
              onSelect={(item) => setFocusBody({ line: item.line })}
            />
          )}
          <div className="pr-foot">
            <span className="pr-spacer" />
            <StatusLine body={body} prefs={editorPrefs} />
            {dirty && <span className="pr-foot-item">Not created yet</span>}
          </div>
        </section>
        {showResearch && !focusMode && (
          <ResearchPane
            bridge={bridge}
            context={plan ?? null}
            noMap={PLAN_WORDS.researchNoMapDraft}
            note={pendingMap ? PLAN_WORDS.researchPending(pendingMap.title) : undefined}
            onInsertQuote={(text) => setQuote({ text })}
            onOpenPage={onOpenResearchPage}
            onCreateMap={!plan && !pendingMap ? () => setCreatingMap(true) : undefined}
            onOpenMap={plan ? onOpenMap : undefined}
          />
        )}
        <aside className="pr-inspector" aria-label="Preview" hidden={!showPreview}>
          <div className="pr-inspector-in">
            <div className="pr-inspector-body">
              <Preview source={body} onLink={(url) => void bridge.openUrl(url).catch(() => {})} />
            </div>
          </div>
        </aside>
        <nav
          className="pr-rail"
          aria-label="Panels"
          data-open={showFields || showPreview || showResearch ? "" : undefined}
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
              {
                icon: "fields" as const,
                label: "Fields",
                title:
                  missing.length > 0
                    ? `Show or hide the fields. Needed to publish: ${missing.map((f) => f.label || f.name).join(", ")}`
                    : "Show or hide the fields",
                open: showFields,
                onToggle: () => {
                  setShowFields(!showFields);
                  setShowPreview(false);
                },
              },
              {
                icon: "preview" as const,
                label: "Preview",
                title: "Show or hide the preview",
                open: showPreview,
                onToggle: () => {
                  setShowPreview(!showPreview);
                  setShowFields(false);
                },
              },
            ]}
          />
        </nav>
      </div>
      {storageDialog}
      <CreateMapDialog
        bridge={bridge}
        sites={sites}
        open={creatingMap}
        intro="This draft joins the map when you create it, as its first node."
        onClose={() => setCreatingMap(false)}
        onCreated={(id, title) => {
          setCreatingMap(false);
          setPendingMap({ id, title });
        }}
      />
      {mediaPick && (
        <MediaPicker
          attachment={mediaPick.attachment}
          bridge={bridge}
          siteId={siteId}
          entryPath={newEntryMediaPath(collection, values, shownSlug)}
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
    </section>
  );
}
