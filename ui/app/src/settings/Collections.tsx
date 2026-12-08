import { useCallback, useContext, useEffect, useState } from "react";
import { ArrowDownIcon, ArrowUpIcon, toast, type NavIconName } from "@omasiv/components";
import {
  Badge,
  Button,
  Checkbox,
  Disclosure,
  Panel,
  Field as SettingField,
  IconButton,
  NavIcon,
  Notice,
  Section,
  Select,
  Sheet,
  TextField,
  Chip,
  OrderedList,
  Popover,
  RowButton,
} from "@omasiv/components";
import { COLLECTION_ICONS, collectionIcon } from "../shell/collectionIcon";
import { FieldRules } from "./FieldRules";
import { SaveContext, useHeaderSave } from "./headerSave";
import { explain } from "../sync";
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
} from "@omasiv/bridge";
import { Busy, SkelSettings } from "../loading";
import { listColumns } from "../content/list/query";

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
  "omasiv.yml": "",
  ".pages.yml":
    "This site's collections come from .pages.yml. Saving writes them to omasiv.yml, which then takes precedence; .pages.yml is left as it is.",
  decap:
    "This site's collections come from its Decap config. Saving writes them to omasiv.yml, which then takes precedence; the Decap config is left as it is.",
  inferred:
    "These collections were worked out from the site's files. Saving writes them to a new omasiv.yml.",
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

const LISTABLE_TYPES: FieldType[] = [
  "string",
  "text",
  "number",
  "boolean",
  "date",
  "datetime",
  "select",
  "image",
  "relation",
  "ref",
];

/**
 * Whether a field can be a column in the entry list: a single value or a list of single values.
 * Objects, markdown bodies and raw blocks cannot, nor can a list of them.
 */
function listableField(f: Field): boolean {
  if (f.type !== "list") return LISTABLE_TYPES.includes(f.type);
  return !["object", "markdown", "raw", "list"].includes(f.of ?? "string");
}

/**
 * The sidebar icon, shown alone. A press opens the choices; picking one closes it. Auto is the icon
 * the name gives.
 */
function IconPicker({
  value,
  auto,
  onChange,
}: {
  value?: NavIconName;
  auto: NavIconName;
  onChange(icon: NavIconName | undefined): void;
}) {
  const [open, setOpen] = useState(false);
  const pick = (icon: NavIconName | undefined) => {
    onChange(icon);
    setOpen(false);
  };
  return (
    <Popover
      open={open}
      onOpenChange={setOpen}
      label="Sidebar icon"
      trigger={
        <IconButton
          label={`Sidebar icon: ${value ?? `Automatic (${auto})`}`}
          title={`Sidebar icon: ${value ?? `automatic, ${auto}`}`}
          aria-haspopup="dialog"
          aria-expanded={open}
        >
          <NavIcon name={value ?? auto} />
        </IconButton>
      }
    >
      <div className="ss-icon-pop">
        <Chip
          type="button"
          role="radio"
          checked={!value}
          aria-label={`Automatic (${auto})`}
          title={`Automatic: ${auto}, from the name`}
          onPress={() => pick(undefined)}
        >
          Auto
        </Chip>
        {COLLECTION_ICONS.map((n) => (
          <Chip
            key={n}
            role="radio"
            checked={value === n}
            aria-label={`Icon: ${n}`}
            title={n}
            onPress={() => pick(n)}
          >
            <NavIcon name={n} />
          </Chip>
        ))}
      </div>
    </Popover>
  );
}

/** Returns a copy of next that keeps prev's row id. */
function keep<T extends object>(prev: T, next: T): T {
  keyed.set(next, keyOf(prev));
  return next;
}

/** The list with the entries at a and b exchanged. */
function swap<T>(xs: T[], a: number, b: number): T[] {
  const out = [...xs];
  [out[a], out[b]] = [out[b], out[a]];
  return out;
}

/**
 * The file's body is a markdown field named body; it is not edited as a field, so the table leaves
 * it out. It stays in the collection, where it is.
 */
