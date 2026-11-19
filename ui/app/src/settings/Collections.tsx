import { useCallback, useEffect, useState } from "react";
import { FieldRules } from "./FieldRules";
import { explain, OfflineNote, useOnline } from "../sync";
import {
  conflictOf, errorText,
  type Bridge, type Collection, type CollectionEdit, type Field, type FieldType, type Format, type Schema, type SiteSummary,
} from "@pressroom/bridge";

const TYPES: FieldType[] = ["string", "text", "markdown", "number", "boolean", "date", "datetime", "select", "list", "image", "object", "raw", "relation", "ref"];
const ITEM_TYPES: FieldType[] = ["string", "number", "date", "image", "select", "object", "relation", "ref"];
const FORMATS: { id: Format; label: string }[] = [
  { id: "yaml-frontmatter", label: "YAML frontmatter" },
  { id: "toml-frontmatter", label: "TOML frontmatter" },
];

const SOURCE_NOTE: Record<string, string> = {
  "pressroom.yml": "",
  ".pages.yml": "This site's collections come from .pages.yml. Saving writes them to pressroom.yml, which then takes precedence; .pages.yml is left as it is.",
  decap: "This site's collections come from its Decap config. Saving writes them to pressroom.yml, which then takes precedence; the Decap config is left as it is.",
  inferred: "These collections were worked out from the site's files. Saving writes them to a new pressroom.yml.",
};

let nextKey = 0;
/** A client-side id for list rows, so state (like the options text) follows a row when others move. */
const keyed = new WeakMap<object, number>();
function keyOf(o: object): number {
  let k = keyed.get(o);
  if (k === undefined) keyed.set(o, (k = ++nextKey));
  return k;
}
/** Returns a copy of next that keeps prev's row id. */
function keep<T extends object>(prev: T, next: T): T {
  keyed.set(next, keyOf(prev));
  return next;
}

function move<T>(xs: T[], i: number, d: number): T[] {
  const j = i + d;
  if (j < 0 || j >= xs.length) return xs;
  const out = [...xs];
  [out[i], out[j]] = [out[j], out[i]];
  return out;
}

/** Comma-separated select options; keeps what is typed until it parses. */
function OptionsInput({ options, onChange }: { options: string[]; onChange(o: string[]): void }) {
  const [text, setText] = useState(options.join(", "));
  const parsed = text.split(",").map((o) => o.trim()).filter(Boolean);
  // Discard or a reload changed the options from outside: show them.
  if (parsed.join("\u0000") !== options.join("\u0000")) setText(options.join(", "));
  return (
    <label>Options <input value={text} placeholder="draft, live" onChange={(e) => {
      setText(e.target.value);
      onChange(e.target.value.split(",").map((o) => o.trim()).filter(Boolean));
    }} /></label>
  );
}

