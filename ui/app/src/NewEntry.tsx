import { useState } from "react";
import type { Bridge, Collection, EntryRef } from "@pressroom/bridge";
import { EntryForm } from "@pressroom/forms";
import { MarkdownEditor } from "@pressroom/editor";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
export const slugOf = (s: string) => s.toLowerCase().normalize("NFKD").replace(/[^a-z0-9_]+/g, "-").replace(/^-+|-+$/g, "");

export interface NewEntryProps {
  bridge: Bridge;
  siteId: string;
  collection: Collection;
  onCreated(ref: EntryRef): void;
}

/** A new entry: its fields, a slug for the file name, and a body. */
export function NewEntry({ bridge, siteId, collection, onCreated }: NewEntryProps) {
  const [values, setValues] = useState<Record<string, unknown>>({});
  const [slug, setSlug] = useState("");
  const [slugEdited, setSlugEdited] = useState(false);
  const [body, setBody] = useState("");
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const shownSlug = slugEdited ? slug : slugOf(typeof values.title === "string" ? values.title : "");

  const create = async () => {
    setError("");
    setBusy(true);
    const fields = Object.fromEntries(Object.entries(values).filter(([, v]) => v !== undefined));
    try {
      const r = await bridge.saveDraft(siteId, { ref: { collection: collection.name, path: "" }, base: "", new: true, slug: shownSlug, fields, body });
      onCreated(r.draft.entry);
    } catch (e) {
      setError(message(e));
    } finally {
      setBusy(false);
    }
  };

  return (
    <section className="pr-entry" aria-labelledby="pr-new-title">
      <h1 id="pr-new-title">New {collection.label || collection.name} entry</h1>
      {error && <p role="alert" className="pr-error">{error}</p>}
      <EntryForm fields={collection.fields} values={values} keys={[]} readOnly={false} onChange={setValues} />
      <label className="pr-field">
        <span>Slug (used in the file name)</span>
        <input type="text" value={shownSlug} onChange={(e) => { setSlug(slugOf(e.target.value) || e.target.value); setSlugEdited(true); }} />
      </label>
      <MarkdownEditor value="" readOnly={false} onChange={setBody} />
      <div className="pr-row pr-actions">
        <button type="button" className="pr-primary" onClick={() => void create()} disabled={busy || !shownSlug}>{busy ? "Creating…" : "Create draft"}</button>
      </div>
    </section>
  );
}