const isBody = (f: Field) => f.name === "body" && f.type === "markdown";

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
    <TextField
      label="Options"
      value={text}
      placeholder="draft, live"
      onChange={(v) => {
        setText(v);
        onChange(
          v
            .split(",")
            .map((o) => o.trim())
            .filter(Boolean),
        );
      }}
    />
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
  // The rows the table shows, by their place in fields; the arrows move past hidden ones.
  const shown = fields.flatMap((f, i) => (isBody(f) ? [] : [i]));
  return (
    <div className="pr-fields-editor">
      {!sub && (
        <div className="ss-ft h" aria-hidden="true">
          <span className="ss-cc">ORDER</span>
          <span>NAME</span>
          <span>LABEL</span>
          <span>TYPE</span>
          <span className="ss-cc">REQUIRED</span>
          <span className="ss-cc">UNIQUE</span>
          <span></span>
        </div>
      )}
      {fields.map((f, i) => {
        if (isBody(f)) return null;
        const id = `${path}.${keyOf(f)}`;
        const pos = shown.indexOf(i);
        const nests = f.type === "object" || (f.type === "list" && f.of === "object");
        const kind = f.type === "list" ? f.of : f.type;
        const canUnique = f.type === "string" || f.type === "number";
        return (
          <fieldset key={id} className="ss-fieldrow" aria-label={`Field ${f.name || i + 1}`}>
            <div className={`ss-ft${sub ? " sub" : ""}`}>
              <span className="ss-move">
                <IconButton
                  size="small"
                  label={`Move ${f.name || "field"} up`}
                  disabled={pos <= 0}
                  onPress={() => onChange(swap(fields, i, shown[pos - 1]))}
                >
                  <ArrowUpIcon size={14} strokeWidth={2} />
                </IconButton>
                <IconButton
                  size="small"
                  label={`Move ${f.name || "field"} down`}
                  disabled={pos === shown.length - 1}
                  onPress={() => onChange(swap(fields, i, shown[pos + 1]))}
                >
                  <ArrowDownIcon size={14} strokeWidth={2} />
                </IconButton>
              </span>
              <TextField
                label="Name"
                hideLabel
                input={{ spellCheck: false }}
                value={f.name}
                onChange={(v) => set(i, { ...f, name: v })}
              />
              <TextField
                label="Label"
                hideLabel
                value={f.label ?? ""}
                onChange={(v) => set(i, { ...f, label: v || undefined })}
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
              <span className="ss-cc">
                <Checkbox
                  label={null}
                  aria-label="Required"
                  checked={!!f.required}
                  onChange={(v) => set(i, { ...f, required: v || undefined })}
                />
              </span>
              <span className="ss-cc">
                {canUnique ? (
                  <Checkbox
                    label={null}
                    aria-label="Unique: no other entry has the same value"
                    checked={!!f.unique}
                    onChange={(v) => set(i, { ...f, unique: v || undefined })}
                  />
                ) : null}
              </span>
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
                    <TextField
                      label="Data file"
                      value={f.file ?? ""}
                      placeholder="data/authors.yml"
                      input={{ spellCheck: false }}
                      onChange={(v) => set(i, { ...f, file: v || undefined })}
                    />
                    <TextField
                      label="Records under"
                      value={f.key ?? ""}
                      placeholder="(the whole file)"
                      input={{ spellCheck: false }}
                      onChange={(v) => set(i, { ...f, key: v || undefined })}
                    />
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
              <div className="pr-nested">
                <Disclosure summary={`Fields of ${f.name || "this field"}`} defaultOpen>
                  <FieldsEditor
                    bridge={bridge}
                    fields={f.fields ?? []}
                    media={media}
                    collections={collections}
                    path={id}
                    sub
                    onChange={(sub) => set(i, { ...f, fields: sub })}
                  />
                </Disclosure>
              </div>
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

/** Settings > Collections: the site's content model, written to omasiv.yml. */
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
  const [focusUrl, setFocusUrl] = useState(false);
  const inShell = useContext(SaveContext) !== null;

  const load = useCallback(async () => {
    setError("");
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
    try {
      const s = await bridge.saveCollections(site.id, schema.collections, list);
      setSchema(s);
      setList(s.collections.map((c) => ({ was: c.name, collection: c })));
      toast({ title: "Collections saved on this device", kind: "success" });
      onChanged();
    } catch (e) {
      const stale = conflictOf(e)?.kind === "stale";
      toast({
        title: "Couldn't save the collections",
        body: explain(e, "Saving the collections"),
        kind: "error",
        action: stale
          ? { label: "Reload (discards these edits)", onPress: () => void load() }
          : undefined,
      });
    } finally {
      setBusy(false);
    }
  };

  useHeaderSave({ dirty, busy, save });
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
            <span className="ss-hint">Saving commits omasiv.yml straight to {site.branch}.</span>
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
            <section className="ss-sec" aria-label="Details">
              <h3 className="ss-sec-title">Details</h3>
              <div className="ss-grid2">
                <div className="ss-icon-label">
                  <div className="ss-icon-slot">
                    <IconPicker
                      value={COLLECTION_ICONS.find((n) => n === c.icon)}
                      auto={collectionIcon({ ...c, icon: undefined })}
                      onChange={(icon) => setAt(i, { ...c, icon })}
                    />
                  </div>
                  <TextField
                    label="Label"
                    value={c.label ?? ""}
                    onChange={(v) => setAt(i, { ...c, label: v || undefined })}
                  />
                </div>
                <TextField
                  label="Name"
                  value={c.name}
                  onChange={(v) => setAt(i, { ...c, name: v })}
                  input={{ spellCheck: false }}
                />
                <TextField
                  label="Folder"
                  changed={
                    !!e.was && c.path !== schema.collections.find((x) => x.name === e.was)?.path
                  }
                  value={c.path}
                  onChange={(v) => setAt(i, { ...c, path: v })}
                  placeholder="content/posts"
                  input={{ spellCheck: false }}
                />
                <TextField
                  label="New file names"
                  help={hasToken(c.filename) ? undefined : "Needs a token like {slug}"}
                  value={c.filename}
                  onChange={(v) => setAt(i, { ...c, filename: v })}
                  placeholder="{slug}.md"
                  input={{ spellCheck: false, "aria-invalid": !hasToken(c.filename) || undefined }}
                />
                <div className="ss-cell">
                  <TextField
                    label="Page address"
                    value={c.url ?? ""}
                    onChange={(v) => setAt(i, { ...c, url: v || undefined })}
                    placeholder={c.urlGuess ? "Not set" : "/posts/{slug}/"}
                    input={{ autoFocus: focusUrl, spellCheck: false }}
                  />
                  {!c.url && c.urlGuess && (
                    <div className="ss-guess-menu">
                      <RowButton
                        appearance="suggestion"
                        title="Use this address"
                        // Pressed before the field loses focus, which would close the menu and swallow the click.
                        onMouseDown={(ev) => {
                          ev.preventDefault();
                          setAt(i, { ...c, url: c.urlGuess });
                        }}
                        onPress={() => setAt(i, { ...c, url: c.urlGuess })}
                      >
                        <small>Guessed from the folder</small>
                        <span className="ss-guess-row">
                          <code>{c.urlGuess}</code>
                          <span>Use it</span>
                        </span>
                      </RowButton>
                    </div>
                  )}
                </div>
                <Select
                  label="Format"
                  fill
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
            </section>
            <section className="ss-sec" aria-label="List page">
              <h3 className="ss-sec-title">List page</h3>
              <div className="ss-grid2">
                <div className="ss-list-cols">
                  <span className="ss-listed-head">Columns in the entry list</span>
                  <OrderedList
                    label="Columns in the entry list"
                    items={listColumns(c).map((n) => ({
                      id: n,
                      label: c.fields.find((f) => f.name === n)?.label || n,
                    }))}
                    minItems={1}
                    onReorder={(from, to) => {
                      const names = [...listColumns(c)];
                      const [moved] = names.splice(from, 1);
                      names.splice(to, 0, moved);
                      setAt(i, { ...c, view: { ...c.view, fields: names } });
                    }}
                    onRemove={(name) =>
                      setAt(i, {
                        ...c,
                        view: {
                          ...c.view,
                          fields: listColumns(c).filter((n) => n !== name),
                        },
                      })
                    }
                  />
                  <Select
                    label="Add a column"
                    value=""
                    onChange={(name) =>
                      name &&
                      setAt(i, {
                        ...c,
                        view: { ...c.view, fields: [...listColumns(c), name] },
                      })
                    }
                  >
                    <option value="">Choose a field…</option>
                    {c.fields
                      .filter(
                        (f) =>
                          f.name &&
                          f.name !== "title" &&
                          listableField(f) &&
                          !listColumns(c).includes(f.name),
                      )
                      .map((f) => (
                        <option key={f.name} value={f.name}>
                          {f.label || f.name}
                        </option>
                      ))}
                  </Select>
                </div>
              </div>
            </section>
            <section className="ss-sec" aria-label="Fields">
              <h3 className="ss-sec-title">Fields</h3>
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
            </section>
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
      {error && <Notice kind="error">{error}</Notice>}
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
                    <Button
                      size="row"
                      onPress={() => {
                        setSnapshot(e);
                        setOpen(id);
                      }}
                      aria-expanded={open === id}
                    >
                      Edit {c.name}
                    </Button>
                    <IconButton
                      label={`Move ${c.name} up`}
                      disabled={i === 0}
                      onPress={() => setList(move(list, i, -1))}
                    >
                      <ArrowUpIcon size={14} strokeWidth={2} />
                    </IconButton>
                    <IconButton
                      label={`Move ${c.name} down`}
                      disabled={i === list.length - 1}
                      onPress={() => setList(move(list, i, 1))}
                    >
                      <ArrowDownIcon size={14} strokeWidth={2} />
                    </IconButton>
                    <Button
                      variant="dangerQuiet"
                      size="small"
                      onPress={() => {
                        setList(list.filter((_, k) => k !== i));
                        setOpen(null);
                      }}
                      aria-label={`Remove collection ${c.name}`}
                    >
                      Remove
                    </Button>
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
        <Button
          size="small"
          onPress={() => {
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
        </Button>
        <Button variant="ghost" size="small" disabled={!dirty || busy} onPress={() => void load()}>
          Discard changes
        </Button>
        {!inShell && (
          <Button
            variant="primary"
            disabled={!dirty || !!busy}
            onPress={() => void save()}
          >
            <Busy busy={!!busy} busyLabel="Saving…" label="Save collections" />
          </Button>
        )}
      </div>
      <p className="ss-hint">
        Saving commits omasiv.yml straight to {site.branch}. Removing a collection keeps its files.
      </p>
      {panel}
    </Section>
  );
}
