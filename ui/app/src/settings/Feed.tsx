import { useCallback, useEffect, useState, type ReactNode } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import {
  conflictOf, errorText,
  type Bridge, type Collection, type FeedSettings, type FeedSource, type FeedStatus, type LiveCheck, type SiteSummary,
} from "@pressroom/bridge";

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
    <div aria-label="The site's own feed" role="group">
      <p>This site already has a feed, made by <strong>{status.how}</strong>. The app shows it but doesn't change it: edit its files to change it.</p>
      <dl className="pr-feed-facts">
        {rows.map(([k, v]) => (
          <div key={k}><dt>{k}</dt><dd>{v}</dd></div>
        ))}
      </dl>
      {rows.length < 3 && <p className="pr-muted">Other settings are in code the app can't read.</p>}
      <p className="pr-muted">Files: {status.files.join(", ")}</p>
      {status.preview && (
        <details>
          <summary>Show {status.previewFile}</summary>
          <pre className="pr-feed-preview">{status.preview}</pre>
        </details>
      )}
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
      setCollections((await bridge.getSchema(site.id).catch(() => ({ collections: [] as Collection[] }))).collections);
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, site.id]);
  useEffect(() => {
    void load();
  }, [load]);

  if (!status || !form) return error ? <p role="alert" className="pr-error">{error}</p> : <p>Loading…</p>;
  const can = status.can;
  const app = status.kind === "app" || status.kind === "none";
  const dirty = JSON.stringify(form) !== JSON.stringify(status.settings);
  const set = (p: Partial<FeedSettings>) => setForm({ ...form, ...p });

  const save = async (next: FeedSettings) => {
    setBusy(true);
    setError("");
    setSaved("");
    try {
      const st = await bridge.saveFeed(site.id, status.settings, next);
      show(st);
      setSaved(next.enabled ? `Saved. The feed changes once ${site.branch} is deployed.` : "The feed is off.");
    } catch (e) {
      setError(explain(e, "Saving the feed"));
      setStale(conflictOf(e)?.kind === "stale");
    } finally {
      setBusy(false);
    }
  };

  const picked = (name: string) => form.collections.find((c) => c.name === name);
  const toggleCollection = (c: Collection, on: boolean) => {
    const rest = form.collections.filter((x) => x.name !== c.name);
    const added: FeedSource = { name: c.name, ...(status.generator === "astro" ? { url: `/${c.name}/{slug}/` } : {}) };
    set({ collections: on ? [...rest, added] : rest });
  };

  const fields = (
    <>
      {(can.title || form.title) && (
        <label>Title <input value={form.title} disabled={!can.title} onChange={(e) => set({ title: e.target.value })} placeholder={site.name} /></label>
      )}
      {(can.description || form.description) && (
        <label>Description <input value={form.description} disabled={!can.description} onChange={(e) => set({ description: e.target.value })} /></label>
      )}
      {(can.siteUrl || form.siteUrl) && (
        <label>Site address <input value={form.siteUrl} disabled={!can.siteUrl} onChange={(e) => set({ siteUrl: e.target.value })} placeholder="https://example.com" /></label>
      )}
      {can.limit && (
        <label>Items in the feed{" "}
          <input type="number" min={0} max={10000} value={form.limit} onChange={(e) => set({ limit: Math.max(0, Math.trunc(Number(e.target.value) || 0)) })} />
          {" "}<span className="pr-muted">{status.generator === "jekyll" ? "(at least 1)" : "(0 = all)"}</span>
        </label>
      )}
      {can.fullContent && (
        <label><input type="checkbox" checked={form.fullContent} onChange={(e) => set({ fullContent: e.target.checked })} /> Full content in each item (otherwise its description or excerpt)</label>
      )}
      {can.collections && (
        <fieldset>
          <legend>Collections in the feed</legend>
          {collections.length === 0 && <p className="pr-muted">This site has no collections yet.</p>}
          {collections.map((c) => {
            const p = picked(c.name);
            return (
              <div key={c.name}>
                <label><input type="checkbox" checked={!!p} onChange={(e) => toggleCollection(c, e.target.checked)} /> {c.label || c.name}</label>
                {p && status.generator === "astro" && (
                  <label>{" "}Entry address{" "}
                    <input aria-label={`Entry address for ${c.name}`} value={p.url ?? ""} spellCheck={false}
                      onChange={(e) => set({ collections: form.collections.map((x) => (x.name === c.name ? { ...x, url: e.target.value } : x)) })} />
                  </label>
                )}
              </div>
            );
          })}
        </fieldset>
      )}
      {status.fixed?.map((f) => <p key={f} className="pr-muted">{f}</p>)}
    </>
  );

  const on = status.settings.enabled;
  return (
    <section aria-label="RSS feed">
      <h2>RSS feed</h2>
      {error && (
        <div role="alert" className="pr-error">
          <p>{error}</p>
          {stale && <button type="button" onClick={() => void load()}>Reload (discards these changes)</button>}
        </div>
      )}
      {saved && <p role="status">{saved}</p>}

      {status.kind === "unknown" && <p>{status.how} No feed was found{status.generator ? "" : ", and the site's generator wasn't recognised"}.</p>}

      {status.kind === "custom" && !can.enabled && <OwnFeed status={status} />}

      {(status.kind === "builtin" || status.kind === "app" || (status.kind === "custom" && can.enabled)) && (
        <>
          <p>
            {on ? "The feed is on" : "The feed is off"}: {status.how}
.
            {on && status.feedPath && <> Readers subscribe at <code>{status.feedPath}</code>.</>}
          </p>
          <form onSubmit={(e) => { e.preventDefault(); void save(form); }}>
            {can.enabled && (
              <label><input type="checkbox" checked={form.enabled} onChange={(e) => set({ enabled: e.target.checked })} /> Publish a feed</label>
            )}
            {(form.enabled || status.kind === "builtin") && fields}
            <p className="pr-row">
              <button type="button" disabled={!dirty || busy} onClick={() => setForm(structuredClone(status.settings))}>Discard changes</button>
              <button type="submit" className="pr-primary" disabled={!dirty || busy || !online}>{busy ? "Saving…" : "Save feed"}</button>
            </p>
          </form>
        </>
      )}

      {status.kind === "none" && !settingUp && (
        <>
          <p>This site has no RSS feed. {status.how}.</p>
          <button type="button" onClick={() => { setSettingUp(true); set({ enabled: true, title: form.title || site.name }); }}>Set up a feed</button>
        </>
      )}
      {status.kind === "none" && settingUp && (
        <form onSubmit={(e) => { e.preventDefault(); void save(form); }} aria-label="Set up a feed">
          {fields}
          <p className="pr-row">
            <button type="button" disabled={busy} onClick={() => show(status)}>Cancel</button>
            <button type="submit" className="pr-primary" disabled={busy || !online}>{busy ? "Saving…" : "Add the feed"}</button>
          </p>
        </form>
      )}

      <OfflineNote online={online} needs="Saving the feed and checking the live site" />
      {status.notes?.length ? <ul className="pr-muted">{status.notes.map((n) => <li key={n}>{n}</li>)}</ul> : null}
      {app && status.kind === "app" && <p className="pr-muted">Files: {status.files.join(", ")}</p>}

      {on && status.feedPath && (
        <p>
          <button type="button" disabled={busy || !online} onClick={() => void bridge.checkFeedLive(site.id).then(setLive, (e) => setError(explain(e, "Checking the live site")))}>Check live site</button>
          {live && <span role="status"> {live.ok ? "✓" : "✗"} {live.url}: {live.detail}</span>}
        </p>
      )}
    </section>
  );
}