/** Edit one list of fields; object fields and lists of objects nest. */
function FieldsEditor({ bridge, fields, media, collections, onChange, path }: { bridge: Bridge; fields: Field[]; media: string[]; collections: string[]; onChange(f: Field[]): void; path: string }) {
  const set = (i: number, f: Field) => onChange(fields.map((x, k) => (k === i ? keep(x, f) : x)));
  return (
    <div className="pr-fields-editor">
      {fields.map((f, i) => {
        const id = `${path}.${keyOf(f)}`;
        const nests = f.type === "object" || (f.type === "list" && f.of === "object");
        const kind = f.type === "list" ? f.of : f.type;
        return (
          <fieldset key={id} className="pr-field-row" aria-label={`Field ${f.name || i + 1}`}>
            <label>Name <input value={f.name} onChange={(e) => set(i, { ...f, name: e.target.value })} spellCheck={false} /></label>
            <label>Label <input value={f.label ?? ""} onChange={(e) => set(i, { ...f, label: e.target.value || undefined })} /></label>
            <label>Type{" "}
              <select value={f.type} onChange={(e) => {
                const type = e.target.value as FieldType;
                set(i, { name: f.name, ...(f.label ? { label: f.label } : {}), type, ...(f.required ? { required: true } : {}), ...(type === "list" ? { of: "string" as FieldType } : {}) });
              }}>
                {TYPES.map((t) => <option key={t} value={t}>{t}</option>)}
              </select>
            </label>
            <label><input type="checkbox" checked={!!f.required} onChange={(e) => set(i, { ...f, required: e.target.checked || undefined })} /> Required</label>
            {f.type === "list" && (
              <label>Items{" "}
                <select value={f.of ?? "string"} onChange={(e) => set(i, { ...f, of: e.target.value as FieldType, to: undefined, file: undefined, key: undefined, ...(e.target.value === "object" ? { fields: f.fields ?? [] } : { fields: undefined }) })}>
                  {ITEM_TYPES.map((t) => <option key={t} value={t}>{t}</option>)}
                </select>
              </label>
            )}
            {(f.type === "select" || (f.type === "list" && f.of === "select")) && (
              <OptionsInput options={f.options ?? []} onChange={(options) => set(i, { ...f, options })} />
            )}
            {kind === "relation" && (
              <label>Collection{" "}
                <select value={f.to ?? ""} onChange={(e) => set(i, { ...f, to: e.target.value || undefined })}>
                  <option value="">choose…</option>
                  {collections.map((c) => <option key={c} value={c}>{c}</option>)}
                </select>
              </label>
            )}
            {kind === "ref" && (
              <>
                <label>Data file <input value={f.file ?? ""} placeholder="data/authors.yml" spellCheck={false} onChange={(e) => set(i, { ...f, file: e.target.value || undefined })} /></label>
                <label>Records under <input value={f.key ?? ""} placeholder="(the whole file)" spellCheck={false} onChange={(e) => set(i, { ...f, key: e.target.value || undefined })} /></label>
              </>
            )}
            {(f.type === "image" || f.type === "markdown") && media.length > 1 && (
              <label>Images go to{" "}
                <select value={f.media ?? ""} onChange={(e) => set(i, { ...f, media: e.target.value || undefined })}>
                  <option value="">default</option>
                  {media.map((m) => <option key={m} value={m}>{m}</option>)}
                </select>
              </label>
            )}
            <FieldRules bridge={bridge} field={f} onChange={(next) => set(i, next)} />
            <span className="pr-row">
              <button type="button" onClick={() => onChange(move(fields, i, -1))} disabled={i === 0} aria-label={`Move ${f.name || "field"} up`}>↑</button>
              <button type="button" onClick={() => onChange(move(fields, i, 1))} disabled={i === fields.length - 1} aria-label={`Move ${f.name || "field"} down`}>↓</button>
              <button type="button" onClick={() => onChange(fields.filter((_, k) => k !== i))} aria-label={`Remove field ${f.name || i + 1}`}>Remove</button>
            </span>
            {nests && (
              <details open className="pr-nested">
                <summary>Fields of {f.name || "this field"}</summary>
                <FieldsEditor bridge={bridge} fields={f.fields ?? []} media={media} collections={collections} path={id} onChange={(sub) => set(i, { ...f, fields: sub })} />
              </details>
            )}
          </fieldset>
        );
      })}
      <button type="button" onClick={() => onChange([...fields, { name: "", type: "string" }])}>Add field</button>
    </div>
  );
}

