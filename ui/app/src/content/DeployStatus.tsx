import { useEffect, useState } from "react";
import { errorText, type Bridge, type DeployStatus as Status } from "@pressroom/bridge";

const LABEL: Record<Status["state"], string> = {
  none: "No deploy reported yet",
  pending: "Deploying…",
  success: "Deployed",
  failure: "Deploy failed",
};

/**
 * What ran on a publish: polls the host until the checks finish (or give up
 * after ~10 minutes). GitHub sites only; elsewhere it shows nothing.
 */
export function DeployStatus({ bridge, siteId, rev, interval = 15_000 }: { bridge: Bridge; siteId: string; rev: string; interval?: number }) {
  const [st, setSt] = useState<Status | null>(null);
  const [error, setError] = useState("");
  const [open, setOpen] = useState(false);
  useEffect(() => {
    let live = true;
    let timer: ReturnType<typeof setTimeout> | undefined;
    let tries = 0;
    const poll = async () => {
      try {
        const s = await bridge.deployStatus(siteId, rev);
        if (!live) return;
        setSt(s);
        setError("");
        // Nothing reported yet may mean the deploy hasn't started: keep asking a while.
        const settled = s.state === "success" || s.state === "failure" || (s.state === "none" && tries >= 8);
        if (!settled && ++tries < 40) timer = setTimeout(() => void poll(), interval);
      } catch (e) {
        if (live) setError(errorText(e));
      }
    };
    void poll();
    return () => {
      live = false;
      if (timer) clearTimeout(timer);
    };
  }, [bridge, siteId, rev, interval]);

  if (error) return /needs a site on GitHub/.test(error) ? null : <span className="pr-header-note">Deploy status: {error}</span>;
  if (!st) return null;
  return (
    <span className="pr-deploy" role="status" aria-label="Deploy status">
      <button type="button" className={`pr-link pr-deploy-${st.state}`} aria-expanded={open} onClick={() => setOpen(!open)}>
        {LABEL[st.state]}
      </button>
      {open && (
        <span className="pr-deploy-checks">
          {st.checks.length === 0 && <span>Nothing has reported on this commit yet.</span>}
          {st.checks.map((c) => (
            <span key={c.name}>
              {c.state === "success" ? "✓" : c.state === "failure" ? "✗" : c.state === "pending" ? "…" : "–"}{" "}
              {c.url ? <button type="button" className="pr-link" onClick={() => void bridge.openUrl(c.url!)}>{c.name}</button> : c.name}
              {c.detail && <span className="pr-muted"> {c.detail}</span>}
            </span>
          ))}
          {st.denied?.length ? <span className="pr-muted">The app can't read {st.denied.join(" or ")}: give its GitHub App read access to them.</span> : null}
          {st.url && <button type="button" className="pr-link" onClick={() => void bridge.openUrl(st.url!)}>Open the commit</button>}
        </span>
      )}
    </span>
  );
}
