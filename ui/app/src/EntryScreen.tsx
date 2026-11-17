import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { conflictOf, errorText, type Bridge, type Collection, type DraftRef, type Entry, type EntryRef, type SaveResult } from "@pressroom/bridge";
import { EntryForm, formDiff, MediaContext, type MediaHooks } from "@pressroom/forms";
import { fileToBase64 } from "./media";
import { MarkdownEditor, Preview } from "@pressroom/editor";
import { PageHeader } from "./PageHeader";
import { ConflictDialog } from "./ConflictDialog";

const message = errorText;
const sameContent = (a: Entry, b: Entry) =>
  a.body === b.body && JSON.stringify(a.fields) === JSON.stringify(b.fields) && JSON.stringify(a.keys) === JSON.stringify(b.keys);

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
}

/** Edit one entry: the form, the body and its preview, Save draft. */
export function EntryScreen({
  bridge, siteId, collection, entryRef, onDirty, onSaved, onChanged, onGone, directConfirmed = false, onDirectConfirmed,
  generation = 0, onBusy,
}: EntryScreenProps) {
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
  const [tab, setTab] = useState<"write" | "preview">("write");
  // The body the editor was mounted with; saves do not remount it.
  const [loadedBody, setLoadedBody] = useState("");
  const [draftName, setDraftName] = useState("");
  const [confirm, setConfirm] = useState<"" | "discard" | "direct">("");
  const [resolving, setResolving] = useState<DraftRef | null>(null);
  const [changedElsewhere, setChangedElsewhere] = useState(false);
  // An S3 site with no (or refused) keys on this device: the form asking for them.
  // Every upload waiting for keys shares one promise, settled once.
  const [askKeys, setAskKeys] = useState(false);
  const [keys, setKeys] = useState({ accessKey: "", secret: "" });
  const keysWait = useRef<{ p: Promise<boolean>; done(ok: boolean): void } | null>(null);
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

  const load = useCallback(async () => {
    try {
      const e = await bridge.getEntry(siteId, entryRef);
      if (e.source === "draft") {
        const ds = await bridge.listDrafts(siteId);
        setDraftName(ds.find((d) => d.draft.rev === e.base)?.draft.name ?? ds.find((d) => d.draft.entry.path === e.ref.path)?.draft.name ?? "");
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
  }, [bridge, siteId, entryRef]);

  useEffect(() => {
    setEntry(null);
    setKept(null);
    setStatus("");
    void load();
  }, [load]);

  const diff = useMemo(() => (entry ? formDiff(entry.fields, values) : { fields: {}, delete: [] }), [entry, values]);
  const bodyChanged = !!entry && bodyTouched && body !== entry.body;
  const dirty = Object.keys(diff.fields).length > 0 || diff.delete.length > 0 || bodyChanged;

  const busy = saving || uploading > 0;
  useEffect(() => {
    onBusy?.(busy);
  }, [busy, onBusy]);
  // Leaving mid-action must not keep background sync paused.
  useEffect(() => () => onBusy?.(false), [onBusy]);
  useEffect(() => () => keysWait.current?.done(false), []);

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
        const moved = e.source !== opened.source || (e.source === "draft"
          ? e.base !== opened.base
          : !sameContent(e, opened));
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

  const save = useCallback(async () => {
    if (!entry || !dirty || saving || entry.readOnly) return;
    setSaving(true);
    setError("");
    setStatus("");
    // What this save sends becomes the new baseline. The form is not reloaded,
    // so anything typed while the save is in flight stays (and stays dirty).
    const sentFields = Object.fromEntries(Object.entries(structuredClone(values)).filter(([, v]) => v !== undefined));
    const sentBody = bodyChanged ? body : undefined;
    try {
      const r = await serial(async () => {
        const out = await bridge.saveDraft(siteId, {
          ref: entry.ref, base: base.current, fields: diff.fields, delete: diff.delete,
          // Only a body the user edited is sent, so untouched line endings stay as they are.
          body: sentBody,
        });
        base.current = out.draft.rev;
        ownRevs.current.add(out.draft.rev);
        return out;
      });
      setStatus(r.changed ? "Saved to draft" : "No changes");
      if (r.changed) setDraftName(r.draft.name);
      setKept(null);
      setEntry((e) => e && {
        ...e, fields: sentFields, keys: [...e.keys.filter((k) => k in sentFields), ...Object.keys(sentFields).filter((k) => !e.keys.includes(k))],
        body: sentBody ?? e.body, base: r.draft.rev, source: r.changed ? "draft" : e.source,
      });
      onSaved(r);
    } catch (e) {
      setError(message(e));
      setConflict(!!conflictOf(e));
    } finally {
      setSaving(false);
    }
  }, [bridge, siteId, entry, dirty, saving, diff, bodyChanged, body, values, onSaved, serial]);

  const askForKeys = useCallback((): Promise<boolean> => {
    if (keysWait.current) return keysWait.current.p;
    let done: (ok: boolean) => void = () => {};
    const p = new Promise<boolean>((resolve) => {
      done = (ok) => {
        keysWait.current = null;
        setAskKeys(false);
        resolve(ok);
      };
    });
    keysWait.current = { p, done };
    setAskKeys(true);
    return p;
  }, []);

  const media = useMemo<MediaHooks>(() => {
    const refused = (m: string) => /answered 40[13]|InvalidAccessKeyId|SignatureDoesNotMatch/.test(m);
    const upload = async (file: File, retried: boolean): Promise<string> => {
      const st = await bridge.mediaStatus(siteId);
      if (st.storage === "s3" && !st.hasCredentials && !(await askForKeys())) {
        throw new Error("Upload cancelled: no storage keys entered");
      }
      const data = await fileToBase64(file);
      try {
        return await serial(async () => {
          const e = entryNow.current;
          if (!e) throw new Error("The entry is not loaded");
          const r = await bridge.addMedia(siteId, { entry: e.ref, base: base.current, name: file.name, data });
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
        const msg = message(err);
        if (st.storage === "s3" && refused(msg) && !retried) {
          setStatus("The storage refused this device's keys; enter them again.");
          if (await askForKeys()) return upload(file, true);
        }
        if (conflictOf(err)) {
          setError(msg);
          setConflict(true);
        }
        throw new Error(msg);
      }
    };
    return {
      upload: async (file) => {
        setUploading((n) => n + 1);
        try {
          return await upload(file, false);
        } finally {
          setUploading((n) => n - 1);
        }
      },
      resolve: (src) => {
        const e = entryNow.current;
        if (!e) return Promise.resolve(undefined);
        let hit = imageCache.current.get(src);
        if (!hit) {
          hit = bridge.getMedia(siteId, e.ref, src).then((m) => `data:${m.mime};base64,${m.data}`, () => undefined);
          imageCache.current.set(src, hit);
        }
        return hit;
      },
    };
  }, [bridge, siteId, serial, askForKeys]);

  const draftRef = (): DraftRef | null => (entry && entry.source === "draft" && draftName ? { name: draftName, rev: entry.base, entry: entry.ref } : null);

  // Runs a publish-side action; a "path" conflict opens the dialog, "stale" offers Reload.
  const run = async (what: string, fn: () => Promise<void>) => {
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
      else {
        setError(`${what}: ${message(e)}`);
        setConflict(!!c);
      }
    } finally {
      setSaving(false);
    }
  };

  const publish = () => {
    const d = draftRef();
    if (!d || dirty) return;
    void run("Publish failed", async () => {
      await bridge.publish(siteId, d);
      await load();
      setStatus("Draft published");
    });
  };

  const discard = () => {
    const d = draftRef();
    if (!d) return;
    void run("Discard failed", async () => {
      await bridge.discardDraft(siteId, d);
      await afterDiscard();
    });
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
    void run("Save & publish failed", async () => {
      await bridge.saveDirect(siteId, { ref: entry.ref, base: entry.base, fields: diff.fields, delete: diff.delete, body: bodyChanged ? body : undefined });
      await load();
      setStatus("Saved and published");
    });
  };

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === "s") {
        e.preventDefault();
        void save();
      }
    };
    document.addEventListener("keydown", onKey);
    return () => document.removeEventListener("keydown", onKey);
  }, [save]);

  const reload = async () => {
    if (dirty) setKept({ fields: values, body });
    await load();
  };

  if (!entry) {
    return error ? <p role="alert" className="pr-error">{error}</p> : <p className="pr-status">Loading…</p>;
  }
  const crlf = loadedBody.includes("\r\n");
  const title = typeof values.title === "string" && values.title ? values.title : entry.slug;
  return (
    <section className="pr-entry" aria-label={title}>
      <PageHeader
        title={title}
        info={
          <>
            <span className="pr-badge">{entry.source === "draft" ? "Draft" : "Published"}</span>
            {status && <span role="status" className="pr-header-note">{status}</span>}
            {dirty && <span className="pr-header-note pr-header-dirty">Unsaved changes</span>}
          </>
        }
        actions={
          !entry.readOnly && (
            <>
              {entry.source === "draft" && draftName && (
                <button type="button" onClick={() => setConfirm("discard")} disabled={busy}>Discard draft</button>
              )}
              <button type="button" className={entry.source === "draft" ? undefined : "pr-primary"} onClick={() => void save()} disabled={!dirty || saving} title="Save draft (⌘S)">
                {saving ? "Saving…" : "Save draft"}
              </button>
              {entry.source === "draft" && draftName && (
                <button type="button" className="pr-primary" onClick={publish} disabled={dirty || busy} title={dirty ? "Save first" : uploading ? "Wait for the images to upload" : "Publish this draft"}>
                  Publish
                </button>
              )}
              {entry.source === "main" && (
                <button type="button" onClick={saveDirect} disabled={!dirty || busy} title="Save straight to the published site, without a draft">
                  Save &amp; publish
                </button>
              )}
            </>
          )
        }
      />
      <p className="pr-path">{entry.ref.path}</p>
      {error && (
        <div role="alert" className="pr-error">
          <p>{error}</p>
          {conflict && <button type="button" onClick={() => void reload()}>Reload (your changes are kept below to copy)</button>}
        </div>
      )}
      {changedElsewhere && !error && (
        <div role="alert" className="pr-warning">
          <p>This entry changed on another device. Your unsaved text is still here; saving it will be refused.</p>
          <button type="button" onClick={() => void reload()}>Reload (your changes are kept below to copy)</button>
        </div>
      )}
      {askKeys && (
        <form
          role="dialog" aria-labelledby="pr-keys-title" className="pr-dialog"
          onSubmit={(ev) => {
            ev.preventDefault();
            void bridge.setMediaCredentials(siteId, keys.accessKey.trim(), keys.secret.trim()).then(
              () => {
                setKeys({ accessKey: "", secret: "" });
                keysWait.current?.done(true);
              },
              (err) => setError(message(err)),
            );
          }}
        >
          <p id="pr-keys-title">This site keeps images in S3-compatible storage. Enter its keys; they are kept in this device's keychain.</p>
          <label>Access key <input value={keys.accessKey} onChange={(ev) => setKeys((k) => ({ ...k, accessKey: ev.target.value }))} autoComplete="off" /></label>
          <label>Secret <input type="password" value={keys.secret} onChange={(ev) => setKeys((k) => ({ ...k, secret: ev.target.value }))} autoComplete="off" /></label>
          <button type="button" onClick={() => keysWait.current?.done(false)}>Cancel</button>
          <button type="submit" className="pr-primary" disabled={!keys.accessKey.trim() || !keys.secret.trim()}>Save keys</button>
        </form>
      )}
      {confirm === "discard" && (
        <div role="alertdialog" aria-labelledby="pr-discard-title" className="pr-dialog">
          <p id="pr-discard-title">Discard this draft? Its changes are deleted for every device.</p>
          <button type="button" onClick={() => setConfirm("")}>Cancel</button>
          <button type="button" className="pr-danger" onClick={discard}>Discard draft</button>
        </div>
      )}
      {confirm === "direct" && (
        <div role="alertdialog" aria-labelledby="pr-direct-title" className="pr-dialog">
          <p id="pr-direct-title">Save straight to the published site? Your changes go live without a draft.</p>
          <button type="button" onClick={() => setConfirm("")}>Cancel</button>
          <button type="button" className="pr-primary" onClick={saveDirect}>Save &amp; publish</button>
        </div>
      )}
      {resolving && (
        <ConflictDialog
          bridge={bridge} siteId={siteId} draft={resolving}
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
      {entry.readOnly && <p className="pr-warning">This file can be read here but not edited (JSON frontmatter or MDX).</p>}
      {entry.warnings?.map((w) => <p key={w} className="pr-warning">{w}</p>)}
      {kept && (
        <details className="pr-kept" open>
          <summary>Your unsaved text</summary>
          <pre>{JSON.stringify(kept.fields, null, 2)}</pre>
          <pre>{kept.body}</pre>
        </details>
      )}
      <MediaContext.Provider value={media}>
        <EntryForm fields={collection.fields} values={values} keys={entry.keys} readOnly={entry.readOnly} onChange={setValues} />
      </MediaContext.Provider>
      <div className="pr-tabs" role="group" aria-label="Body view">
        <button type="button" aria-pressed={tab === "write"} onClick={() => setTab("write")}>Write</button>
        <button type="button" aria-pressed={tab === "preview"} onClick={() => setTab("preview")}>Preview</button>
      </div>
      <div className={`pr-body pr-body-${tab}`}>
        <MarkdownEditor
          key={editorKey} value={loadedBody} readOnly={entry.readOnly}
          uploadImage={media.upload}
          onUploadError={(m) => setError(`Image not added: ${m}`)}
          onChange={(v) => {
            // The editor joins lines with "\n"; a CRLF file keeps CRLF.
            setBody(crlf ? v.replace(/\r?\n/g, "\r\n") : v);
            setBodyTouched(true);
          }}
        />
        <Preview source={body} onLink={(url) => void bridge.openUrl(url).catch(() => {})} resolveImage={media.resolve} />
      </div>
    </section>
  );
}
