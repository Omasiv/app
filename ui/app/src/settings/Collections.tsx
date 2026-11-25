import { useCallback, useContext, useEffect, useState } from "react";
import {
  Badge,
  Button,
  Panel,
  Field as SettingField,
  IconButton,
  NavIcon,
  Notice,
  Section,
  Select,
  Sheet,
} from "@pressroom/components";
import { COLLECTION_ICONS, collectionIcon } from "../shell/collectionIcon";
import { FieldRules } from "./FieldRules";
import { SaveContext, useHeaderSave } from "./headerSave";
import { explain, OfflineNote, useOnline } from "../sync";
import {
  conflictOf,
  errorText,
  type Bridge,
  type Collection,
  type CollectionEdit,
  type Field,
  type FieldType,
  type Format,
  type Schema,
  type SiteSummary,
} from "@pressroom/bridge";
import { Busy, SkelSettings } from "../loading";

const TYPES: FieldType[] = [
  "string",
  "text",
  "markdown",
  "number",
  "boolean",
  "date",
  "datetime",
  "select",
  "list",
  "image",
  "object",
  "raw",
  "relation",
  "ref",
];
const ITEM_TYPES: FieldType[] = [
  "string",
  "number",
  "date",
  "image",
  "select",
  "object",
  "relation",
  "ref",
];
const FORMATS: { id: Format; label: string }[] = [
  { id: "yaml-frontmatter", label: "YAML frontmatter" },
  { id: "toml-frontmatter", label: "TOML frontmatter" },
];

const SOURCE_NOTE: Record<string, string> = {
  "pressroom.yml": "",
  ".pages.yml":
    "This site's collections come from .pages.yml. Saving writes them to pressroom.yml, which then takes precedence; .pages.yml is left as it is.",
  decap:
    "This site's collections come from its Decap config. Saving writes them to pressroom.yml, which then takes precedence; the Decap config is left as it is.",
  inferred:
    "These collections were worked out from the site's files. Saving writes them to a new pressroom.yml.",
};

/** A file name pattern needs at least one {token} ({slug}, {year}, or a field like {date}) so entries get different files. */
const hasToken = (pattern: string) => pattern === "" || /\{[^{}]+\}/.test(pattern);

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
  const parsed = text
    .split(",")
    .map((o) => o.trim())
    .filter(Boolean);
  // Discard or a reload changed the options from outside: show them.
  if (parsed.join("\u0000") !== options.join("\u0000")) setText(options.join(", "));
  return (
    <label className="ss-opt">
      Options{" "}
      <input
        className="ss-inp"
        value={text}
        placeholder="draft, live"
        onChange={(e) => {
          setText(e.target.value);
          onChange(
            e.target.value
              .split(",")
              .map((o) => o.trim())
              .filter(Boolean),
          );
        }}
      />
    </label>
  );
}

