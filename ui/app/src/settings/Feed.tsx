import {
  Button,
  Panel,
  Checkbox,
  Dialog,
  Field,
  Notice,
  Section,
  StatusBadge,
  Switch,
  TextField,
} from "@pressroom/components";
import { useCallback, useContext, useEffect, useState, type ReactNode } from "react";
import { CodeBlock } from "@pressroom/editor";
import { SaveContext, useHeaderSave } from "./headerSave";
import { explain, OfflineNote, useOnline } from "../sync";
import {
  conflictOf,
  errorText,
  type Bridge,
  type Collection,
  type FeedSettings,
  type FeedSource,
  type FeedStatus,
  type LiveCheck,
  type SiteSummary,
} from "@pressroom/bridge";
import { Busy, SkelSettings } from "../loading";

/** A feed the site made its own way: what its files say, read-only. */
function OwnFeed({ status }: { status: FeedStatus }) {
  const s = status.settings;
  const r = status.read;
  const rows: [string, ReactNode][] = [];
  if (status.feedPath) rows.push(["Address", <code>{status.feedPath}</code>]);
  if (r.title) rows.push(["Title", s.title]);
  if (r.description) rows.push(["Description", s.description]);
  if (r.siteUrl) rows.push(["Site address", s.siteUrl]);
  if (r.limit) rows.push(["Items in the feed", s.limit === 0 ? "all" : String(s.limit)]);
  if (r.fullContent) rows.push(["Content", s.fullContent ? "full content" : "summaries"]);
  if (r.collections) rows.push(["Collections", s.collections.map((c) => c.name).join(", ")]);
  const [shown, setShown] = useState(false);
  return (
    <div aria-label="The site's own feed" role="group">
      <Notice kind="info">
        This site already has a feed, made by <strong>{status.how}</strong>. The app shows it but
        doesn't change it: edit its files to change it.
      </Notice>
      <Panel>
        {rows.map(([k, v]) => (
          <Field key={k} label={k}>
            {v}
          </Field>
        ))}
        <Field label="Files">
          <span className="ss-mono">{status.files.join(" · ")}</span>
        </Field>
        {rows.length < 3 && (
          <Field>
            <span className="pr-muted">Other settings are in code the app can't read.</span>
          </Field>
        )}
        {status.preview && (
          <Field action={<Button onPress={() => setShown(true)}>View {status.previewFile}</Button>}>
            <span className="pr-muted">The code that makes the feed.</span>
          </Field>
        )}
      </Panel>
      <Dialog
        open={shown}
        onOpenChange={setShown}
        title={status.previewFile ?? "Feed code"}
        width={760}
        actions={<Button onPress={() => setShown(false)}>Close</Button>}
      >
        <CodeBlock className="ss-pre" code={status.preview ?? ""} file={status.previewFile ?? ""} />
      </Dialog>
    </div>
  );
}

