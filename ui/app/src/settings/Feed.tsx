import { Badge, Button, Card, Field, Notice, Section } from "@pressroom/components";
import { useCallback, useContext, useEffect, useState, type ReactNode } from "react";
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
  return (
    <div aria-label="The site's own feed" role="group" className="ss-own">
      <p className="pr-muted ss-own-note">
        This site already has a feed, made by <strong>{status.how}</strong>. The app shows it but
        doesn't change it: edit its files to change it.
      </p>
      <Card>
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
          <details className="ss-details">
            <summary>Show {status.previewFile}</summary>
            <pre className="ss-pre">{status.preview}</pre>
          </details>
        )}
      </Card>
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
      <div className="ss-grid2">
        {(can.title || form.title) && (
          <label>
            Title
            <input
              className="ss-inp"
              value={form.title}
              disabled={!can.title}
              onChange={(e) => set({ title: e.target.value })}
              placeholder={site.name}
            />
          </label>
        )}
        {can.limit && (
          <label>
            Items in the feed
            <input
              className="ss-inp"
              type="number"
              min={0}
              max={10000}
              value={form.limit}
              onChange={(e) => set({ limit: Math.max(0, Math.trunc(Number(e.target.value) || 0)) })}
            />
            <span className="ss-fine">
              {status.generator === "jekyll" ? "At least 1" : "0 means all"}
            </span>
          </label>
        )}
        {(can.description || form.description) && (
          <label className="ss-full">
            Description
            <input
              className="ss-inp"
              value={form.description}
              disabled={!can.description}
              onChange={(e) => set({ description: e.target.value })}
            />
          </label>
        )}
        {(can.siteUrl || form.siteUrl) && (
          <label className="ss-full">
            Site address
            <input
              className="ss-inp m"
              value={form.siteUrl}
              disabled={!can.siteUrl}
              onChange={(e) => set({ siteUrl: e.target.value })}
              placeholder={site.liveUrl || "https://example.com"}
            />
            {can.siteUrl && !form.siteUrl && site.liveUrl && (
              <Button onPress={() => set({ siteUrl: site.liveUrl! })}>
                Use the live site address
              </Button>
            )}
          </label>
        )}
        {can.collections && (
          <fieldset className="ss-full ss-checks">
            <legend>Collections in the feed</legend>
            {collections.length === 0 && (
              <span className="pr-muted">This site has no collections yet.</span>
            )}
            {collections.map((c) => {
              const p = picked(c.name);
              return (
                <span key={c.name} className="ss-check">
                  <label>
                    <input
                      type="checkbox"
                      className="ss-cb"
                      checked={!!p}
                      onChange={(e) => toggleCollection(c, e.target.checked)}
                    />{" "}
                    {c.label || c.name}
                  </label>
                  {p && status.generator === "astro" && (
                    <input
                      className="ss-inp m"
                      aria-label={`Entry address for ${c.name}`}
                      value={p.url ?? ""}
                      spellCheck={false}
                      onChange={(e) =>
                        set({
                          collections: form.collections.map((x) =>
                            x.name === c.name ? { ...x, url: e.target.value } : x,
                          ),
                        })
                      }
                    />
                  )}
                </span>
              );
            })}
          </fieldset>
        )}
        {can.fullContent && (
          <label className="ss-full ss-inline">
            <input
              type="checkbox"
              className="ss-cb"
              checked={form.fullContent}
              onChange={(e) => set({ fullContent: e.target.checked })}
            />{" "}
            Full content in each item (otherwise its description or excerpt)
          </label>
        )}
      </div>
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
          <Card>
            <Field>
              <span className="pr-muted">
                {status.how} No feed was found
                {status.generator ? "" : ", and the site's generator wasn't recognised"}.
              </span>
            </Field>
          </Card>
        )}

        {status.kind === "custom" && !can.enabled && <OwnFeed status={status} />}

        {editable && (
          <Card>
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
                  <Badge state={on ? "published" : "warn"}>{on ? "Set up" : "Off"}</Badge>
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
          </Card>
        )}

        {status.kind === "none" && !settingUp && (
          <Card>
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
          </Card>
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
            <Card>
              {can.enabled && (
                <Field
                  action={
                    <input
                      type="checkbox"
                      className="ss-cb"
                      aria-label="Publish a feed"
                      checked={form.enabled}
                      onChange={(e) => set({ enabled: e.target.checked })}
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
                    <button
                      type="button"
                      className="ss-ghost"
                      disabled={!dirty || busy}
                      onClick={() => setForm(structuredClone(status.settings))}
                    >
                      Discard changes
                    </button>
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
            </Card>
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
            <Card>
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
            </Card>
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
          <Card>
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
                <span role="status" className={live.ok ? "ss-live-ok" : "ss-live-bad"}>
                  {live.ok ? "✓" : "✗"} {live.url}: {live.detail}
                </span>
              ) : (
                <span className="ss-mono">{status.feedPath}</span>
              )}
            </Field>
          </Card>
        </Section>
      )}
    </>
  );
}
