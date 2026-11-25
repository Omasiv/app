import {
  Button,
  Panel,
  Field,
  Notice,
  Section,
  StatusBadge,
  Switch,
  TextField,
} from "@pressroom/components";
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

  // Adds the missing sharing fields to one collection, or to every collection that lacks them.
  const addFields = async (only?: string) => {
    setBusy(true);
    setError("");
    setSaved("");
    try {
      const schema = await bridge.getSchema(site.id);
      const todo = st.fields.filter((f) => !only || f.collection === only);
      const edits = schema.collections.map((c) => {
        const missing = todo.find((f) => f.collection === c.name)?.missing ?? [];
        return {
          was: c.name,
          collection: missing.length ? { ...c, fields: [...c.fields, ...missing] } : c,
        };
      });
      await bridge.saveCollections(site.id, schema.collections, edits);
      onSchemaChanged?.();
      await load();
      setSaved(
        only
          ? `Added the fields to ${only}, in pressroom.yml.`
          : `Added the fields to ${todo.length} collections, in pressroom.yml.`,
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
    <Field
      help={
        <>
          {p.how}
          {p.path && p.state !== "none" && p.state !== "off" ? (
            <>
              {" "}
              <span className="ss-mono">{p.path}</span>
            </>
          ) : null}
          {p.notes?.map((n) => (
            <span key={n} className="ss-fine" style={{ display: "block" }}>
              {n}
            </span>
          ))}
        </>
      }
      action={action || undefined}
    >
      <span className="pr-name-line">
        <b>{title}</b>
        <StatusBadge state={TONE[p.state]}>{STATE[p.state]}</StatusBadge>
      </span>
    </Field>
  );

  return (
    <>
      {error && (
        <Notice
          kind="error"

          actions={stale ? <Button onPress={() => void load()}>Reload</Button> : undefined}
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
        <Panel>
          {part(
            "Sitemap",
            st.sitemap,
            st.sitemap.can && (
              <Switch
                label="Sitemap"
                hideLabel
                checked={sitemapOn}
                disabled={busy || !online || (needsUrl && !sitemapOn && !siteUrl)}
                onChange={() =>
                  void apply(
                    { sitemap: !sitemapOn, ...(needsUrl ? { siteUrl } : {}) },
                    sitemapOn ? "The sitemap is off" : "The sitemap is on",
                  )
                }
              />
            ),
          )}
          {st.sitemap.can && needsUrl && (
            <Field
              label="Site address"
              help="Eleventy needs the full address to write a sitemap."
              action={
                !siteUrl && site.liveUrl ? (
                  <Button onPress={() => setSiteUrl(site.liveUrl!)}>Use the live address</Button>
                ) : undefined
              }
            >
              <TextField
                label="Site address"
                hideLabel
                value={siteUrl}
                placeholder={site.liveUrl || "https://example.com/"}
                onChange={setSiteUrl}
              />
            </Field>
          )}
          {part(
            "robots.txt",
            st.robots,
            st.robots.can && st.robots.state === "none" && (
              <Button
                disabled={busy || !online}
                onPress={() => void apply({ robots: true }, "robots.txt added")}
              >
                Add robots.txt
              </Button>
            ),
          )}
          {part(
            "Sharing tags (Open Graph)",
            st.social,
            st.social.can && st.social.state !== "on" && st.social.state !== "own" && (
              <Button
                disabled={busy || !online}
                onPress={() => void apply({ social: true }, "Sharing tags added")}
              >
                Add sharing tags
              </Button>
            ),
          )}
        </Panel>
      </Section>

      <Section title="SEO fields" description="Collections without the fields sharing tags read.">
        <Panel>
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
                action={
                  st.fields.length > 1 ? (
                    <Button
                      variant="primary"
                      disabled={busy || !online}
                      onPress={() => void addFields()}
                    >
                      {`Add to all ${st.fields.length}`}
                    </Button>
                  ) : undefined
                }
              >
                <b>Fields for sharing</b>
              </Field>
              {st.fields.length === 0 && (
                <Field action={<StatusBadge state="published">Done</StatusBadge>}>
                  <span className="pr-muted">Every collection has them.</span>
                </Field>
              )}
              {st.fields.map((f) => (
                <Field
                  key={f.collection}
                  help={`Missing ${f.missing.map((m) => m.name).join(" and ")}`}
                  action={
                    <Button
                      size="small"
                      aria-label={`Add the fields to ${f.collection}`}
                      disabled={busy || !online}
                      onPress={() => void addFields(f.collection)}
                    >
                      Add
                    </Button>
                  }
                >
                  <b>{f.collection}</b>
                </Field>
              ))}
            </>
          )}
        </Panel>
      </Section>
    </>
  );
}