/** Settings > Feed: the site's RSS feed (ADR 0019). */
export function Feed({ bridge, site }: { bridge: Bridge; site: SiteSummary }) {
  const [status, setStatus] = useState<FeedStatus | null>(null);
  const [form, setForm] = useState<FeedSettings | null>(null);
  const [collections, setCollections] = useState<Collection[]>([]);
  const [settingUp, setSettingUp] = useState(false);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [saved, setSaved] = useState("");
  const [live, setLive] = useState<LiveCheck | null>(null);
  const online = useOnline();
  const inShell = useContext(SaveContext) !== null;

  const show = (st: FeedStatus) => {
    setStatus(st);
    setForm(structuredClone(st.settings));
    setSettingUp(false);
  };
  const load = useCallback(async () => {
    setError("");
    setStale(false);
    try {
      show(await bridge.getFeed(site.id));
      setCollections(
        (await bridge.getSchema(site.id).catch(() => ({ collections: [] as Collection[] })))
          .collections,
      );
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, site.id]);
  useEffect(() => {
    void load();
  }, [load]);

  const dirty = !!status && !!form && JSON.stringify(form) !== JSON.stringify(status.settings);
  const save = async (next: FeedSettings) => {
    if (!status) return;
    setBusy(true);
    setError("");
    setSaved("");
    try {
      const st = await bridge.saveFeed(site.id, status.settings, next);
      show(st);
      setSaved(
        next.enabled
          ? `Saved. The feed changes once ${site.branch} is deployed.`
          : "The feed is off.",
      );
    } catch (e) {
      setError(explain(e, "Saving the feed"));
      setStale(conflictOf(e)?.kind === "stale");
    } finally {
      setBusy(false);
    }
  };

  const editing =
    !!status &&
    !settingUp &&
    (status.kind === "builtin" ||
      status.kind === "app" ||
      (status.kind === "custom" && status.can.enabled));
  useHeaderSave({
    dirty: editing && dirty && online,
    busy,
    save: () => (form ? save(form) : undefined),
  });
  if (!status || !form) return error ? <Notice kind="error">{error}</Notice> : <SkelSettings />;
  const can = status.can;
  const app = status.kind === "app" || status.kind === "none";
  const set = (p: Partial<FeedSettings>) => setForm({ ...form, ...p });

  const picked = (name: string) => form.collections.find((c) => c.name === name);
  const toggleCollection = (c: Collection, on: boolean) => {
    const rest = form.collections.filter((x) => x.name !== c.name);
    const added: FeedSource = {
      name: c.name,
      ...(status.generator === "astro" ? { url: `/${c.name}/{slug}/` } : {}),
    };
    set({ collections: on ? [...rest, added] : rest });
  };

  const fields = (
    <>
      {(can.title || form.title) && (
        <Field label="Title">
          <TextField
            label="Title"
            hideLabel
            value={form.title}
            disabled={!can.title}
            placeholder={site.name}
            onChange={(v) => set({ title: v })}
          />
        </Field>
      )}
      {(can.description || form.description) && (
        <Field label="Description">
          <TextField
            label="Description"
            hideLabel
            value={form.description}
            disabled={!can.description}
            onChange={(v) => set({ description: v })}
          />
        </Field>
      )}
      {(can.siteUrl || form.siteUrl) && (
        <Field
          label="Site address"
          action={
            can.siteUrl && !form.siteUrl && site.liveUrl ? (
              <Button onPress={() => set({ siteUrl: site.liveUrl! })}>Use the live address</Button>
            ) : undefined
          }
        >
          <TextField
            label="Site address"
            hideLabel
            value={form.siteUrl}
            disabled={!can.siteUrl}
            placeholder={site.liveUrl || "https://example.com"}
            onChange={(v) => set({ siteUrl: v })}
          />
        </Field>
      )}
      {can.limit && (
        <Field
          label="Items"
          help={status.generator === "jekyll" ? "At least 1" : "How many recent items; 0 means all"}
        >
          <TextField
            label="Items in the feed"
            hideLabel
            type="text"
            input={{ inputMode: "numeric" }}
            value={String(form.limit)}
            onChange={(v) =>
              set({ limit: Math.min(10000, Math.max(0, Math.trunc(Number(v) || 0))) })
            }
          />
        </Field>
      )}
      {can.collections && (
        <Field label="Collections">
          <div className="pr-stack">
            {collections.length === 0 && (
              <span className="pr-muted">This site has no collections yet.</span>
            )}
            {collections.map((c) => {
              const p = picked(c.name);
              return (
                <div key={c.name} className="pr-stack">
                  <Checkbox
                    label={c.label || c.name}
                    checked={!!p}
                    onChange={(on) => toggleCollection(c, on)}
                  />
                  {p && status.generator === "astro" && (
                    <TextField
                      label={`Entry address for ${c.name}`}
                      hideLabel
                      value={p.url ?? ""}
                      input={{ spellCheck: false }}
                      onChange={(v) =>
                        set({
                          collections: form.collections.map((x) =>
                            x.name === c.name ? { ...x, url: v } : x,
                          ),
                        })
                      }
                    />
                  )}
                </div>
              );
            })}
          </div>
        </Field>
      )}
      {can.fullContent && (
        <Field
          label="Content"
          help="Off: each item carries its description or excerpt."
          action={
            <Switch
              label="Full content in each item"
              hideLabel
              checked={form.fullContent}
              onChange={(on) => set({ fullContent: on })}
            />
          }
        >
          Full content in each item
        </Field>
      )}
      {status.fixed?.map((f) => (
        <Field key={f}>
          <span className="pr-muted">{f}</span>
        </Field>
      ))}
    </>
  );

  const on = status.settings.enabled;
  const editable =
    status.kind === "builtin" || status.kind === "app" || (status.kind === "custom" && can.enabled);
  return (
    <>
      {error && (
        <Notice
          kind="error"

          actions={
            stale ? (
              <Button onPress={() => void load()}>Reload (discards these changes)</Button>
            ) : undefined
          }
        >
          {error}
        </Notice>
      )}
      {saved && <Notice kind="success">{saved}</Notice>}
      <Section
        title="RSS feed"
        description="What your generator publishes, read from the repository."
      >
        {status.kind === "unknown" && (
          <Panel>
            <Field>
              <span className="pr-muted">
                {status.how} No feed was found
                {status.generator ? "" : ", and the site's generator wasn't recognised"}.
              </span>
            </Field>
          </Panel>
        )}

        {status.kind === "custom" && !can.enabled && <OwnFeed status={status} />}

        {editable && (
          <Panel>
            <Field
              help={
                <>
                  {on ? "The feed is on" : "The feed is off"}: {status.how}.
                  {on && status.feedPath && (
                    <>
                      {" "}
                      Readers subscribe at <code>{status.feedPath}</code>.
                    </>
                  )}
                </>
              }
              action={
                <>
                  <StatusBadge state={on ? "published" : "warn"}>
                    {on ? "Set up" : "Off"}
                  </StatusBadge>
                  {on && status.feedPath && (
                    <Button
                      disabled={busy || !online}
                      onPress={() =>
                        void bridge
                          .checkFeedLive(site.id)
                          .then(setLive, (e) => setError(explain(e, "Checking the live site")))
                      }
                    >
                      Check live site
                    </Button>
                  )}
                </>
              }
            >
              <b>{status.how}</b>
            </Field>
            {status.feedPath && (
              <Field label="Path">
                <span className="ss-mono">{status.feedPath}</span>
              </Field>
            )}
            {app && status.kind === "app" && (
              <Field label="Files">
                <span className="ss-mono">{status.files.join(" · ")}</span>
              </Field>
            )}
            {live && (
              <div className="ss-pad">
                <Notice kind={live.ok ? "success" : "error"}>
                  {live.ok ? "✓" : "✗"} {live.url}: {live.detail}
                </Notice>
              </div>
            )}
          </Panel>
        )}

        {status.kind === "none" && !settingUp && (
          <Panel>
            <Field
              action={
                <Button
                  variant="primary"
                  onPress={() => {
                    setSettingUp(true);
                    set({ enabled: true, title: form.title || site.name });
                  }}
                >
                  Set up a feed
                </Button>
              }
            >
              <span className="pr-muted">This site has no RSS feed. {status.how}.</span>
            </Field>
          </Panel>
        )}
      </Section>

      {editable && (
        <Section title="Feed details" description="Shown to people who subscribe.">
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void save(form);
            }}
          >
            <Panel>
              {can.enabled && (
                <Field
                  action={
                    <Switch
                      label="Publish a feed"
                      hideLabel
                      checked={form.enabled}
                      onChange={(v) => set({ enabled: v })}
                    />
                  }
                >
                  <b>Publish a feed</b>
                </Field>
              )}
              {(form.enabled || status.kind === "builtin") && fields}
              <Field
                action={
                  <>
                    <Button
                      variant="ghost"
                      disabled={!dirty || busy}
                      onPress={() => setForm(structuredClone(status.settings))}
                    >
                      Discard changes
                    </Button>
                    {!inShell && (
                      <Button
                        type="submit"
                        variant="primary"
                        disabled={!dirty || !!busy || !online}
                      >
                        <Busy busy={!!busy} busyLabel="Saving…" label="Save feed" />
                      </Button>
                    )}
                  </>
                }
              >
                <span className="pr-muted">Other settings are in code the app can't read.</span>
              </Field>
            </Panel>
          </form>
        </Section>
      )}

      {status.kind === "none" && settingUp && (
        <Section title="Set up a feed">
          <form
            onSubmit={(e) => {
              e.preventDefault();
              void save(form);
            }}
            aria-label="Set up a feed"
          >
            <Panel>
              {fields}
              <Field
                action={
                  <>
                    <Button disabled={busy} onPress={() => show(status)}>
                      Cancel
                    </Button>
                    <Button type="submit" variant="primary" disabled={!!busy || !online}>
                      <Busy busy={!!busy} busyLabel="Saving…" label="Add the feed" />
                    </Button>
                  </>
                }
              >
                <span />
              </Field>
            </Panel>
          </form>
        </Section>
      )}

      <OfflineNote online={online} needs="Saving the feed and checking the live site" />
      {status.notes?.length ? (
        <ul className="pr-muted ss-notes">
          {status.notes.map((n) => (
            <li key={n}>{n}</li>
          ))}
        </ul>
      ) : null}
      {status.kind === "custom" && !can.enabled && status.settings.enabled && status.feedPath && (
        <Section title="Live site" description="Checks that the site really serves the feed.">
          <Panel>
            <Field
              action={
                <Button
                  disabled={busy || !online}
                  onPress={() =>
                    void bridge
                      .checkFeedLive(site.id)
                      .then(setLive, (e) => setError(explain(e, "Checking the live site")))
                  }
                >
                  Check live site
                </Button>
              }
            >
              {live ? (
                <Notice kind={live.ok ? "success" : "error"}>
                  {live.url}: {live.detail}
                </Notice>
              ) : (
                <span className="ss-mono">{status.feedPath}</span>
              )}
            </Field>
          </Panel>
        </Section>
      )}
    </>
  );
}
