import { useEffect, useState } from "react";
import type { Bridge, Collection, EntryRef } from "@pressroom/bridge";
import { EntryForm, SuggestionsContext } from "@pressroom/forms";
import { MarkdownEditor, Preview, StatusLine } from "@pressroom/editor";
import { PageHeader } from "../shell/PageHeader";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
/** Slug characters as the user types: accents dropped, other runs become "-"; ends kept. */
export const slugTyping = (s: string) => s.normalize("NFKD").replace(/\p{M}/gu, "").toLowerCase().replace(/[^a-z0-9_-]+/g, "-").replace(/-{2,}/g, "-");
/** A finished slug: as slugTyping, without dashes at the ends. */
export const slugOf = (s: string) => slugTyping(s).replace(/^-+|-+$/g, "");

export interface NewEntryProps {
  bridge: Bridge;
  siteId: string;
  collection: Collection;
  onCreated(ref: EntryRef): void;
  onDirty?(dirty: boolean): void;
}

/** A new entry in the same layout as an open one: fields, the body editor (focused at once) and a preview. */
export function NewEntry({ bridge, siteId, collection, onCreated, onDirty }: NewEntryProps) {
  const [values, setValues] = useState<Record<string, unknown>>({});
  const [slug, setSlug] = useState("");
  const [slugEdited, setSlugEdited] = useState(false);
  const [body, setBody] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [cursorLine, setCursorLine] = useState(1);
  const [focusMode, setFocusMode] = useState(false);
  const [showPreview, setShowPreview] = useState(true);
  // A constant request: reveal line 1, which also focuses the editor when it mounts.
  const [focusBody] = useState(() => ({ line: 1 }));
  const [used, setUsed] = useState<Record<string, string[]>>({});
  useEffect(() => {
    let live = true;
    void bridge.suggestValues(siteId, collection.name).then((vs) => live && setUsed(Object.fromEntries(vs.map((v) => [v.field, v.values]))), () => {});
    return () => {
      live = false;
    };
  }, [bridge, siteId, collection.name]);
  const shownSlug = slugEdited ? slug : slugOf(typeof values.title === "string" ? values.title : "");
  const dirty = Object.values(values).some((v) => v !== undefined && v !== "") || (slugEdited && slug !== "") || body !== "";
  useEffect(() => {
    onDirty?.(dirty);
  }, [dirty, onDirty]);

  const create = async () => {
    setError("");
    setBusy(true);
    const fields = Object.fromEntries(Object.entries(values).filter(([, v]) => v !== undefined));
    try {
      const r = await bridge.saveDraft(siteId, { ref: { collection: collection.name, path: "" }, base: "", new: true, slug: slugOf(shownSlug), fields, body });
      onDirty?.(false);
      onCreated(r.draft.entry);
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className="pr-entry" aria-label="New entry">
      <PageHeader
        title="New entry"
        info={<span className="pr-badge pr-badge-draft">{collection.label ?? collection.name}</span>}
        actions={
          <>
            <button type="button" className="pr-icon" aria-pressed={focusMode} aria-label="Focus" onClick={() => setFocusMode(!focusMode)} title="Focus mode: just the body">
              <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M2 6V2h4M10 2h4v4M14 10v4h-4M6 14H2v-4" fill="none" stroke="currentColor" strokeWidth="1.5" /></svg>
            </button>
            <button type="button" className="pr-icon" aria-pressed={showPreview} aria-label="Preview" onClick={() => setShowPreview(!showPreview)} title="Show or hide the preview">
              <svg viewBox="0 0 16 16" aria-hidden="true"><rect x="1.5" y="2.5" width="13" height="11" rx="2" fill="none" stroke="currentColor" /><line x1="10" y1="2.5" x2="10" y2="13.5" stroke="currentColor" /></svg>
            </button>
            <button type="button" className="pr-primary" onClick={() => void create()} disabled={busy || !slugOf(shownSlug)} title={slugOf(shownSlug) ? undefined : "Give it a title or a slug first"}>{busy ? "Creating…" : "Create draft"}</button>
          </>
        }
      />
      {error && <p role="alert" className="pr-error">{error}</p>}
      <div className={`pr-work${focusMode ? " pr-focus" : ""}${showPreview ? "" : " pr-no-inspector"}`}>
        <section className="pr-module pr-fields" aria-label="Fields">
          <SuggestionsContext.Provider value={used}>
            <EntryForm fields={collection.fields} values={values} keys={[]} readOnly={false} onChange={setValues} />
          </SuggestionsContext.Provider>
          <label className="pr-field">
            <span>Slug (used in the file name)</span>
            <input type="text" value={shownSlug} onChange={(e) => { setSlug(slugTyping(e.target.value)); setSlugEdited(true); }} />
          </label>
        </section>
        <section className="pr-module pr-body-module" aria-label="Body">
          <MarkdownEditor value="" readOnly={false} onChange={setBody} onCursor={setCursorLine} revealLine={focusBody} />
          <div className="pr-foot">
            <StatusLine body={body} />
            <span className="pr-foot-item">Ln {cursorLine}</span>
            <span className="pr-spacer" />
            {dirty && <span className="pr-foot-item">Not saved yet</span>}
          </div>
        </section>
        <aside className="pr-module pr-inspector" aria-label="Preview" hidden={!showPreview}>
          <div className="pr-inspector-in">
            <div className="pr-inspector-body">
              <Preview source={body} onLink={(url) => void bridge.openUrl(url).catch(() => {})} />
            </div>
          </div>
        </aside>
      </div>
    </section>
  );
}
