import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import type { Bridge, Collection, Entry, EntryRef, SaveResult } from "@pressroom/bridge";
import { EntryForm, formDiff } from "@pressroom/forms";
import { MarkdownEditor, Preview } from "@pressroom/editor";
import { PageHeader } from "./PageHeader";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
const isConflict = (e: unknown) => /changed elsewhere/i.test(message(e));

export interface EntryScreenProps {
  bridge: Bridge;
  siteId: string;
  collection: Collection;
  /** Named entryRef: `ref` is taken by React. */
  entryRef: EntryRef;
  onDirty(dirty: boolean): void;
  onSaved(result: SaveResult): void;
}

/** Edit one entry: the form, the body and its preview, Save draft. */
export function EntryScreen({ bridge, siteId, collection, entryRef, onDirty, onSaved }: EntryScreenProps) {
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

  const load = useCallback(async () => {
    try {
      const e = await bridge.getEntry(siteId, entryRef);
      setEntry(e);
      setValues(structuredClone(e.fields));
      setBody(e.body);
      setLoadedBody(e.body);
      setBodyTouched(false);
      setEditorKey((k) => k + 1);
      setError("");
      setConflict(false);
    } catch (e) {
      setError(message(e));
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
      const r = await bridge.saveDraft(siteId, {
        ref: entry.ref, base: entry.base, fields: diff.fields, delete: diff.delete,
        // Only a body the user edited is sent, so untouched line endings stay as they are.
        body: sentBody,
      });
      setStatus(r.changed ? "Saved to draft" : "No changes");
      setKept(null);
      setEntry((e) => e && {
        ...e, fields: sentFields, keys: [...e.keys.filter((k) => k in sentFields), ...Object.keys(sentFields).filter((k) => !e.keys.includes(k))],
        body: sentBody ?? e.body, base: r.draft.rev, source: r.changed ? "draft" : e.source,
      });
      onSaved(r);
    } catch (e) {
      setError(message(e));
      setConflict(isConflict(e));
    } finally {
      setSaving(false);
    }
  }, [bridge, siteId, entry, dirty, saving, diff, bodyChanged, body, values, onSaved]);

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
    setKept({ fields: values, body });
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
            <button type="button" className="pr-primary" onClick={() => void save()} disabled={!dirty || saving} title="Save draft (⌘S)">
              {saving ? "Saving…" : "Save draft"}
            </button>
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
      {entry.readOnly && <p className="pr-warning">This file can be read here but not edited (JSON frontmatter or MDX).</p>}
      {entry.warnings?.map((w) => <p key={w} className="pr-warning">{w}</p>)}
      {kept && (
        <details className="pr-kept" open>
          <summary>Your unsaved text</summary>
          <pre>{JSON.stringify(kept.fields, null, 2)}</pre>
          <pre>{kept.body}</pre>
        </details>
      )}
      <EntryForm fields={collection.fields} values={values} keys={entry.keys} readOnly={entry.readOnly} onChange={setValues} />
      <div className="pr-tabs" role="group" aria-label="Body view">
        <button type="button" aria-pressed={tab === "write"} onClick={() => setTab("write")}>Write</button>
        <button type="button" aria-pressed={tab === "preview"} onClick={() => setTab("preview")}>Preview</button>
      </div>
      <div className={`pr-body pr-body-${tab}`}>
        <MarkdownEditor
          key={editorKey} value={loadedBody} readOnly={entry.readOnly}
          onChange={(v) => {
            // The editor joins lines with "\n"; a CRLF file keeps CRLF.
            setBody(crlf ? v.replace(/\r?\n/g, "\r\n") : v);
            setBodyTouched(true);
          }}
        />
        <Preview source={body} onLink={(url) => void bridge.openUrl(url).catch(() => {})} />
      </div>
    </section>
  );
}
