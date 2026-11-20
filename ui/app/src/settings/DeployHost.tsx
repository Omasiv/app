import { useCallback, useEffect, useState } from "react";
import { explain, OfflineNote, useOnline } from "../sync";
import { Card, Chip, Note, Row, Sec } from "./ss";
import { errorText, type Bridge, type DeployHostInfo, type DeployHostProject, type SiteSummary } from "@pressroom/bridge";

function useInfo(bridge: Bridge, siteId: string) {
  const [info, setInfo] = useState<DeployHostInfo | null>(null);
  const [error, setError] = useState("");
  const load = useCallback(async () => {
    try { setInfo(await bridge.getDeployHost(siteId)); } catch (e) { setError(errorText(e)); }
  }, [bridge, siteId]);
  useEffect(() => { void load(); }, [load]);
  return { info, error, setError, load };
}

/**
 * Settings > Deploy hosts (account-wide): connect a hosting provider with a read-only token, kept in this device's
 * keychain. Which project a site deploys to is chosen in that site's Settings > Deploy (ADR 0052).
 */
export function DeployHostAccounts({ bridge }: { bridge: Bridge }) {
  const { info, error, setError, load } = useInfo(bridge, "");
  const [token, setToken] = useState<Record<string, string>>({});
  const [account, setAccount] = useState<Record<string, string>>({});
  const [busy, setBusy] = useState("");
  const online = useOnline();
  const run = async (host: string, what: string, fn: () => Promise<unknown>) => {
    setBusy(host);
    setError("");
    try { await fn(); await load(); } catch (e) { setError(explain(e, what)); } finally { setBusy(""); }
  };
  if (!info) return error ? <Note tone="r" role="alert">{error}</Note> : null;
  return (
    <>
      {error && <Note tone="r" role="alert">{error}</Note>}
      <OfflineNote online={online} needs="Connecting a deploy host" />
      {info.hosts.map((h) => (
        <Card key={h.id}>
          {h.hasToken ? (
            <Row sub="The token only reads build status and logs, and stays on this device." action={<button type="button" className="ss-self" disabled={busy === h.id} onClick={() => void run(h.id, "Removing the token", () => bridge.saveDeployHostToken(h.id, ""))}>Remove token</button>}>
              <b>{h.name}</b> <Chip tone="g">Connected</Chip>
            </Row>
          ) : (
            <>
              <Row sub="Not connected."><b>{h.name}</b></Row>
              <div className="ss-rw dc-address">
                <label htmlFor={`dh-token-${h.id}`}>{h.name} API token</label>
                <span className="dc-field">
                  <input id={`dh-token-${h.id}`} type="password" autoComplete="off" className="ss-inp m" value={token[h.id] ?? ""} onChange={(e) => setToken({ ...token, [h.id]: e.target.value })} />
                </span>
                {h.tokenHelp && <small>{h.tokenHelp}</small>}
              </div>
              <div className="ss-rw dc-address">
                {h.accountLabel && <label htmlFor={`dh-account-${h.id}`}>{h.accountLabel}</label>}
                <span className="dc-field">
                  {h.accountLabel && <input id={`dh-account-${h.id}`} className="ss-inp m" value={account[h.id] ?? ""} placeholder="optional" onChange={(e) => setAccount({ ...account, [h.id]: e.target.value })} />}
                  <button type="button" className="ss-self" disabled={busy === h.id || !online || !(token[h.id] ?? "").trim()}
                    onClick={() => void run(h.id, "Saving the token", async () => { await bridge.saveDeployHostToken(h.id, token[h.id] ?? "", account[h.id] ?? ""); setToken({ ...token, [h.id]: "" }); setAccount({ ...account, [h.id]: "" }); })}>Connect</button>
                </span>
                {h.accountHelp && <small>{h.accountHelp}</small>}
              </div>
            </>
          )}
        </Card>
      ))}
    </>
  );
}

