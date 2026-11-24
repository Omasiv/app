import { Badge, Card, Field, Notice, Section } from "@pressroom/components";
import { useCallback, useEffect, useState, type ReactNode } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import {
  conflictOf,
  errorText,
  type Bridge,
  type SEOChange,
  type SEOPart,
  type SEOStatus,
  type SiteSummary,
} from "@pressroom/bridge";
import { SkelSettings } from "../loading";

const TONE: Record<SEOPart["state"], "published" | "warn" | "neutral"> = {
  on: "published",
  app: "published",
  own: "published",
  off: "warn",
  none: "warn",
  unknown: "neutral",
};
const STATE: Record<SEOPart["state"], string> = {
  on: "On",
  app: "On",
  own: "Set up by the site",
  off: "Off",
  none: "Missing",
  unknown: "Unknown",
};

/** Settings > SEO: sitemap, robots.txt, sharing tags and the fields they read (ADR 0021). */
export function Seo({
  bridge,
  site,
  onSchemaChanged,
}: {
  bridge: Bridge;
  site: SiteSummary;
  onSchemaChanged?(): void;
}) {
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

  if (!st) return error ? <Notice kind="error">{error}</Notice> : <SkelSettings />;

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
      setSaved(
        `Added ${missing.map((m) => m.label || m.name).join(" and ")} to ${collection}, in pressroom.yml.`,
      );
    } catch (e) {
      setError(explain(e, "Changing the SEO setup"));
    } finally {
      setBusy(false);
    }
  };

  const sitemapOn = st.sitemap.state === "on" || st.sitemap.state === "app";
  const needsUrl = st.generator === "eleventy" && !sitemapOn;
  const part = (title: string, p: SEOPart, action: ReactNode) => (
    <section aria-label={title} className="pr-module">
      <span className="ss-seo-head">
        <b>{title}</b>
        <Badge state={TONE[p.state]}>{STATE[p.state]}</Badge>
      </span>
      <span>
        {p.how}
        {p.path && p.state !== "none" && p.state !== "off" ? (
          <>
            {" "}
            <span className="ss-mono">{p.path}</span>
          </>
        ) : null}
      </span>
      {p.notes?.map((n) => (
        <span key={n} className="ss-fine">
          {n}
        </span>
      ))}
      {action}
    </section>
  );

  return (
    <>
      {error && (
        <Notice
          kind="error"

          actions={
            stale ? (
              <button type="button" onClick={() => void load()}>
                Reload
              </button>
            ) : undefined
          }
        >
          {error}
        </Notice>
      )}
      {saved && <Notice kind="success">{saved}</Notice>}
      <OfflineNote online={online} needs="Changing the SEO setup" />
      {st.generator === "" && (
        <Notice kind="info">
          The app doesn't recognise this site's generator, so it can't tell how the site makes
          these.
        </Notice>
      )}

      <Section
        title="Search and sharing"
        description="Files and tags that help search engines and link previews."
      >
        <div className="ss-seo3">
          {part(
            "Sitemap",
            st.sitemap,
            st.sitemap.can && (
              <>
                {needsUrl && (
                  <label className="ss-field-col ss-wide">
                    Site address
                    <input
                      className="ss-inp m"
                      value={siteUrl}
                      onChange={(e) => setSiteUrl(e.target.value)}
                      placeholder={site.liveUrl || "https://example.com/"}
                    />
                    {!siteUrl && site.liveUrl && (
                      <button
                        type="button"
                        className="ss-self"
                        onClick={() => setSiteUrl(site.liveUrl!)}
                      >
                        Use the live site address
                      </button>
                    )}
                  </label>
                )}
                <button
                  type="button"
                  className="ss-self"
                  disabled={busy || !online}
                  onClick={() =>
                    void apply(
                      { sitemap: !sitemapOn, ...(needsUrl ? { siteUrl } : {}) },
                      sitemapOn ? "The sitemap is off" : "The sitemap is on",
                    )
                  }
                >
                  {sitemapOn ? "Turn off the sitemap" : "Turn on the sitemap"}
                </button>
              </>
            ),
          )}
          {part(
            "robots.txt",
            st.robots,
            st.robots.can && st.robots.state === "none" && (
              <button
                type="button"
                className="ss-self"
                disabled={busy || !online}
                onClick={() => void apply({ robots: true }, "robots.txt added")}
              >
                Add robots.txt
              </button>
            ),
          )}
          {part(
            "Sharing tags (Open Graph)",
            st.social,
            st.social.can && st.social.state !== "on" && st.social.state !== "own" && (
              <button
                type="button"
                className="ss-self"
                disabled={busy || !online}
                onClick={() => void apply({ social: true }, "Sharing tags added")}
              >
                Add sharing tags
              </button>
            ),
          )}
        </div>
      </Section>

      <Section title="SEO fields" description="Collections without the fields sharing tags read.">
        <Card>
          {st.recommended.length === 0 ? (
            <Field>
              <span className="pr-muted">
                The app doesn't know which fields this site's tags read.
              </span>
            </Field>
          ) : (
            <>
              <Field
                help={
                  <>
                    Sharing tags read{" "}
                    {st.recommended
                      .map((f) => <code key={f.name}>{f.name}</code>)
                      .reduce<ReactNode[]>((a, c, i) => (i ? [...a, " and ", c] : [c]), [])}{" "}
                    from each entry.
                  </>
                }
              >
                <b>Fields for sharing</b>
              </Field>
              {st.fields.length === 0 && (
                <Field action={<Badge state="published">Done</Badge>}>
                  <span className="pr-muted">Every collection has them.</span>
                </Field>
              )}
              {st.fields.map((f) => (
                <Field
                  key={f.collection}
                  help={`No ${f.missing.map((m) => m.name).join(" or ")} field`}
                  action={
                    <button
                      type="button"
                      disabled={busy || !online}
                      onClick={() => void addFields(f.collection)}
                    >
                      Add to {f.collection}
                    </button>
                  }
                >
                  <b>{f.collection}</b>
                </Field>
              ))}
            </>
          )}
        </Card>
      </Section>
    </>
  );
}
