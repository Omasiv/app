import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { Card, Note, Row, Sec } from "./ss";
import { errorText, type Bridge, type DeployHostInfo, type DeployHostProject, type SiteSummary } from "@pressroom/bridge";

/** Settings > Site > Deploy host: the hosting provider's own status and build logs (ADR 0052). */
export function DeployHost({ bridge, site }: { bridge: Bridge; site: SiteSummary }) {
  const [info, setInfo] = useState<DeployHostInfo | null>(null);
  const [hostId, setHostId] = useState("");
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

  const host = info?.hosts.find((h) => h.id === (info.link?.host ?? hostId)) ?? info?.hosts[0];
  useEffect(() => {
    if (!host?.hasToken || info?.link) { setProjects(null); return; }
    bridge.listDeployHostProjects(host.id).then(setProjects, (e) => setError(errorText(e)));
  }, [bridge, host?.id, host?.hasToken, info?.link]);

  const run = async (what: string, fn: () => Promise<unknown>) => {
    setBusy(true);
    setError("");
    try { await fn(); await load(); } catch (e) { setError(explain(e, what)); } finally { setBusy(false); }
  };
  if (!info || !host) return error ? <Note tone="r" role="alert">{error}</Note> : null;
  const chosen = projects?.find((p) => `${p.kind}/${p.accountId}/${p.project}` === pick);
  const kindLabel = (p: DeployHostProject) => (p.kind === "worker" ? " (Worker)" : "");
  const linkedHost = info.hosts.find((h) => h.id === info.link?.host);
  return (
    <Sec title="Deploy host" desc={`Connect a hosting provider to see its builds and logs here, even when a build wasn't started from GitHub or GitLab. The token only reads, and stays in this device's keychain.`}>
      {error && <Note tone="r" role="alert">{error}</Note>}
      <OfflineNote online={online} needs="Connecting a deploy host" />
      <Card>
        {info.link ? (
          <Row sub={<>{linkedHost?.name ?? info.link.host}{info.link.kind ? ` ${info.link.kind}` : ""}{info.link.accountName ? `, ${info.link.accountName}` : ""}{info.link.domain ? ` · ${info.link.domain}` : ""}</>}
            action={<button type="button" className="ss-self" disabled={busy} onClick={() => void run("Unlinking", () => bridge.unlinkDeployHost(site.id))}>Unlink</button>}>
            <b>{info.link.project}</b>
          </Row>
        ) : (
          <>
            {info.hosts.length > 1 && (
              <div className="ss-rw dc-address">
                <label htmlFor="dh-host">Host</label>
                <span className="dc-field">
                  <select id="dh-host" className="ss-inp m" value={host.id} onChange={(e) => { setHostId(e.target.value); setPick(""); setError(""); }}>
                    {info.hosts.map((h) => <option key={h.id} value={h.id}>{h.name}</option>)}
                  </select>
                </span>
              </div>
            )}
            {!host.hasToken ? (
              <>
                <div className="ss-rw dc-address">
                  <label htmlFor="dh-token">{host.name} API token</label>
                  <span className="dc-field">
                    <input id="dh-token" type="password" autoComplete="off" className="ss-inp m" value={token} onChange={(e) => setToken(e.target.value)} />
                  </span>
                  {host.tokenHelp && <small>{host.tokenHelp}</small>}
                </div>
                <div className="ss-rw dc-address">
                  {host.accountLabel && <label htmlFor="dh-account">{host.accountLabel}</label>}
                  <span className="dc-field">
                    {host.accountLabel && <input id="dh-account" className="ss-inp m" value={account} placeholder="optional" onChange={(e) => setAccount(e.target.value)} />}
                    <button type="button" className="ss-self" disabled={busy || !online || !token.trim()} onClick={() => void run("Saving the token", async () => { await bridge.saveDeployHostToken(host.id, token, account); setToken(""); setAccount(""); })}>Connect</button>
                  </span>
                  {host.accountHelp && <small>{host.accountHelp}</small>}
                </div>
              </>
            ) : (
              <>
                <div className="ss-rw dc-address">
                  <label htmlFor="dh-project">Project</label>
                  <span className="dc-field">
                    <select id="dh-project" className="ss-inp m" value={pick} onChange={(e) => setPick(e.target.value)}>
                      <option value="">{projects ? "Choose a project" : "Loading…"}</option>
                      {projects?.map((p) => <option key={`${p.kind}/${p.accountId}/${p.project}`} value={`${p.kind}/${p.accountId}/${p.project}`}>{p.accountName} / {p.project}{kindLabel(p)}</option>)}
                    </select>
                    <button type="button" className="ss-self" disabled={busy || !chosen}
                      onClick={() => chosen && void run("Linking", () => bridge.linkDeployHost(site.id, { host: host.id, accountId: chosen.accountId, accountName: chosen.accountName, project: chosen.project, kind: chosen.kind, ...(chosen.tag ? { tag: chosen.tag } : {}), domain: chosen.domain }))}>Link</button>
                  </span>
                </div>
                <Row sub="The token stays on this device." action={<button type="button" className="ss-self" disabled={busy} onClick={() => void run("Removing the token", () => bridge.saveDeployHostToken(host.id, ""))}>Remove token</button>}>
                  <b>Connected to {host.name}</b>
                </Row>
              </>
            )}
          </>
        )}
      </Card>
    </Sec>
  );
}
