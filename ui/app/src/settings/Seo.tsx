import { useCallback, useEffect, useState, type ReactNode } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { conflictOf, errorText, type Bridge, type SEOChange, type SEOPart, type SEOStatus, type SiteSummary } from "@pressroom/bridge";

const STATE: Record<SEOPart["state"], string> = {
  on: "On",
  app: "On (a file the app wrote)",
  own: "Set up by the site",
  off: "Off",
  none: "Not set up",
  unknown: "Unknown",
};

/** Settings > SEO: sitemap, robots.txt, sharing tags and the fields they read (ADR 0021). */
export function Seo({ bridge, site, onSchemaChanged }: { bridge: Bridge; site: SiteSummary; onSchemaChanged?(): void }) {
  const [st, setSt] = useState<SEOStatus | null>(null);
  const [siteUrl, setSiteUrl] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const [stale, setStale] = useState(false);
  const [saved, setSaved] = useState("");
  const online = useOnline();

  const load = useCallback(async () => {
    setError("");
    setStale(false);
    try {
      const s = await bridge.getSeo(site.id);
      setSt(s);
      setSiteUrl(s.siteUrl);
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, site.id]);
  useEffect(() => {
    void load();
  }, [load]);

  if (!st) return error ? <p role="alert" className="pr-error">{error}</p> : <p>Loading…</p>;

  const apply = async (change: SEOChange, done: string) => {
    setBusy(true);
    setError("");
    setSaved("");
    try {
      setSt(await bridge.saveSeo(site.id, st.key, change));
      setSaved(`${done}. It's live once ${site.branch} is deployed.`);
    } catch (e) {
      setError(explain(e, "Changing the SEO setup"));
      setStale(conflictOf(e)?.kind === "stale");
    } finally {
      setBusy(false);
    }
  };

  const addFields = async (collection: string) => {
    setBusy(true);
    setError("");
    setSaved("");
    try {
      const schema = await bridge.getSchema(site.id);
      const missing = st.fields.find((f) => f.collection === collection)?.missing ?? [];
      const edits = schema.collections.map((c) => ({
        was: c.name,
        collection: c.name === collection ? { ...c, fields: [...c.fields, ...missing] } : c,
      }));
      await bridge.saveCollections(site.id, schema.collections, edits);
      onSchemaChanged?.();
      await load();
      setSaved(`Added ${missing.map((m) => m.label || m.name).join(" and ")} to ${collection}, in pressroom.yml.`);
    } catch (e) {
      setError(explain(e, "Changing the SEO setup"));
    } finally {
      setBusy(false);
    }
  };

  const sitemapOn = st.sitemap.state === "on" || st.sitemap.state === "app";
  const needsUrl = st.generator === "eleventy" && !sitemapOn;
  const part = (title: string, p: SEOPart, action: ReactNode) => (
    <section aria-label={title} className="pr-card">
      <h3>{title}: {STATE[p.state]}</h3>
      <p>{p.how}{p.path && p.state !== "none" && p.state !== "off" ? <> — <code>{p.path}</code></> : null}</p>
      {p.notes?.map((n) => <p key={n} className="pr-muted">{n}</p>)}
      {action}
    </section>
  );

  return (
    <section aria-label="SEO">
      <h2>SEO</h2>
      {error && (
        <div role="alert" className="pr-error">
          <p>{error}</p>
          {stale && <button type="button" onClick={() => void load()}>Reload</button>}
        </div>
      )}
      {saved && <p role="status">{saved}</p>}
      <OfflineNote online={online} needs="Changing the SEO setup" />
      {st.generator === "" && <p>The app doesn't recognise this site's generator, so it can't tell how the site makes these.</p>}

      {part("Sitemap", st.sitemap, st.sitemap.can && (
        <>
          {needsUrl && (
            <label>Site address <input value={siteUrl} onChange={(e) => setSiteUrl(e.target.value)} placeholder="https://example.com/" /></label>
          )}
          <button type="button" disabled={busy || !online} onClick={() => void apply({ sitemap: !sitemapOn, ...(needsUrl ? { siteUrl } : {}) }, sitemapOn ? "The sitemap is off" : "The sitemap is on")}>
            {sitemapOn ? "Turn off the sitemap" : "Turn on the sitemap"}
          </button>
        </>
      ))}

      {part("robots.txt", st.robots, st.robots.can && st.robots.state === "none" && (
        <button type="button" disabled={busy || !online} onClick={() => void apply({ robots: true }, "robots.txt added")}>Add robots.txt</button>
      ))}

      {part("Sharing tags (Open Graph)", st.social, st.social.can && st.social.state !== "on" && st.social.state !== "own" && (
        <button type="button" disabled={busy || !online} onClick={() => void apply({ social: true }, "Sharing tags added")}>Add sharing tags</button>
      ))}

      <section aria-label="SEO fields" className="pr-card">
        <h3>Fields for sharing</h3>
        {st.recommended.length === 0 ? (
          <p className="pr-muted">The app doesn't know which fields this site's tags read.</p>
        ) : (
          <>
            <p>Sharing tags read {st.recommended.map((f) => <code key={f.name}>{f.name}</code>).reduce<ReactNode[]>((a, c, i) => (i ? [...a, " and ", c] : [c]), [])} from each entry.</p>
            {st.fields.length === 0 && <p className="pr-muted">Every collection has them.</p>}
            <ul>
              {st.fields.map((f) => (
                <li key={f.collection}>
                  {f.collection} has no {f.missing.map((m) => m.name).join(" or ")}{" "}
                  <button type="button" disabled={busy || !online} onClick={() => void addFields(f.collection)}>Add to {f.collection}</button>
                </li>
              ))}
            </ul>
          </>
        )}
      </section>
    </section>
  );
}
