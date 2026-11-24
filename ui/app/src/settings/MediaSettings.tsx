import {
  Badge,
  Button,
  Card,
  Field,
  IconButton,
  Notice,
  Section,
  Segmented,
} from "@pressroom/components";
import { useCallback, useContext, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { SaveContext, useHeaderSave } from "./headerSave";
import {
  conflictOf,
  errorText,
  type Bridge,
  type Media,
  type Schema,
  type SiteSummary,
  type StorageIdentity,
} from "@pressroom/bridge";
import { Busy, SkelSettings } from "../loading";

const SOURCE_NOTE: Record<string, string> = {
  "pressroom.yml": "",
  ".pages.yml":
    "These media sources come from .pages.yml. Saving writes them to pressroom.yml, which then takes precedence; .pages.yml is left as it is.",
  decap:
    "These media sources come from the site's Decap config. Saving writes them to pressroom.yml, which then takes precedence; the Decap config is left as it is.",
  inferred:
    "These were worked out from the site's folders. Saving writes them to a new pressroom.yml.",
};

/** What a saved storage tells us about a source: its endpoint, and a bucket when the endpoint is written path-style. */
function fromIdentity(
  id: StorageIdentity,
  current: NonNullable<Media["s3"]>,
  others: Media[],
): NonNullable<Media["s3"]> {
  let endpoint = id.endpoint;
  let bucket = current.bucket;
  try {
    const u = new URL(id.endpoint);
    const first = u.pathname.split("/").filter(Boolean)[0];
    endpoint = u.origin;
    if (first && !bucket) bucket = first;
  } catch {
    /* not a URL: keep it as written */
  }
  // Another source on the same storage usually shares its public address.
  const sibling = others.find((m) => m.s3?.endpoint === endpoint && m.s3.publicUrl);
  return {
    ...current,
    endpoint,
    bucket,
    publicUrl: current.publicUrl || sibling?.s3?.publicUrl || "",
    prefix: current.prefix ?? sibling?.s3?.prefix,
  };
}

const fresh = (taken: string[]): Media => {
  let n = taken.length + 1;
  while (taken.includes(`media${n}`)) n++;
  return {
    name: taken.length === 0 ? "images" : `media${n}`,
    input: "",
    output: "",
    storage: "repo",
  };
};

/** Settings > Media: where images and uploads go. The first source is the default (ADR 0014, 0018). */
export function MediaSettings({
  bridge,
  site,
  onChanged,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onChanged(): void;
}) {
  const [schema, setSchema] = useState<Schema | null>(null);
  const [list, setList] = useState<Media[]>([]);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [status, setStatus] = useState("");
  const [identities, setIdentities] = useState<StorageIdentity[]>([]);
  useEffect(() => {
    bridge.listStorage().then(setIdentities, () => undefined);
  }, [bridge]);
  const [open, setOpen] = useState<number | null>(null);
  const [snapshot, setSnapshot] = useState<Media | null>(null); // the source as it was when editing began; null for a new one
  const online = useOnline();
  const inShell = useContext(SaveContext) !== null;

  const load = useCallback(async () => {
    setError("");
    setStale(false);
    try {
      const s = await bridge.getSchema(site.id);
      setSchema(s);
      setList(s.media ?? []);
      setOpen(null);
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, site.id]);
  useEffect(() => {
    void load();
  }, [load]);

  const dirty = !!schema && JSON.stringify(list) !== JSON.stringify(schema.media ?? []);
  const setAt = (i: number, m: Media) => setList(list.map((x, k) => (k === i ? m : x)));
  const cancel = (i: number) => {
    if (snapshot === null) setList((l) => l.filter((_, k) => k !== i));
    else setList((l) => l.map((x, k) => (k === i ? snapshot : x)));
    setOpen(null);
    setSnapshot(null);
  };
  const move = (i: number, d: number) => {
    setOpen(null);
    const out = [...list];
    [out[i], out[i + d]] = [out[i + d], out[i]];
    setList(out);
  };

  const save = async () => {
    if (!schema) return;
    setBusy(true);
    setError("");
    setStatus("");
    try {
      const s = await bridge.saveMediaConfig(site.id, schema.media ?? [], list);
      setSchema(s);
      setList(s.media ?? []);
      setOpen(null);
      setStatus("Media settings saved to pressroom.yml");
      onChanged();
    } catch (e) {
      setError(explain(e, "Saving the media settings"));
      setStale(conflictOf(e)?.kind === "stale");
    } finally {
      setBusy(false);
    }
  };
  useHeaderSave({ dirty: dirty && online, busy, save });

  if (!schema) return error ? <Notice kind="error">{error}</Notice> : <SkelSettings />;

  return (
    <Section
      title="Media"
      description="Where images and uploads go. The first source is the default for new images."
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
      {list.length === 0 && (
        <Card>
          <Field>
            <span className="pr-muted">
              This site has no media source yet. Add one so images can be uploaded.
            </span>
          </Field>
        </Card>
      )}
      <Card>
        {list.map((m, i) => {
          const set = (patch: Partial<Media>) => setAt(i, { ...m, ...patch, inferred: undefined });
          const s3 = m.s3 ?? { bucket: "", publicUrl: "" };
          const label = (t: string) => `${t} (${m.name || `source ${i + 1}`})`;
          const editing = open === i;
          const where =
            m.storage === "s3"
              ? `${s3.bucket || "no bucket"} · ${s3.publicUrl || "no public URL"}`
              : `${m.input || "no folder"} → ${m.output || (m.input ? `/${m.input.replace(/^(static|public)\//, "")}` : "")}`;
          return (
            <div key={i}>
              <Field
                help={<span className="ss-mono">{where}</span>}
                action={
                  <>
                    {!editing && (
                      <button
                        type="button"
                        className="ss-edit"
                        onClick={() => {
                          setSnapshot(m);
                          setOpen(i);
                        }}
                      >
                        Edit {m.name || `source ${i + 1}`}
                      </button>
                    )}
                    <IconButton
                      label={`Move ${m.name} up`}
                      disabled={i === 0}
                      onPress={() => move(i, -1)}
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
                      label={`Move ${m.name} down`}
                      disabled={i === list.length - 1}
                      onPress={() => move(i, 1)}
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
                        setOpen(null);
                        setList(list.filter((_, k) => k !== i));
                      }}
                      aria-label={`Remove media source ${m.name}`}
                    >
                      Remove
                    </button>
                  </>
                }
              >
                <b>{m.name || "New source"}</b>{" "}
                {i === 0 && (
                  <span
                    style={{
                      display: "inline-flex",
                      flexDirection: "column",
                      justifyContent: "center",
                      verticalAlign: "middle",
                    }}
                  >
                    <Badge state="published">Default</Badge>
                  </span>
                )}{" "}
                {m.inferred && <Badge state="neutral">Guessed</Badge>}{" "}
                {m.storage === "s3" && <Badge state="neutral">Object storage</Badge>}
              </Field>
              {editing && (
                <>
                  <div className="ss-grid2 ss-ed">
                    <label>
                      Name
                      <input
                        className="ss-inp m"
                        aria-label={label("Name")}
                        autoFocus
                        value={m.name}
                        onChange={(e) => set({ name: e.target.value })}
                        spellCheck={false}
                      />
                    </label>
                    <label>
                      Stored in
                      <Segmented<"repo" | "s3">
                        compact
                        label={label("Stored in")}
                        value={m.storage}
                        onChange={(storage) =>
                          set(
                            storage === "s3"
                              ? {
                                  storage,
                                  input: "",
                                  output: "",
                                  s3: m.s3 ?? { bucket: "", publicUrl: "" },
                                }
                              : { storage, s3: undefined },
                          )
                        }
                        options={[
                          { value: "repo", label: "Repository folder" },
                          { value: "s3", label: "Object storage" },
                        ]}
                      />
                    </label>
                    {m.storage === "repo" ? (
                      <>
                        <label>
                          Folder
                          <input
                            className="ss-inp m"
                            aria-label={label("Folder")}
                            value={m.input}
                            onChange={(e) => set({ input: e.target.value })}
                            placeholder="static/images"
                            spellCheck={false}
                          />
                        </label>
                        <label>
                          Public address
                          <input
                            className="ss-inp m"
                            aria-label={label("Public address")}
                            value={m.output}
                            onChange={(e) => set({ output: e.target.value })}
                            placeholder={
                              m.input ? `/${m.input.replace(/^(static|public)\//, "")}` : "/images"
                            }
                            spellCheck={false}
                          />
                        </label>
                        <label>
                          Largest width (px)
                          <input
                            className="ss-inp"
                            type="number"
                            min={0}
                            aria-label={label("Largest width")}
                            value={m.maxWidth ?? ""}
                            onChange={(e) =>
                              set({ maxWidth: e.target.value ? Number(e.target.value) : undefined })
                            }
                            placeholder="Default"
                          />
                        </label>
                      </>
                    ) : (
                      <>
                        <label className="ss-full">
                          Saved object storage
                          <select
                            className="ss-inp"
                            aria-label={label("Saved object storage")}
                            value={
                              identities.find(
                                (x) =>
                                  x.endpoint === s3.endpoint ||
                                  (s3.endpoint && x.endpoint.startsWith(`${s3.endpoint}/`)),
                              )?.id ?? ""
                            }
                            onChange={(e) => {
                              const id = identities.find((x) => x.id === e.target.value);
                              set({
                                s3: id
                                  ? fromIdentity(
                                      id,
                                      s3,
                                      list.filter((_, k) => k !== i),
                                    )
                                  : { ...s3, endpoint: undefined },
                              });
                            }}
                          >
                            <option value="">
                              {identities.length === 0
                                ? "None saved yet"
                                : "Choose one, or enter an endpoint below"}
                            </option>
                            {identities.map((x) => (
                              <option key={x.id} value={x.id}>
                                {x.label} · {x.endpoint}
                              </option>
                            ))}
                          </select>
                          {identities.length === 0 && (
                            <small className="md-hint">
                              Add one in Settings &gt; Object storage; its keys stay on this device.
                            </small>
                          )}
                        </label>
                        <label>
                          Bucket
                          <input
                            className="ss-inp m"
                            aria-label={label("Bucket")}
                            value={s3.bucket}
                            onChange={(e) => set({ s3: { ...s3, bucket: e.target.value } })}
                            spellCheck={false}
                          />
                        </label>
                        <label>
                          Public URL
                          <input
                            className="ss-inp m"
                            aria-label={label("Public URL")}
                            value={s3.publicUrl}
                            onChange={(e) => set({ s3: { ...s3, publicUrl: e.target.value } })}
                            placeholder="https://cdn.example.com"
                            spellCheck={false}
                          />
                        </label>
                        <label>
                          Endpoint
                          <input
                            className="ss-inp m"
                            aria-label={label("Endpoint")}
                            value={s3.endpoint ?? ""}
                            onChange={(e) =>
                              set({ s3: { ...s3, endpoint: e.target.value || undefined } })
                            }
                            placeholder="Optional"
                            spellCheck={false}
                          />
                        </label>
                        <label>
                          Folder in the bucket
                          <input
                            className="ss-inp m"
                            aria-label={label("Folder in the bucket")}
                            value={s3.prefix ?? ""}
                            onChange={(e) =>
                              set({ s3: { ...s3, prefix: e.target.value || undefined } })
                            }
                            placeholder="{year}/{month}"
                            spellCheck={false}
                          />
                        </label>
                      </>
                    )}
                  </div>
                  <div className="ss-edit-foot">
                    <Button onPress={() => cancel(i)}>Cancel</Button>
                    <button
                      type="button"
                      className="ss-edit"
                      onClick={() => {
                        setOpen(null);
                        setSnapshot(null);
                      }}
                    >
                      Done
                    </button>
                  </div>
                </>
              )}
            </div>
          );
        })}
      </Card>
      <div className="ss-actions">
        <button
          type="button"
          className="ss-dash"
          onClick={() => {
            const f = fresh(list.map((m) => m.name));
            setList([...list, f]);
            setSnapshot(null);
            setOpen(list.length);
          }}
        >
          Add media source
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
            <Busy busy={!!busy} busyLabel="Saving…" label="Save media settings" />
          </Button>
        )}
      </div>
      <OfflineNote online={online} needs="Saving the media settings" />
      <p className="ss-hint">
        Saving commits pressroom.yml straight to {site.branch}. Removing a source keeps its files.
        Keys and endpoints for object storage are set per device in Settings &gt; Object storage.
      </p>
    </Section>
  );
}
