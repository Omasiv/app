import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import {
  errorText,
  type AtprotoCollection,
  type AtprotoIdentity,
  type AtprotoSiteStatus,
  type Bridge,
  type LiveCheck,
  type SiteSummary,
} from "@pressroom/bridge";

/** Settings > This site > Atproto: turn publishing to Standard.site on, change it, or off. */
export function SiteAtproto({ bridge, site, onChanged }: { bridge: Bridge; site: SiteSummary; onChanged(): void }) {
  const [status, setStatus] = useState<AtprotoSiteStatus | null>(null);
  const [identities, setIdentities] = useState<AtprotoIdentity[]>([]);
  const [identityId, setIdentityId] = useState("");
  const [url, setUrl] = useState("");
  const [name, setName] = useState(site.name);
  const [description, setDescription] = useState("");
  const [collections, setCollections] = useState<Record<string, AtprotoCollection>>({});
  const [live, setLive] = useState<LiveCheck | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const online = useOnline();

  const show = useCallback((st: AtprotoSiteStatus) => {
    setStatus(st);
    const a = st.settings ?? st.suggestion;
    setUrl(a.url);
    setCollections(a.collections);
    if (st.name) setName(st.name);
    setDescription(st.description ?? "");
  }, []);
  useEffect(() => {
    void Promise.all([bridge.atprotoStatus(site.id), bridge.listAtproto()]).then(([st, ids]) => {
      show(st);
      setIdentities(ids);
      setIdentityId((cur) => cur || ids[0]?.id || "");
    }, (e) => setError(errorText(e)));
  }, [bridge, site.id, show]);

  const run = async (fn: () => Promise<void>) => {
    setBusy(true);
    setError("");
    try {
      await fn();
    } catch (e) {
      setError(explain(e, "Changing the atproto settings"));
    } finally {
      setBusy(false);
    }
  };
  const input = () => ({ identityId, url, name, description, collections });
  const on = status?.settings;

  if (!status) return <section aria-label="Atproto"><h2>Atproto</h2>{error ? <p role="alert" className="pr-error">{error}</p> : <p>Loading…</p>}</section>;
  return (
    <section aria-label="Atproto">
      <h2>Atproto</h2>
      {error && <p role="alert" className="pr-error">{error}</p>}
      <OfflineNote online={online} needs="Changing the atproto settings" />
      {status.error && (
        <div className="pr-warning">
          <p>This site's atproto settings are invalid, so nothing is published to atproto: {status.error}</p>
          <button type="button" disabled={busy || !online} onClick={() => void run(async () => { await bridge.disableAtproto(site.id); show(await bridge.atprotoStatus(site.id)); onChanged(); })}>Remove the atproto settings</button>
        </div>
      )}
      {on ? (
        <p>
          Publishing to Standard.site as {status.handle ? <strong>@{status.handle}</strong> : <code>{on.did}</code>}.
          {!status.identityId && " Sign in as this account in Settings > Atproto to publish from this device."}
        </p>
      ) : identities.length === 0 ? (
        <p>Sign in with an atproto account in Settings &gt; Atproto first.</p>
      ) : (
        <p>Publish this site's entries as Standard.site documents, so they can be found and followed across atproto apps.</p>
      )}
      {(on || identities.length > 0) && (
        <form onSubmit={(ev) => { ev.preventDefault(); void run(async () => { show(on ? await bridge.updateAtproto(site.id, input()) : await bridge.enableAtproto(site.id, input())); onChanged(); }); }}>
          {!on && (
            <label>Account{" "}
              <select value={identityId} onChange={(ev) => setIdentityId(ev.target.value)}>
                {identities.map((x) => <option key={x.id} value={x.id}>@{x.handle}</option>)}
              </select>
            </label>
          )}
          <label>Site address <input value={url} onChange={(ev) => setUrl(ev.target.value)} placeholder="https://example.com" /></label>
          <label>Name <input value={name} onChange={(ev) => setName(ev.target.value)} /></label>
          <label>Description <input value={description} onChange={(ev) => setDescription(ev.target.value)} /></label>
          <fieldset>
            <legend>Collections</legend>
            {Object.entries(collections).map(([c, v]) => (
              <div key={c}>
                <strong>{c}</strong>{" "}
                <label>Publish{" "}
                  <select value={v.publish} onChange={(ev) => setCollections({ ...collections, [c]: { ...v, publish: ev.target.value as AtprotoCollection["publish"] } })}>
                    <option value="all">every published entry</option>
                    <option value="explicit">only entries that opt in</option>
                  </select>
                </label>{" "}
                <label>Address on the site <input aria-label={`Address for ${c}`} value={v.url} onChange={(ev) => setCollections({ ...collections, [c]: { ...v, url: ev.target.value } })} /></label>
              </div>
            ))}
          </fieldset>
          <button type="submit" className="pr-primary" disabled={busy || !online || (!on && !identityId)}>{on ? "Save atproto settings" : "Turn on atproto"}</button>
        </form>
      )}
      {on && (
        <>
          <h3>Link your site to the publication</h3>
          <p>
            The app commits <code>{on.wellKnown}</code>, which your site serves as <code>/.well-known/site.standard.publication</code>.
            Each entry page should also carry this tag in its <code>&lt;head&gt;</code>, using the entry's <code>{on.key}.uri</code> frontmatter value:
          </p>
          <pre>{`<link rel="site.standard.document" href="{{ .Params.${on.key}.uri }}">`}</pre>
          <button type="button" disabled={busy || !online} onClick={() => void run(async () => setLive(await bridge.checkAtprotoLive(site.id)))}>Check live site</button>
          {live && <p role="status">{live.ok ? "✓ " : "✗ "}{live.url}: {live.detail}</p>}
          <p>
            <button type="button" disabled={busy || !online} onClick={() => {
              if (!window.confirm("Stop publishing this site to atproto? The publication record is deleted; documents already published stay.")) return;
              void run(async () => { await bridge.disableAtproto(site.id); show(await bridge.atprotoStatus(site.id)); setLive(null); onChanged(); });
            }}>Turn off atproto</button>
          </p>
        </>
      )}
    </section>
  );
}
