import { useCallback, useEffect, useState } from "react";
import { errorText, type Account, type Bridge, type MediaTarget, type SiteSummary, type StorageIdentity } from "@pressroom/bridge";
import { StorageForm } from "./StorageForm";
import { SiteAtproto } from "./SiteAtproto";

/** This site on this device: its git identity, and the storage each S3 media target uses. */
export function SiteSettings({ bridge, site, accounts, onChanged, onRemoved }: {
  bridge: Bridge;
  site: SiteSummary;
  accounts: Account[];
  onChanged(): void;
  onRemoved?(siteId: string): void;
}) {
  const [removing, setRemoving] = useState(false);
  const [removeError, setRemoveError] = useState("");
  const [targets, setTargets] = useState<MediaTarget[] | null>(null);
  const [storage, setStorage] = useState<StorageIdentity[]>([]);
  const [adding, setAdding] = useState<string | null>(null);
  const [error, setError] = useState("");

  const load = useCallback(async () => {
    try {
      const [t, s] = await Promise.all([bridge.mediaStatus(site.id), bridge.listStorage()]);
      setTargets(t);
      setStorage(s);
    } catch (e) {
      setError(errorText(e));
    }
  }, [bridge, site.id]);
  useEffect(() => {
    void load();
  }, [load]);

  const bind = async (media: string, id: string) => {
    setError("");
    try {
      await bridge.bindStorage(site.id, media, id);
      await load();
      onChanged();
    } catch (e) {
      setError(errorText(e));
    }
  };

  const account = accounts.find((a) => a.id === site.accountId);
  return (
    <div className="pr-site-settings">
      {error && <p role="alert" className="pr-error">{error}</p>}
      <section className="pr-set-section">
        <h2>Repository</h2>
        <p>Where this site's content lives.</p>
        <div className="pr-module pr-set-card pr-set-facts">
          <span className="pr-path">{site.repoUrl}</span>
          <span>on {site.branch}{site.root ? <>, folder <code>{site.root}</code></> : ", whole repository"}</span>
        </div>
      </section>
      <section className="pr-set-section">
        <h2>Git identity</h2>
        <p>Who signs in for this site's pushes.</p>
        <div className="pr-module pr-set-card">{account ? `${account.label} (${account.host})` : "No sign-in: a public or local repository."}</div>
      </section>
      <section className="pr-set-section">
      <h2>Media</h2>
      <p>Where uploaded images go.</p>
      {targets === null && <p>Loading…</p>}
      {targets?.length === 0 && <div className="pr-module pr-set-card">This site's config names no media folder.</div>}
      <ul className="pr-identity-list">
        {targets?.map((t) => (
          <li key={t.name}>
            <span>
              <strong>{t.name}</strong>{t.default && " (default)"}{" "}
              <span className="pr-muted">
                {t.storage === "repo" ? `repository folder ${t.input}${t.inferred ? ", guessed" : ""}` : `S3 bucket ${t.bucket}${t.endpoint ? ` on ${t.endpoint}` : ""}`}
              </span>
            </span>
            {t.storage === "s3" && (
              <label>
                Storage for {t.name}{" "}
                <select
                  value={t.boundTo ?? ""}
                  onChange={(ev) => {
                    if (ev.target.value === "+") setAdding(t.name);
                    else void bind(t.name, ev.target.value);
                  }}
                >
                  <option value="">Not chosen</option>
                  {storage.map((x) => <option key={x.id} value={x.id}>{x.label}</option>)}
                  <option value="+">Add new…</option>
                </select>
              </label>
            )}
            {adding === t.name && (
              <StorageForm
                bridge={bridge} endpoint={t.endpoint ?? ""}
                onAdded={(x) => { setAdding(null); void bind(t.name, x.id); }}
                onCancel={() => setAdding(null)}
              />
            )}
          </li>
        ))}
      </ul>
      </section>
      <SiteAtproto bridge={bridge} site={site} onChanged={onChanged} />
      <section aria-label="Remove site" className="pr-module pr-set-card pr-set-danger">
        <h3>Remove this site</h3>
        <p className="pr-muted">Forgets the site on this device: its settings and local copy. The repository, its drafts and everything published stay as they are; add the site again to get it back.</p>
        {removeError && <p role="alert" className="pr-error">{removeError}</p>}
        {!removing ? (
          <button type="button" className="pr-danger" onClick={() => setRemoving(true)}>Remove this site…</button>
        ) : (
          <div role="alertdialog" aria-labelledby="pr-remove-site-title" className="pr-dialog">
            <p id="pr-remove-site-title">Remove {site.name} from this device?</p>
            <button type="button" onClick={() => setRemoving(false)}>Cancel</button>
            <button type="button" className="pr-danger" onClick={() => void bridge.removeSite(site.id).then(() => onRemoved?.(site.id), (e) => { setRemoving(false); setRemoveError(errorText(e)); })}>Remove site</button>
          </div>
        )}
      </section>
    </div>
  );
}