/** Edit one list of fields as a table; object fields and lists of objects nest. */
function FieldsEditor({
  bridge,
  fields,
  media,
  collections,
  onChange,
  path,
  sub,
}: {
  bridge: Bridge;
  fields: Field[];
  media: string[];
  collections: string[];
  onChange(f: Field[]): void;
  path: string;
  sub?: boolean;
}) {
  const set = (i: number, f: Field) => onChange(fields.map((x, k) => (k === i ? keep(x, f) : x)));
  return (
    <div className="pr-fields-editor">
      {!sub && (
        <div className="ss-ft h" aria-hidden="true">
          <span></span>
          <span>NAME</span>
          <span>LABEL</span>
          <span>TYPE</span>
          <span>REQUIRED</span>
          <span>UNIQUE</span>
          <span></span>
        </div>
      )}
      {fields.map((f, i) => {
        const id = `${path}.${keyOf(f)}`;
        const nests = f.type === "object" || (f.type === "list" && f.of === "object");
        const kind = f.type === "list" ? f.of : f.type;
        const canUnique = f.type === "string" || f.type === "number";
        return (
          <fieldset key={id} className="ss-fieldrow" aria-label={`Field ${f.name || i + 1}`}>
            <div className={`ss-ft${sub ? " sub" : ""}`}>
              <span className="ss-move">
                <IconButton
                  label={`Move ${f.name || "field"} up`}
                  disabled={i === 0}
                  onPress={() => onChange(move(fields, i, -1))}
                >
                  <svg
                    viewBox="0 0 24 24"
                    width="14"
                    height="14"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    aria-hidden="true"
                  >
                    <path d="M12 19V5M6 11l6-6 6 6" />
                  </svg>
                </IconButton>
                <IconButton
                  label={`Move ${f.name || "field"} down`}
                  disabled={i === fields.length - 1}
                  onPress={() => onChange(move(fields, i, 1))}
                >
                  <svg
                    viewBox="0 0 24 24"
                    width="14"
                    height="14"
                    fill="none"
                    stroke="currentColor"
                    strokeWidth="2"
                    strokeLinecap="round"
                    strokeLinejoin="round"
                    aria-hidden="true"
                  >
                    <path d="M12 5v14M6 13l6 6 6-6" />
                  </svg>
                </IconButton>
              </span>
              <input
                className="ss-inp m"
                aria-label="Name"
                value={f.name}
                onChange={(e) => set(i, { ...f, name: e.target.value })}
                spellCheck={false}
              />
              <input
                className="ss-inp"
                aria-label="Label"
                value={f.label ?? ""}
                onChange={(e) => set(i, { ...f, label: e.target.value || undefined })}
              />
              <Select
                bare
                label="Type"
                value={f.type}
                onChange={(picked) => {
                  const type = picked as FieldType;
                  set(i, {
                    name: f.name,
                    ...(f.label ? { label: f.label } : {}),
                    type,
                    ...(f.required ? { required: true } : {}),
                    ...(type === "list" ? { of: "string" as FieldType } : {}),
                  });
                }}
              >
                {TYPES.map((t) => (
                  <option key={t} value={t}>
                    {t}
                  </option>
                ))}
              </Select>
              <input
                type="checkbox"
                className="ss-cb"
                aria-label="Required"
                checked={!!f.required}
                onChange={(e) => set(i, { ...f, required: e.target.checked || undefined })}
              />
              {canUnique ? (
                <input
                  type="checkbox"
                  className="ss-cb"
                  aria-label="Unique: no other entry has the same value"
                  checked={!!f.unique}
                  onChange={(e) => set(i, { ...f, unique: e.target.checked || undefined })}
                />
              ) : (
                <span />
              )}
              <IconButton
                label={`Remove field ${f.name || i + 1}`}
                onPress={() => onChange(fields.filter((_, k) => k !== i))}
              >
                ×
              </IconButton>
            </div>
            {(f.type === "list" ||
              f.type === "select" ||
              kind === "relation" ||
              kind === "ref" ||
              ((f.type === "image" || f.type === "markdown") && media.length > 1)) && (
              <div className="ss-opts">
                {f.type === "list" && (
                  <label className="ss-opt">
                    Items{" "}
                    <Select
                      bare
                      label=""
                      value={f.of ?? "string"}
                      onChange={(picked) =>
                        set(i, {
                          ...f,
                          of: picked as FieldType,
                          to: undefined,
                          file: undefined,
                          key: undefined,
                          ...(picked === "object"
                            ? { fields: f.fields ?? [] }
                            : { fields: undefined }),
                        })
                      }
                    >
                      {ITEM_TYPES.map((t) => (
                        <option key={t} value={t}>
                          {t}
                        </option>
                      ))}
                    </Select>
                  </label>
                )}
                {(f.type === "select" || (f.type === "list" && f.of === "select")) && (
                  <OptionsInput
                    options={f.options ?? []}
                    onChange={(options) => set(i, { ...f, options })}
                  />
                )}
                {kind === "relation" && (
                  <label className="ss-opt">
                    Collection{" "}
                    <Select
                      bare
                      label=""
                      value={f.to ?? ""}
                      onChange={(picked) => set(i, { ...f, to: picked || undefined })}
                    >
                      <option value="">choose…</option>
                      {collections.map((c) => (
                        <option key={c} value={c}>
                          {c}
                        </option>
                      ))}
                    </Select>
                  </label>
                )}
                {kind === "ref" && (
                  <>
                    <label className="ss-opt">
                      Data file{" "}
                      <input
                        className="ss-inp m"
                        value={f.file ?? ""}
                        placeholder="data/authors.yml"
                        spellCheck={false}
                        onChange={(e) => set(i, { ...f, file: e.target.value || undefined })}
                      />
                    </label>
                    <label className="ss-opt">
                      Records under{" "}
                      <input
                        className="ss-inp m"
                        value={f.key ?? ""}
                        placeholder="(the whole file)"
                        spellCheck={false}
                        onChange={(e) => set(i, { ...f, key: e.target.value || undefined })}
                      />
                    </label>
                  </>
                )}
                {(f.type === "image" || f.type === "markdown") && media.length > 1 && (
                  <label className="ss-opt">
                    Images go to{" "}
                    <Select
                      bare
                      label=""
                      value={f.media ?? ""}
                      onChange={(picked) => set(i, { ...f, media: picked || undefined })}
                    >
                      <option value="">default</option>
                      {media.map((m) => (
                        <option key={m} value={m}>
                          {m}
                        </option>
                      ))}
                    </Select>
                  </label>
                )}
              </div>
            )}
            <FieldRules bridge={bridge} field={f} onChange={(next) => set(i, next)} />
            {nests && (
              <details open className="pr-nested">
                <summary>Fields of {f.name || "this field"}</summary>
                <FieldsEditor
                  bridge={bridge}
                  fields={f.fields ?? []}
                  media={media}
                  collections={collections}
                  path={id}
                  sub
                  onChange={(sub) => set(i, { ...f, fields: sub })}
                />
              </details>
            )}
          </fieldset>
        );
      })}
      <div className="ss-add-field">
        <Button onPress={() => onChange([...fields, { name: "", type: "string" }])}>
          Add field
        </Button>
      </div>
    </div>
  );
}

