import { useEffect, useState } from "react";
import type { Bridge, Collection, EntryRef } from "@pressroom/bridge";
import { EntryForm, SuggestionsContext } from "@pressroom/forms";
import { MarkdownEditor } from "@pressroom/editor";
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

/** A new entry: its fields, a slug for the file name, and a body. */
export function NewEntry({ bridge, siteId, collection, onCreated, onDirty }: NewEntryProps) {
  const [values, setValues] = useState<Record<string, unknown>>({});
  const [slug, setSlug] = useState("");
  const [slugEdited, setSlugEdited] = useState(false);
  const [body, setBody] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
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
        actions={<button type="button" className="pr-primary" onClick={() => void create()} disabled={busy || !slugOf(shownSlug)}>{busy ? "Creating…" : "Create draft"}</button>}
      />
      {error && <p role="alert" className="pr-error">{error}</p>}
      <SuggestionsContext.Provider value={used}>
        <EntryForm fields={collection.fields} values={values} keys={[]} readOnly={false} onChange={setValues} />
      </SuggestionsContext.Provider>
      <label className="pr-field">
        <span>Slug (used in the file name)</span>
        <input type="text" value={shownSlug} onChange={(e) => { setSlug(slugTyping(e.target.value)); setSlugEdited(true); }} />
      </label>
      <MarkdownEditor value="" readOnly={false} onChange={setBody} />
    </section>
  );
}
