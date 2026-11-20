import { useCallback, useEffect, useState } from "react";
import { DeployHost } from "./DeployHost";
import { DeployCheck } from "./DeployCheck";
import { errorText, type Account, type Bridge, type MediaTarget, type SiteSummary, type StorageIdentity } from "@pressroom/bridge";
import { StorageForm } from "./StorageForm";
import { SiteAtproto } from "./SiteAtproto";
import { Card, Chip, Note, Row, Sec } from "./ss";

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
    <>
      {error && <Note tone="r" role="alert">{error}</Note>}
      <Sec title="Repository" desc="Where this site lives. Set when the site was added.">
        <Card>
          <Row k="Repository" action={<Chip>Read only</Chip>}><span className="ss-mono">{site.repoUrl}</span></Row>
          <Row k="Branch"><span className="ss-mono">{site.branch}</span></Row>
          <Row k="Folder">{site.root ? <code>{site.root}</code> : "Whole repository"}</Row>
        </Card>
      </Sec>
      <Sec title="Git identity" desc="The account used to sync and publish this site.">
        <Card>
          {account
            ? <Row sub={`${account.host}${account.username ? ` · ${account.username}` : ""}`}><b>{account.label}</b></Row>
            : <Row><span className="pr-muted">No sign-in: a public or local repository.</span></Row>}
        </Card>
      </Sec>
      <DeployHost bridge={bridge} site={site} />
      <DeployCheck bridge={bridge} site={site} onChanged={onChanged} />
      <Sec title="Media" desc="Where images and uploads go, from the site's config.">
        <Card>
          {targets === null && <Row><span className="pr-muted">Loading…</span></Row>}
          {targets?.length === 0 && <Row><span className="pr-muted">This site's config names no media folder.</span></Row>}
          {targets?.map((t) => (
            <div key={t.name}>
              <Row
                sub={t.storage === "repo" ? <>Repository folder <span className="ss-mono">{t.input}</span></> : <>S3 bucket <span className="ss-mono">{t.bucket}</span>{t.endpoint && <> on <span className="ss-mono">{t.endpoint}</span></>}</>}
                action={t.storage === "s3" && (
                  <label className="ss-field-col">
                    Storage for {t.name}
                    <select className="ss-inp" value={t.boundTo ?? ""} onChange={(ev) => { if (ev.target.value === "+") setAdding(t.name); else void bind(t.name, ev.target.value); }}>
                      <option value="">Not chosen</option>
                      {storage.map((x) => <option key={x.id} value={x.id}>{x.label}</option>)}
                      <option value="+">Add new…</option>
                    </select>
                  </label>
                )}
              >
                <b>{t.name}</b> {t.default && <Chip tone="b">Default</Chip>} {t.storage === "repo" && t.inferred && <Chip tone="a">Guessed</Chip>}
              </Row>
              {adding === t.name && (
                <div className="ss-inline-form">
                  <StorageForm bridge={bridge} endpoint={t.endpoint ?? ""} onAdded={(x) => { setAdding(null); void bind(t.name, x.id); }} onCancel={() => setAdding(null)} />
                </div>
              )}
            </div>
          ))}
        </Card>
      </Sec>
      <SiteAtproto bridge={bridge} site={site} onChanged={onChanged} />
      <Sec title="Remove this site" desc="Forget it on this device.">
        <Card danger>
          <Row action={<button type="button" className="ss-btn-red" onClick={() => setRemoving(true)}>Remove this site…</button>}>
            Removes this site's settings and local copy from this device. The repository, its drafts and everything published stay on the host; add the site again to get it back.
          </Row>
        </Card>
        {removeError && <Note tone="r" role="alert">{removeError}</Note>}
      </Sec>
      {removing && (
        <div role="alertdialog" aria-labelledby="pr-remove-site-title" className="pr-dialog">
          <p id="pr-remove-site-title">Remove {site.name} from this device?</p>
          <button type="button" onClick={() => setRemoving(false)}>Cancel</button>
          <button type="button" className="pr-danger" onClick={() => void bridge.removeSite(site.id).then(() => onRemoved?.(site.id), (e) => { setRemoving(false); setRemoveError(errorText(e)); })}>Remove site</button>
        </div>
      )}
    </>
  );
}
