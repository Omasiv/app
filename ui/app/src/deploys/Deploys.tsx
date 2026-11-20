import { useCallback, useEffect, useState } from "react";
import { Notice, Spinner } from "@pressroom/components";
import { errorText, type Bridge, type DeployHistory, type DeployLog, type DeployRun } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { timeAgo } from "../drafts";
import { LogView } from "./LogView";

const MARK: Record<DeployRun["state"], string> = { success: "✓", failure: "✗", pending: "…", neutral: "–" };

export interface DeploysProps {
  bridge: Bridge;
  siteId: string;
  /** Changes after each background sync: the list is read again. */
  generation?: number;
  /** Goes to Settings > Site, where a hosting project is linked. */
  onSettings(): void;
  now?: () => number;
}

/** The linked hosting project's recent builds, whoever started them, with their build logs (ADR 0052). */
export function Deploys({ bridge, siteId, generation, onSettings, now = Date.now }: DeploysProps) {
  const [h, setH] = useState<DeployHistory | null>(null);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [open, setOpen] = useState("");
  const [logs, setLogs] = useState<Record<string, DeployLog | string>>({});

  const load = useCallback(async () => {
    setBusy(true);
    setError("");
    try { setH(await bridge.getDeployHistory(siteId)); } catch (e) { setError(errorText(e)); } finally { setBusy(false); }
  }, [bridge, siteId]);
  useEffect(() => { void load(); }, [load, generation]);
  // A build in progress: look again while the page is open.
  const running = h?.runs.some((r) => r.state === "pending");
  useEffect(() => {
    if (!running) return;
    const t = setInterval(() => void load(), 15_000);
    return () => clearInterval(t);
  }, [running, load]);

  const toggle = (r: DeployRun) => {
    const next = open === r.id ? "" : r.id;
    setOpen(next);
    if (next && !logs[r.id]) bridge.deployLog(siteId, r.id).then((l) => setLogs((m) => ({ ...m, [r.id]: l })), (e) => setLogs((m) => ({ ...m, [r.id]: errorText(e) })));
  };

  return (
    <div className="dp-page">
      <PageHeader title="Deploys" actions={h?.linked ? <button type="button" className="pr-icon" aria-label="Refresh deploys" title="Refresh deploys" disabled={busy} onClick={() => void load()}>
            <svg viewBox="0 0 24 24" aria-hidden="true" className="pr-refresh-icon"><path d="M20 12a8 8 0 0 1-14.3 4.9M4 12a8 8 0 0 1 14.3-4.9M18.5 3v4.5H14M5.5 21v-4.5H10" /></svg>
          </button> : undefined} />
      {error && <Notice kind="error" title="Could not read the deploys">{error}</Notice>}
      {!h && !error && <Spinner />}
      {h && !h.linked && (
        <p className="dp-empty">
          No hosting project is linked to this site on this device. <button type="button" className="pr-link" onClick={onSettings}>Link Cloudflare in Settings</button> to see its builds and logs here.
        </p>
      )}
      {h?.linked && (
        <>
          <p className="dp-sub">
            {h.link?.kind === "worker" ? "Cloudflare Worker" : "Cloudflare Pages"} · <b>{h.link?.project}</b>
            {h.url && <> · <button type="button" className="pr-link" onClick={() => void bridge.openUrl(h.url!)}>Open the project in Cloudflare</button></>}
          </p>
          {h.runs.length === 0 && <p className="dp-empty">Nothing has been built yet.</p>}
          <ul className="dp-list">
            {h.runs.map((r) => {
              const log = logs[r.id];
              return (
                <li key={r.id} className={`dp-run dp-${r.state}`}>
                  <button type="button" className="dp-head" aria-expanded={open === r.id} onClick={() => toggle(r)}>
                    <span className="dp-mark" aria-hidden>{MARK[r.state]}</span>
                    <span className="dp-main">
                      <b>{r.message || (r.commit ? r.commit.slice(0, 7) : "Deployment")}</b>
                      <span className="pr-muted"> {r.detail}{r.trigger ? ` · ${r.trigger}` : ""}{r.branch ? ` · ${r.branch}` : ""}{r.commit ? ` · ${r.commit.slice(0, 7)}` : ""}</span>
                    </span>
                    <span className="pr-muted dp-when">{timeAgo(r.created, now())}</span>
                  </button>
                  {open === r.id && (
                    <div className="dp-log">
                      {r.url && <button type="button" className="pr-link" onClick={() => void bridge.openUrl(r.url!)}>View this build in Cloudflare</button>}
                      {!log && <Spinner />}
                      {typeof log === "string" && <span className="pr-muted">{log}</span>}
                      {log && typeof log !== "string" && log.lines.length === 0 && <span className="pr-muted">Cloudflare returned no build log for this deployment.</span>}
                      {log && typeof log !== "string" && log.lines.length > 0 && (
                        <LogView lines={log.lines} truncatedNote={log.truncated ? `… ${log.total - log.lines.length} earlier lines` : undefined} onOpenUrl={(u) => void bridge.openUrl(u)} />
                      )}
                    </div>
                  )}
                </li>
              );
            })}
          </ul>
        </>
      )}
    </div>
  );
}
