import { useCallback, useContext, useEffect, useState } from "react";
import { View } from "@tamagui/core";
import {
  ArrowDownIcon,
  ArrowUpIcon,
  Dialog,
  PencilIcon,
  PlusIcon,
  SortableList,
  toast,
  TrashIcon,
  type NavIconName,
} from "@omasiv/components";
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
  TextField,
  Chip,
  Popover,
} from "@omasiv/components";
import { COLLECTION_ICONS } from "../shell/collectionIcon";
import { CollectionPage } from "./CollectionPage";
import { CollectionLinks } from "./CollectionLinks";
import { linkedFrom } from "./collectionRefs";
import { FieldRules } from "./FieldRules";
import { ActionContext, SaveContext, useHeaderAction, useHeaderSave } from "./headerSave";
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
export const FORMATS: { id: Format; label: string }[] = [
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
export const hasToken = (pattern: string) => pattern === "" || /\{[^{}]+\}/.test(pattern);

let nextKey = 0;
/** A client-side id for list rows, so state (like the options text) follows a row when others move. */
const keyed = new WeakMap<object, number>();
export function keyOf(o: object): number {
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
export function listableField(f: Field): boolean {
  if (f.type !== "list") return LISTABLE_TYPES.includes(f.type);
  return !["object", "markdown", "raw", "list"].includes(f.of ?? "string");
}

/**
 * The sidebar icon, shown alone. A press opens the choices; picking one closes it. Auto is the icon
 * the name gives.
 */
export function IconPicker({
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
          size="field"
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

/** The list with the item at `from` taken out and put back at `to`. */
function reorder<T>(xs: T[], from: number, to: number): T[] {
  const out = [...xs];
  const [moved] = out.splice(from, 1);
  out.splice(to, 0, moved);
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
export function FieldsEditor({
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
                <Disclosure framed summary={`Fields of ${f.name || "this field"}`} defaultOpen>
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

/** The changes between the saved collections and the list, one line each, for the changes bar. */
function pendingChanges(saved: Collection[], list: { was?: string; collection: Collection }[]) {
  const out: string[] = [];
  for (const e of list) {
    const name = e.collection.name.trim() || "New collection";
    if (!e.was) out.push(`Add ${name}`);
    else if (e.was !== e.collection.name) out.push(`Rename ${e.was} to ${e.collection.name}`);
    else if (JSON.stringify(e.collection) !== JSON.stringify(saved.find((c) => c.name === e.was)))
      out.push(`Change ${name}`);
  }
  for (const c of saved) if (!list.some((e) => e.was === c.name)) out.push(`Remove ${c.name}`);
  return out;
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
  const [removing, setRemoving] = useState<number | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [focusUrl, setFocusUrl] = useState(false);
  const inShell = useContext(SaveContext) !== null;
  const inActions = useContext(ActionContext) !== null;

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
  // The Add button's new collection: an empty editor, opened straight away.
  const addCollection = () => {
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
  };

  const save = async (): Promise<boolean> => {
    if (!schema) return false;
    // Names are compared trimmed; another collection with the same name would overwrite it.
    const names = list.map((e) => e.collection.name.trim());
    const dup = names.find((n, i) => n && names.indexOf(n) !== i);
    if (dup) {
      setError(`Another collection is already called ${dup}. Names must be unique.`);
      return false;
    }
    const trimmed = list.map((e) =>
      keep(e, { ...e, collection: { ...e.collection, name: e.collection.name.trim() } }),
    );
    // A file name pattern without {slug} would give every entry the same file: catch it here and show where.
    const bad = trimmed.find((e) => !hasToken(e.collection.filename));
    if (bad) {
      setError(
        `${bad.collection.label || bad.collection.name || "A collection"}: the new file name pattern needs a token such as {slug} or a field like {date}.`,
      );
      setSnapshot(bad);
      setOpen(keyOf(bad));
      return false;
    }
    setBusy(true);
    setError("");
    try {
      const s = await bridge.saveCollections(site.id, schema.collections, trimmed);
      setSchema(s);
      setList(s.collections.map((c) => ({ was: c.name, collection: c })));
      toast({ title: "Collections saved on this device", kind: "success" });
      onChanged();
      return true;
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
      return false;
    } finally {
      setBusy(false);
    }
  };

  useHeaderSave({
    dirty,
    busy,
    save: async () => void (await save()),
    changes: schema ? pendingChanges(schema.collections, list) : [],
    discard: () => void load(),
  });
  // In the settings page the Add button is the header's primary action; alone, it sits in the section.
  useHeaderAction(
    inActions
      ? { label: "Add collection", icon: <PlusIcon size={16} />, onPress: addCollection }
      : null,
  );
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
  const openEntry = openIdx >= 0 ? list[openIdx] : null;

  if (openEntry)
    return (
      <>
        {error && <Notice kind="error">{error}</Notice>}
        <CollectionPage
          entry={openEntry}
          index={openIdx}
          isNew={snapshot === null}
          original={schema.collections.find((x) => x.name === openEntry.was)}
          media={media}
          collections={collections}
          saved={schema.collections}
          bridge={bridge}
          focusUrl={focusUrl}
          dirty={dirty}
          onChange={(c) => setAt(openIdx, c)}
          onDone={async () => {
            const ok = !dirty || (await save());
            if (ok) closePanel(false);
            return ok;
          }}
          onCancel={() => closePanel(true)}
        />
        {!inShell && (
          <div className="ss-actions">
            <Button variant="primary" disabled={!dirty || busy} onPress={() => void save()}>
              <Busy busy={busy} busyLabel="Saving…" label="Save collections" />
            </Button>
          </div>
        )}
      </>
    );

  return (
    <Section
      title="Collections"
      description="The folders your entries live in, and the fields each one holds."
      action={
        inActions ? undefined : (
          <Button
            size="pill"
            variant="primary"
            icon={<PlusIcon size={16} />}
            onPress={addCollection}
          >
            Add collection
          </Button>
        )
      }
    >
      {SOURCE_NOTE[schema.source] && <Notice kind="info">{SOURCE_NOTE[schema.source]}</Notice>}
      {error && <Notice kind="error">{error}</Notice>}
      {removing !== null && list[removing] && (
        <Dialog
          open
          onOpenChange={(o) => !o && setRemoving(null)}
          alert
          focusAction="first"
          title={`Remove ${list[removing].collection.label || list[removing].collection.name}?`}
          actions={
            <>
              <Button onPress={() => setRemoving(null)}>Keep it</Button>
              <Button
                variant="primary"
                onPress={() => {
                  setList(list.filter((_, k) => k !== removing));
                  setOpen(null);
                  setRemoving(null);
                }}
              >
                Remove
              </Button>
            </>
          }
        >
          The entries stay on disk; only the collection is removed from the schema.
          {(() => {
            const was = list[removing].was ?? list[removing].collection.name;
            const links = linkedFrom(was, schema.collections);
            return links.length > 0 ? (
              <>
                {" "}
                These fields link to it and will be reported by Health:
                <CollectionLinks links={links} collections={schema.collections} self={was} />
              </>
            ) : null;
          })()}
        </Dialog>
      )}
      <Panel>
        <SortableList
          label="Collections"
          items={list}
          idOf={(e) => String(keyOf(e))}
          nameOf={(e) => e.collection.label || e.collection.name || "New collection"}
          onReorder={(from, to) => setList(reorder(list, from, to))}
          renderItem={(e, i) => {
            const c = e.collection;
            const id = keyOf(e);
            const nField = c.fields.length;
            return (
              <div className={`ss-coll${open === id ? " sel" : ""}`}>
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
                      <IconButton
                        label={`Edit ${c.name}`}
                        aria-expanded={open === id}
                        onPress={() => {
                          setSnapshot(e);
                          setOpen(id);
                        }}
                      >
                        <PencilIcon size={14} strokeWidth={2} />
                      </IconButton>
                      <IconButton
                        label={`Remove collection ${c.name}`}
                        danger
                        onPress={() => setRemoving(i)}
                      >
                        <TrashIcon size={14} strokeWidth={2} />
                      </IconButton>
                    </>
                  }
                >
                  {/* The help line is inset by the same padding; the title takes it too, so they align. */}
                  <View paddingHorizontal="2.5">
                    <b>{c.label || c.name || "New collection"}</b>
                  </View>
                </SettingField>
              </div>
            );
          }}
        />
      </Panel>
      {!inShell && (
        <div className="ss-actions">
          <Button variant="primary" disabled={!dirty || !!busy} onPress={() => void save()}>
            <Busy busy={!!busy} busyLabel="Saving…" label="Save collections" />
          </Button>
        </div>
      )}
      <p className="ss-hint">
        Changes save on this device. Push sends them to {site.branch}. Removing a collection leaves
        its files in place.
      </p>
    </Section>
  );
}