/** Settings > Collections: the site's content model, written to pressroom.yml. */
export function Collections({ bridge, site, onChanged }: { bridge: Bridge; site: SiteSummary; onChanged(): void }) {
  const [schema, setSchema] = useState<Schema | null>(null);
  const [list, setList] = useState<CollectionEdit[]>([]);
  const [open, setOpen] = useState<number | null>(null); // row id
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [status, setStatus] = useState("");
  const online = useOnline();

  const load = useCallback(async () => {
    setError("");
    setStale(false);
    try {
      const s = await bridge.getSchema(site.id);
      setSchema(s);
      setList(s.collections.map((c) => ({ was: c.name, collection: c })));
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, site.id]);
  useEffect(() => {
    void load();
  }, [load]);

  if (!schema) return error ? <p role="alert" className="pr-error">{error}</p> : <p>Loading…</p>;
  const dirty = JSON.stringify(list.map((e) => e.collection)) !== JSON.stringify(schema.collections) || list.some((e, i) => e.was !== schema.collections[i]?.name);
  const media = (schema.media ?? []).map((m) => m.name);
  const collections = list.map((e) => e.collection.name.trim()).filter(Boolean);
  const setAt = (i: number, c: Collection) => setList(list.map((e, k) => (k === i ? keep(e, { ...e, collection: c }) : e)));

  const save = async () => {
    setBusy(true);
    setError("");
    setStatus("");
    try {
      const s = await bridge.saveCollections(site.id, schema.collections, list);
      setSchema(s);
      setList(s.collections.map((c) => ({ was: c.name, collection: c })));
      setStatus("Collections saved to pressroom.yml");
      onChanged();
    } catch (e) {
      setError(explain(e, "Saving the collections"));
      setStale(conflictOf(e)?.kind === "stale");
    } finally {
      setBusy(false);
    }
  };

  return (
    <section aria-label="Collections">
      {SOURCE_NOTE[schema.source] && <p className="pr-muted">{SOURCE_NOTE[schema.source]}</p>}
      {error && (
        <div role="alert" className="pr-error">
          <p>{error}</p>
          {stale && <button type="button" onClick={() => void load()}>Reload (discards these edits)</button>}
        </div>
      )}
      {status && <p role="status">{status}</p>}
      <ul className="pr-identity-list">
        {list.map((e, i) => {
          const c = e.collection;
          const id = keyOf(e);
          return (
            <li key={id}>
              <span>
                <strong>{c.label || c.name || "New collection"}</strong> <span className="pr-muted">{c.path}</span>
                {e.was && e.was !== c.name && <span className="pr-muted"> (was {e.was})</span>}
              </span>
              <span className="pr-row">
                <button type="button" onClick={() => setOpen(open === id ? null : id)} aria-expanded={open === id}>{open === id ? "Close" : "Edit"} {c.name}</button>
                <button type="button" onClick={() => setList(move(list, i, -1))} disabled={i === 0} aria-label={`Move ${c.name} up`}>↑</button>
                <button type="button" onClick={() => setList(move(list, i, 1))} disabled={i === list.length - 1} aria-label={`Move ${c.name} down`}>↓</button>
                <button type="button" onClick={() => { setList(list.filter((_, k) => k !== i)); setOpen(null); }} aria-label={`Remove collection ${c.name}`}>Remove</button>
              </span>
              {open === id && (
                <div className="pr-card" aria-label={`Collection ${c.name || "(new)"}`} role="group">
                  <label>Name <input value={c.name} onChange={(ev) => setAt(i, { ...c, name: ev.target.value })} spellCheck={false} /></label>
                  <label>Label <input value={c.label ?? ""} onChange={(ev) => setAt(i, { ...c, label: ev.target.value || undefined })} /></label>
                  <label>Folder <input value={c.path} onChange={(ev) => setAt(i, { ...c, path: ev.target.value })} placeholder="content/posts" spellCheck={false} /></label>
                  <label>New file names <input value={c.filename} onChange={(ev) => setAt(i, { ...c, filename: ev.target.value })} placeholder="{slug}.md" spellCheck={false} /></label>
                  <label>Page address <input value={c.url ?? ""} onChange={(ev) => setAt(i, { ...c, url: ev.target.value || undefined })} placeholder={c.urlGuess ?? "/posts/{slug}/"} spellCheck={false} />{!c.url && c.urlGuess && <span className="pr-muted"> guessed</span>}</label>
                  <label>Format{" "}
                    <select value={c.format} onChange={(ev) => setAt(i, { ...c, format: ev.target.value as Format })}>
                      {FORMATS.map((f) => <option key={f.id} value={f.id}>{f.label}</option>)}
                      {!FORMATS.some((f) => f.id === c.format) && <option value={c.format}>{c.format}</option>}
                    </select>
                  </label>
                  {e.was && (e.was !== c.name || c.path !== schema.collections.find((x) => x.name === e.was)?.path) && (
                    <p className="pr-warning">Renaming or moving a collection doesn't move its files; move them in the repository yourself.</p>
                  )}
                  <h3>Fields</h3>
                  <p className="pr-muted">A markdown field named <code>body</code> is the file's body.</p>
                  <FieldsEditor bridge={bridge} fields={c.fields} media={media} collections={collections} path={`c${id}`} onChange={(fields) => setAt(i, { ...c, fields })} />
                </div>
              )}
            </li>
          );
        })}
      </ul>
      <p className="pr-row">
        <button type="button" onClick={() => {
          const fresh: CollectionEdit = { collection: { name: "", path: "", filename: "{slug}.md", format: "yaml-frontmatter", fields: [{ name: "title", type: "string" }, { name: "body", type: "markdown" }] } };
          setList([...list, fresh]);
          setOpen(keyOf(fresh));
        }}>Add collection</button>
        <button type="button" disabled={!dirty || busy} onClick={() => void load()}>Discard changes</button>
        <button type="button" className="pr-primary" disabled={!dirty || busy || !online} onClick={() => void save()}>{busy ? "Saving…" : "Save collections"}</button>
      </p>
      <OfflineNote online={online} needs="Saving the collections" />
      <p className="pr-muted">Saving commits pressroom.yml straight to {site.branch}. Removing a collection keeps its files.</p>
    </section>
  );
}
