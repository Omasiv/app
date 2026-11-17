import { useCallback, useEffect, useState } from "react";
import { errorText, type Account, type Bridge, type MediaTarget, type SiteSummary, type StorageIdentity } from "@pressroom/bridge";
import { StorageForm } from "./StorageForm";
import { SiteAtproto } from "./SiteAtproto";

/** This site on this device: its git identity, and the storage each S3 media target uses. */
export function SiteSettings({ bridge, site, accounts, onChanged }: {
  bridge: Bridge;
  site: SiteSummary;
  accounts: Account[];
  onChanged(): void;
}) {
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
    <div>
      {error && <p role="alert" className="pr-error">{error}</p>}
      <h2>Repository</h2>
      <p>{site.repoUrl} on {site.branch}{site.root ? <>, folder <code>{site.root}</code></> : ", whole repository"}</p>
      <h2>Git identity</h2>
      <p>{account ? `${account.label} (${account.host})` : "No sign-in: a public or local repository."}</p>
      <h2>Media</h2>
      {targets === null && <p>Loading…</p>}
      {targets?.length === 0 && <p>This site's config names no media folder.</p>}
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
      <SiteAtproto bridge={bridge} site={site} onChanged={onChanged} />
    </div>
  );
}