/** Settings > Collections: the site's content model, written to pressroom.yml. */
export function Collections({
  bridge,
  site,
  onChanged,
  openCollection,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onChanged(): void;
  openCollection?: string;
}) {
  const [schema, setSchema] = useState<Schema | null>(null);
  const [list, setList] = useState<CollectionEdit[]>([]);
  const [open, setOpen] = useState<number | null>(null); // row id
  const [snapshot, setSnapshot] = useState<CollectionEdit | null>(null); // the row as it was when its panel opened; null for a new one
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [status, setStatus] = useState("");
  const online = useOnline();
  const [focusUrl, setFocusUrl] = useState(false);
  const inShell = useContext(SaveContext) !== null;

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
  // Arriving from Health ("Set page address"): open that collection with its page address in reach.
  const [arrived, setArrived] = useState<string | undefined>(undefined);
  useEffect(() => {
    if (!openCollection || !schema || arrived === openCollection) return;
    const e = list.find((x) => x.collection.name === openCollection);
    if (!e) return;
    setArrived(openCollection);
    setSnapshot(e);
    setFocusUrl(true);
    setOpen(keyOf(e));
  }, [openCollection, schema, list, arrived]);

  const dirty =
    !!schema &&
    (JSON.stringify(list.map((e) => e.collection)) !== JSON.stringify(schema.collections) ||
      list.some((e, i) => e.was !== schema.collections[i]?.name));
  const setAt = (i: number, c: Collection) =>
    setList(list.map((e, k) => (k === i ? keep(e, { ...e, collection: c }) : e)));

  const save = async () => {
    if (!schema) return;
    // A file name pattern without {slug} would give every entry the same file: catch it here and show where.
    const bad = list.find((e) => !hasToken(e.collection.filename));
    if (bad) {
      setError(
        `${bad.collection.label || bad.collection.name || "A collection"}: the new file name pattern needs a token such as {slug} or a field like {date}.`,
      );
      setSnapshot(bad);
      setOpen(keyOf(bad));
      return;
    }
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

  useHeaderSave({ dirty: dirty && online, busy, save });
  if (!schema)
    return error ? <Notice kind="error">{error}</Notice> : <SkelSettings sections={1} rows={4} />;
  const media = (schema.media ?? []).map((m) => m.name);
  const collections = list.map((e) => e.collection.name.trim()).filter(Boolean);

  const openIdx = list.findIndex((e) => keyOf(e) === open);
  // The panel slides out before it unmounts.
  const closePanel = (cancel: boolean) => {
    if (cancel) {
      if (snapshot === null) setList((l) => l.filter((e) => keyOf(e) !== open));
      else setList((l) => l.map((e) => (keyOf(e) === open ? keep(e, snapshot) : e)));
    }
    setOpen(null);
    setSnapshot(null);
  };
  const panel =
    openIdx >= 0 &&
    (() => {
      const e = list[openIdx];
      const i = openIdx;
      const c = e.collection;
      const id = keyOf(e);
      return (
        <Sheet
          open
          modal={false}
          top={64}
          width={560}
          onOpenChange={(o) => !o && closePanel(true)}
          title={snapshot === null ? "New collection" : `Edit ${c.label || c.name}`}
          description={
            snapshot === null ? (
              "A folder of entries with the same fields"
            ) : (
              <span className="ss-mono">{c.path}</span>
            )
          }
          hint={
            <span className="ss-hint">Saving commits pressroom.yml straight to {site.branch}.</span>
          }
          actions={
            <>
              <Button onPress={() => closePanel(true)}>Cancel</Button>
              <Button variant="primary" onPress={() => closePanel(false)}>
                {snapshot === null ? "Add collection" : "Done"}
              </Button>
            </>
          }
        >
          <div
            className="ss-panel-body"
            aria-label={`Collection ${c.name || "(new)"}`}
            role="group"
          >
            <div className="ss-grid2">
              <label>
                Label
                <input
                  className="ss-inp"
                  value={c.label ?? ""}
                  onChange={(ev) => setAt(i, { ...c, label: ev.target.value || undefined })}
                />
              </label>
              <label>
                Name
                <input
                  className="ss-inp m"
                  value={c.name}
                  onChange={(ev) => setAt(i, { ...c, name: ev.target.value })}
                  spellCheck={false}
                />
              </label>
              <label>
                Folder
                <input
                  className={`ss-inp m${e.was && c.path !== schema.collections.find((x) => x.name === e.was)?.path ? " f" : ""}`}
                  value={c.path}
                  onChange={(ev) => setAt(i, { ...c, path: ev.target.value })}
                  placeholder="content/posts"
                  spellCheck={false}
                />
              </label>
              <label>
                New file names
                {!hasToken(c.filename) && (
                  <span className="ss-bad-hint"> needs a token like {"{slug}"}</span>
                )}
                <input
                  className={`ss-inp m${hasToken(c.filename) ? "" : " bad"}`}
                  value={c.filename}
                  onChange={(ev) => setAt(i, { ...c, filename: ev.target.value })}
                  placeholder="{slug}.md"
                  spellCheck={false}
                />
              </label>
              <fieldset className="ss-icons" role="radiogroup" aria-label="Icon">
                <legend>
                  Icon <small>in the sidebar</small>
                </legend>
                <button
                  type="button"
                  role="radio"
                  aria-checked={!c.icon}
                  aria-label={`Automatic (${collectionIcon({ ...c, icon: undefined })})`}
                  title={`Automatic: ${collectionIcon({ ...c, icon: undefined })}, from the name`}
                  className="ss-icon auto"
                  onClick={() => setAt(i, { ...c, icon: undefined })}
                >
                  Auto
                </button>
                {COLLECTION_ICONS.map((n) => (
                  <button
                    key={n}
                    type="button"
                    role="radio"
                    aria-checked={c.icon === n}
                    aria-label={`Icon: ${n}`}
                    title={n}
                    className="ss-icon"
                    onClick={() => setAt(i, { ...c, icon: n })}
                  >
                    <NavIcon name={n} />
                  </button>
                ))}
              </fieldset>
              <div className="ss-cell">
                <label>
                  Page address
                  <input
                    className="ss-inp m"
                    autoFocus={focusUrl}
                    value={c.url ?? ""}
                    onChange={(ev) => setAt(i, { ...c, url: ev.target.value || undefined })}
                    placeholder={c.urlGuess ? "Not set" : "/posts/{slug}/"}
                    spellCheck={false}
                  />
                </label>
                {!c.url && c.urlGuess && (
                  <div className="ss-guess-menu">
                    <button
                      type="button"
                      className="ss-guess"
                      title="Use this address"
                      // Pressed before the field loses focus, which would close the menu and swallow the click.
                      onMouseDown={(ev) => {
                        ev.preventDefault();
                        setAt(i, { ...c, url: c.urlGuess });
                      }}
                      onClick={() => setAt(i, { ...c, url: c.urlGuess })}
                    >
                      <small>Guessed from the folder</small>
                      <span className="ss-guess-row">
                        <code>{c.urlGuess}</code>
                        <span>Use it</span>
                      </span>
                    </button>
                  </div>
                )}
              </div>
              <label>
                Format
                <Select
                  bare
                  label=""
                  value={c.format}
                  onChange={(picked) => setAt(i, { ...c, format: picked as Format })}
                >
                  {FORMATS.map((f) => (
                    <option key={f.id} value={f.id}>
                      {f.label}
                    </option>
                  ))}
                  {!FORMATS.some((f) => f.id === c.format) && (
                    <option value={c.format}>{c.format}</option>
                  )}
                </Select>
              </label>
            </div>
            {e.was &&
              (e.was !== c.name ||
                c.path !== schema.collections.find((x) => x.name === e.was)?.path) && (
                <div className="ss-pad">
                  <Notice kind="warn">
                    Renaming or moving a collection doesn't move its files; move them in the
                    repository yourself.
                  </Notice>
                </div>
              )}
            <FieldsEditor
              bridge={bridge}
              fields={c.fields}
              media={media}
              collections={collections}
              path={`c${id}`}
              onChange={(fields) => setAt(i, { ...c, fields })}
            />
            <p className="ss-hint">
              A markdown field named <code>body</code> is the file's body.
            </p>
          </div>
        </Sheet>
      );
    })();

  return (
    <Section
      title="Collections"
      description="Folders of entries and the fields their front matter has."
    >
      {SOURCE_NOTE[schema.source] && <Notice kind="info">{SOURCE_NOTE[schema.source]}</Notice>}
      {error && (
        <Notice
          kind="error"

          actions={
            stale ? (
              <Button onPress={() => void load()}>Reload (discards these edits)</Button>
            ) : undefined
          }
        >
          {error}
        </Notice>
      )}
      {status && <Notice kind="success">{status}</Notice>}
      <Panel>
        {list.map((e, i) => {
          const c = e.collection;
          const id = keyOf(e);
          const nField = c.fields.length;
          return (
            <div key={id} className={`ss-coll${open === id ? " sel" : ""}`}>
              <SettingField
                help={
                  <span className="ss-mono">
                    {c.path}
                    {e.was && e.was !== c.name ? ` (was ${e.was})` : ""}
                  </span>
                }
                action={
                  <>
                    <span
                      style={{
                        display: "inline-flex",
                        flexDirection: "column",
                        justifyContent: "center",
                        height: 28,
                      }}
                    >
                      <Badge state="neutral">
                        {nField} {nField === 1 ? "field" : "fields"}
                      </Badge>
                    </span>
                    <button
                      type="button"
                      className="ss-edit"
                      onClick={() => {
                        setSnapshot(e);
                        setOpen(id);
                      }}
                      aria-expanded={open === id}
                    >
                      Edit {c.name}
                    </button>
                    <IconButton
                      label={`Move ${c.name} up`}
                      disabled={i === 0}
                      onPress={() => setList(move(list, i, -1))}
                    >
                      <svg
                        viewBox="0 0 24 24"
                        width="14"
                        height="14"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                        aria-hidden="true"
                      >
                        <path d="M12 19V5M6 11l6-6 6 6" />
                      </svg>
                    </IconButton>
                    <IconButton
                      label={`Move ${c.name} down`}
                      disabled={i === list.length - 1}
                      onPress={() => setList(move(list, i, 1))}
                    >
                      <svg
                        viewBox="0 0 24 24"
                        width="14"
                        height="14"
                        fill="none"
                        stroke="currentColor"
                        strokeWidth="2"
                        strokeLinecap="round"
                        strokeLinejoin="round"
                        aria-hidden="true"
                      >
                        <path d="M12 5v14M6 13l6 6 6-6" />
                      </svg>
                    </IconButton>
                    <button
                      type="button"
                      className="ss-ghost ss-btn-red"
                      onClick={() => {
                        setList(list.filter((_, k) => k !== i));
                        setOpen(null);
                      }}
                      aria-label={`Remove collection ${c.name}`}
                    >
                      Remove
                    </button>
                  </>
                }
              >
                <b>{c.label || c.name || "New collection"}</b>
              </SettingField>
            </div>
          );
        })}
      </Panel>
      <div className="ss-actions">
        <button
          type="button"
          className="ss-dash"
          onClick={() => {
            const fresh: CollectionEdit = {
              collection: {
                name: "",
                path: "",
                filename: "{slug}.md",
                format: "yaml-frontmatter",
                fields: [
                  { name: "title", type: "string" },
                  { name: "body", type: "markdown" },
                ],
              },
            };
            setList([...list, fresh]);
            setSnapshot(null);
            setOpen(keyOf(fresh));
          }}
        >
          Add collection
        </button>
        <button
          type="button"
          className="ss-ghost"
          disabled={!dirty || busy}
          onClick={() => void load()}
        >
          Discard changes
        </button>
        {!inShell && (
          <Button
            variant="primary"
            disabled={!dirty || !!busy || !online}
            onPress={() => void save()}
          >
            <Busy busy={!!busy} busyLabel="Saving…" label="Save collections" />
          </Button>
        )}
      </div>
      <OfflineNote online={online} needs="Saving the collections" />
      <p className="ss-hint">
        Saving commits pressroom.yml straight to {site.branch}. Removing a collection keeps its
        files.
      </p>
      {panel}
    </Section>
  );
}
