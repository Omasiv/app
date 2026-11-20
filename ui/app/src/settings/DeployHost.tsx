import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { Card, Note, Row, Sec } from "./ss";
import { errorText, type Bridge, type DeployHostInfo, type DeployHostProject, type SiteSummary } from "@pressroom/bridge";

/** Settings > Site > Deploy host: the hosting provider's own status and build logs (Cloudflare Pages; ADR 0052). */
export function DeployHost({ bridge, site }: { bridge: Bridge; site: SiteSummary }) {
  const [info, setInfo] = useState<DeployHostInfo | null>(null);
  const [projects, setProjects] = useState<DeployHostProject[] | null>(null);
  const [token, setToken] = useState("");
  const [account, setAccount] = useState("");
  const [pick, setPick] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  const online = useOnline();
  const load = useCallback(async () => {
    try { setInfo(await bridge.getDeployHost(site.id)); } catch (e) { setError(errorText(e)); }
  }, [bridge, site.id]);
  useEffect(() => { void load(); }, [load]);
  useEffect(() => {
    if (!info?.hasToken || info.link) { setProjects(null); return; }
    bridge.listDeployHostProjects().then(setProjects, (e) => setError(errorText(e)));
  }, [bridge, info?.hasToken, info?.link]);

  const run = async (what: string, fn: () => Promise<unknown>) => {
    setBusy(true);
    setError("");
    try { await fn(); await load(); } catch (e) { setError(explain(e, what)); } finally { setBusy(false); }
  };
  if (!info) return error ? <Note tone="r" role="alert">{error}</Note> : null;
  const chosen = projects?.find((p) => `${p.kind}/${p.accountId}/${p.project}` === pick);
  return (
    <Sec title="Deploy host" desc="Connect Cloudflare (Pages, or a Worker built with Workers Builds) to see its builds and logs here, even when a build wasn't started from GitHub or GitLab. The token needs Pages: Read, and for Workers also Workers Scripts: Read and Workers Builds Configuration: Read. It stays in this device's keychain.">
      {error && <Note tone="r" role="alert">{error}</Note>}
      <OfflineNote online={online} needs="Connecting a deploy host" />
      <Card>
        {info.link ? (
          <Row sub={<>{info.link.kind === "worker" ? "Cloudflare Worker" : "Cloudflare Pages"}{info.link.accountName ? `, ${info.link.accountName}` : ""}{info.link.domain ? ` · ${info.link.domain}` : ""}</>}
            action={<button type="button" className="ss-self" disabled={busy} onClick={() => void run("Unlinking", () => bridge.unlinkDeployHost(site.id))}>Unlink</button>}>
            <b>{info.link.project}</b>
          </Row>
        ) : !info.hasToken ? (
          <>
          <div className="ss-rw dc-address">
            <label htmlFor="dh-token">Cloudflare API token</label>
            <span className="dc-field">
              <input id="dh-token" type="password" autoComplete="off" className="ss-inp m" value={token} onChange={(e) => setToken(e.target.value)} />
            </span>
          </div>
          <div className="ss-rw dc-address">
            <label htmlFor="dh-account">Account ID</label>
            <span className="dc-field">
              <input id="dh-account" className="ss-inp m" value={account} placeholder="optional" onChange={(e) => setAccount(e.target.value)} />
              <button type="button" className="ss-self" disabled={busy || !online || !token.trim()} onClick={() => void run("Saving the token", async () => { await bridge.saveDeployHostToken(token, account); setToken(""); setAccount(""); })}>Connect</button>
            </span>
            <small>A token with only Pages: Read can't list accounts. Paste the account ID (the first part of your dashboard URL, dash.cloudflare.com/&lt;id&gt;).</small>
          </div>
          </>
        ) : (
          <>
            <div className="ss-rw dc-address">
              <label htmlFor="dh-project">Pages project</label>
              <span className="dc-field">
                <select id="dh-project" className="ss-inp m" value={pick} onChange={(e) => setPick(e.target.value)}>
                  <option value="">{projects ? "Choose a project" : "Loading…"}</option>
                  {projects?.map((p) => <option key={`${p.kind}/${p.accountId}/${p.project}`} value={`${p.kind}/${p.accountId}/${p.project}`}>{p.accountName} / {p.project}{p.kind === "worker" ? " (Worker)" : ""}</option>)}
                </select>
                <button type="button" className="ss-self" disabled={busy || !chosen}
                  onClick={() => chosen && void run("Linking", () => bridge.linkDeployHost(site.id, { host: "cloudflare-pages", accountId: chosen.accountId, accountName: chosen.accountName, project: chosen.project, kind: chosen.kind, ...(chosen.tag ? { tag: chosen.tag } : {}), domain: chosen.domain }))}>Link</button>
              </span>
            </div>
            <Row sub="The token stays on this device." action={<button type="button" className="ss-self" disabled={busy} onClick={() => void run("Removing the token", () => bridge.saveDeployHostToken(""))}>Remove token</button>}>
              <b>Connected to Cloudflare</b>
            </Row>
          </>
        )}
      </Card>
    </Sec>
  );
}