/** Settings > Deploy (per site): the hosting project this site deploys to, on this device. */
export function DeployHost({ bridge, site, onOpenAccounts }: { bridge: Bridge; site: SiteSummary; onOpenAccounts(): void }) {
  const { info, error, setError, load } = useInfo(bridge, site.id);
  const [hostId, setHostId] = useState("");
  const [projects, setProjects] = useState<DeployHostProject[] | null>(null);
  const [pick, setPick] = useState("");
  const [busy, setBusy] = useState(false);
  const online = useOnline();

  const connected = info?.hosts.filter((h) => h.hasToken) ?? [];
  const host = connected.find((h) => h.id === hostId) ?? connected[0];
  useEffect(() => {
    if (!host || info?.link) { setProjects(null); return; }
    bridge.listDeployHostProjects(host.id).then(setProjects, (e) => setError(errorText(e)));
  }, [bridge, host?.id, info?.link, setError]);

  const run = async (what: string, fn: () => Promise<unknown>) => {
    setBusy(true);
    setError("");
    try { await fn(); await load(); } catch (e) { setError(explain(e, what)); } finally { setBusy(false); }
  };
  if (!info) return error ? <Note tone="r" role="alert">{error}</Note> : null;
  const chosen = projects?.find((p) => `${p.kind}/${p.accountId}/${p.project}` === pick);
  const linkedHost = info.hosts.find((h) => h.id === info.link?.host);
  return (
    <Sec title="Hosting project" desc="The project this site deploys to, so the app can show its builds and logs, even for builds not started from the app. Chosen on this device.">
      {error && <Note tone="r" role="alert">{error}</Note>}
      <OfflineNote online={online} needs="Linking a hosting project" />
      <Card>
        {info.link ? (
          <Row sub={<>{linkedHost?.name ?? info.link.host}{info.link.kind ? ` ${info.link.kind}` : ""}{info.link.accountName ? `, ${info.link.accountName}` : ""}{info.link.domain ? ` · ${info.link.domain}` : ""}</>}
            action={<button type="button" className="ss-self" disabled={busy} onClick={() => void run("Unlinking", () => bridge.unlinkDeployHost(site.id))}>Unlink</button>}>
            <b>{info.link.project}</b>
          </Row>
        ) : !host ? (
          <Row sub="Connect a hosting provider first; its token is shared by all your sites." action={<button type="button" className="ss-self" onClick={onOpenAccounts}>Connect a host</button>}>
            No hosting provider is connected.
          </Row>
        ) : (
          <>
            {connected.length > 1 && (
              <div className="ss-rw dc-address">
                <label htmlFor="dh-host">Host</label>
                <span className="dc-field">
                  <select id="dh-host" className="ss-inp m" value={host.id} onChange={(e) => { setHostId(e.target.value); setPick(""); setError(""); }}>
                    {connected.map((h) => <option key={h.id} value={h.id}>{h.name}</option>)}
                  </select>
                </span>
              </div>
            )}
            <div className="ss-rw dc-address">
              <label htmlFor="dh-project">Project</label>
              <span className="dc-field">
                <select id="dh-project" className="ss-inp m" value={pick} onChange={(e) => setPick(e.target.value)}>
                  <option value="">{projects ? "Choose a project" : "Loading…"}</option>
                  {projects?.map((p) => <option key={`${p.kind}/${p.accountId}/${p.project}`} value={`${p.kind}/${p.accountId}/${p.project}`}>{p.accountName} / {p.project}{p.kind === "worker" ? " (Worker)" : ""}</option>)}
                </select>
                <button type="button" className="ss-self" disabled={busy || !chosen}
                  onClick={() => chosen && void run("Linking", () => bridge.linkDeployHost(site.id, { host: host.id, accountId: chosen.accountId, accountName: chosen.accountName, project: chosen.project, kind: chosen.kind, ...(chosen.tag ? { tag: chosen.tag } : {}), domain: chosen.domain }))}>Link</button>
              </span>
            </div>
          </>
        )}
      </Card>
    </Sec>
  );
}
