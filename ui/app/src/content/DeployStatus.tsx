import { useEffect, useRef, useState } from "react";
import { explain } from "../sync/offline";
import { LogView } from "../deploys/LogView";
import {
  errorText,
  isOffline,
  type Bridge,
  type DeployLog,
  type DeployStatus as Status,
} from "@pressroom/bridge";

const LABEL: Record<Status["state"], string> = {
  none: "No deploy reported yet",
  pending: "Deploying…",
  success: "Deployed",
  failure: "Deploy failed",
};

export interface DeployPoll {
  status: Status | null;
  error: string;
  /** Polling is over: the deploy finished, nothing was ever reported, or it failed to ask. */
  settled: boolean;
}

/**
 * Polls the host for what ran on a publish: until the checks finish, or give
 * up after ~10 minutes. GitHub and GitLab sites (and any site with a build marker). rev "" waits (nothing is asked).
 */
export function useDeployStatus(
  bridge: Bridge,
  siteId: string,
  rev: string,
  interval = 15_000,
): DeployPoll {
  const [st, setSt] = useState<Status | null>(null);
  const [error, setError] = useState("");
  const [settled, setSettled] = useState(false);
  useEffect(() => {
    if (!rev) return;
    let live = true;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let tries = 0;
    setSt(null);
    setError("");
    setSettled(false);
    const poll = async () => {
      try {
        const s = await bridge.deployStatus(siteId, rev);
        if (!live) return;
        setSt(s);
        setError("");
        // Nothing reported yet may mean the deploy hasn't started: keep asking a while.
        const done =
          s.state === "success" || s.state === "failure" || (s.state === "none" && tries >= 8);
        if (!done && ++tries < 40) timer = setTimeout(() => void poll(), interval);
        else setSettled(true);
      } catch (e) {
        if (!live) return;
        if (isOffline(e) && ++tries < 40) {
          // No connection: say so and keep asking, so it picks up when the network returns.
          setError(explain(e, "Checking the deploy"));
          timer = setTimeout(() => void poll(), interval);
          return;
        }
        setError(errorText(e));
        setSettled(true);
      }
    };
    void poll();
    return () => {
      live = false;
      if (timer) clearTimeout(timer);
    };
  }, [bridge, siteId, rev, interval]);
  return { status: st, error, settled };
}

/** A deployment's build log, read from the hosting provider when asked for. */
function BuildLog({ bridge, siteId, id }: { bridge: Bridge; siteId: string; id: string }) {
  const [log, setLog] = useState<DeployLog | null>(null);
  const [err, setErr] = useState("");
  if (err) return <span className="pr-muted"> {err}</span>;
  if (!log)
    return (
      <>
        {" "}
        <button
          type="button"
          className="pr-link"
          onClick={() => bridge.deployLog(siteId, id).then(setLog, (e) => setErr(errorText(e)))}
        >
          Show build log
        </button>
      </>
    );
  if (log.lines.length === 0)
    return <span className="pr-muted"> The host returned no build log.</span>;
  return (
    <LogView
      compact
      lines={log.lines}
      firstLine={log.total - log.lines.length + 1}
      truncatedNote={log.truncated ? `… ${log.total - log.lines.length} earlier lines` : undefined}
      onOpenUrl={(u) => void bridge.openUrl(u)}
    />
  );
}

/** What ran on a publish: a link that lists the host's checks. GitHub and GitLab sites, and any site with a build marker; elsewhere it shows nothing. */
export function DeployStatus({
  bridge,
  siteId,
  rev,
  interval = 15_000,
}: {
  bridge: Bridge;
  siteId: string;
  rev: string;
  interval?: number;
}) {
  const { status: st, error } = useDeployStatus(bridge, siteId, rev, interval);
  const [open, setOpen] = useState(false);
  const box = useRef<HTMLSpanElement>(null);
  // The checks open as a popover under the pill; a click elsewhere or Escape closes it.
  useEffect(() => {
    if (!open) return;
    const down = (e: MouseEvent) => {
      if (!box.current?.contains(e.target as Node)) setOpen(false);
    };
    const key = (e: KeyboardEvent) => {
      if (e.key === "Escape") {
        e.stopPropagation();
        setOpen(false);
      }
    };
    document.addEventListener("mousedown", down);
    box.current?.addEventListener("keydown", key);
    const el = box.current;
    return () => {
      document.removeEventListener("mousedown", down);
      el?.removeEventListener("keydown", key);
    };
  }, [open]);

  if (error)
    return /needs a site on GitHub/.test(error) ? null : (
      <span className="pr-header-note">Deploy status: {error}</span>
    );
  if (!st) return null;
  return (
    <span ref={box} className="pr-deploy" role="status" aria-label="Deploy status">
      <button
        type="button"
        className={`pr-deploy-pill pr-deploy-${st.state}`}
        aria-expanded={open}
        aria-haspopup="dialog"
        onClick={() => setOpen(!open)}
      >
        <span className="pr-deploy-dot" aria-hidden="true" />
        {LABEL[st.state]}
      </button>
      {open && (
        <span className="pr-deploy-pop" role="dialog" aria-label="Deploy checks">
          {st.checks.length === 0 && (
            <span className="pr-deploy-empty">Nothing has reported on this commit yet.</span>
          )}
          {st.checks.map((c) => (
            <span key={c.name} className={`pr-deploy-check pr-deploy-${c.state}`}>
              <span className="pr-deploy-ic" aria-label={c.state}>
                {c.state === "success"
                  ? "✓"
                  : c.state === "failure"
                    ? "✗"
                    : c.state === "pending"
                      ? "…"
                      : "–"}
              </span>
              <span className="pr-deploy-text">
                {c.url ? (
                  <button
                    type="button"
                    className="pr-link"
                    onClick={() => void bridge.openUrl(c.url!)}
                  >
                    {c.name}
                  </button>
                ) : (
                  <b>{c.name}</b>
                )}
                {/* The host often repeats the name as the detail: shown once. */}
                {c.detail && c.detail !== c.name && <span className="pr-muted">{c.detail}</span>}
                {c.logsId && c.state !== "success" && (
                  <BuildLog bridge={bridge} siteId={siteId} id={c.logsId} />
                )}
              </span>
            </span>
          ))}
          {st.denied?.length ? (
            <span className="pr-muted">
              The app can't read {st.denied.join(" or ")}: give its GitHub App read access to them.
            </span>
          ) : null}
          {st.url && (
            <button
              type="button"
              className="pr-link pr-deploy-commit"
              onClick={() => void bridge.openUrl(st.url!)}
            >
              Open the commit
            </button>
          )}
        </span>
      )}
    </span>
  );
}
