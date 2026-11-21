import { useCallback, useEffect, useRef, useState } from "react";
import { Spinner } from "@pressroom/components";
import {
  errorText,
  type Bridge,
  type DeployHistory,
  type DeployLog,
  type DeployRun,
} from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { timeAgo } from "../drafts";
import { LogView } from "./LogView";
import { firstError } from "./logSyntax";

const WORD: Record<DeployRun["state"], string> = {
  success: "Live",
  failure: "Failed",
  pending: "Building",
  neutral: "Stopped",
};

function Mark({ state }: { state: DeployRun["state"] }) {
  if (state === "pending") return <span className="dp-ring" aria-hidden="true" />;
  const d =
    state === "success"
      ? "M4 12l5 5L20 6"
      : state === "failure"
        ? "M6 6l12 12M18 6L6 18"
        : "M6 12h12";
  return (
    <svg
      viewBox="0 0 24 24"
      className="dp-ico dp-ico-xs"
      aria-hidden="true"
      style={{ strokeWidth: 2.5 }}
    >
      <path d={d} />
    </svg>
  );
}

const CLOUD = (
  <svg viewBox="0 0 24 24" className="dp-ico" aria-hidden="true">
    <path d="M7 18a5 5 0 0 1-.6-10A6 6 0 0 1 18 9a4.5 4.5 0 0 1-.5 9z" />
  </svg>
);
const WARN = (
  <svg viewBox="0 0 24 24" className="dp-ico" aria-hidden="true">
    <circle cx="12" cy="12" r="9" />
    <path d="M12 8v5M12 16v.5" />
  </svg>
);

export interface DeploysProps {
  bridge: Bridge;
  siteId: string;
  /** Changes after each background sync: the list is read again. */
  generation?: number;
  /** Goes to Settings > Deploy, where a hosting project is linked. */
  onSettings(): void;
  now?: () => number;
}

type LogState = DeployLog | { error: string } | "loading";

/** The linked hosting project's recent builds, whoever started them, with their build logs (ADR 0052). */
export function Deploys({ bridge, siteId, generation, onSettings, now = Date.now }: DeploysProps) {
  const [h, setH] = useState<DeployHistory | null>(null);
  const [loadedAt, setLoadedAt] = useState(0);
  const [error, setError] = useState("");
  const [busy, setBusy] = useState(false);
  const [open, setOpen] = useState("");
  const [logs, setLogs] = useState<Record<string, LogState>>({});
  const [wrap, setWrap] = useState(true);
  const [copied, setCopied] = useState("");
  const logRef = useRef<HTMLDivElement>(null);

  const load = useCallback(async () => {
    setBusy(true);
    setError("");
    try {
      setH(await bridge.getDeployHistory(siteId));
      setLoadedAt(Date.now());
    } catch (e) {
      setError(errorText(e));
    } finally {
      setBusy(false);
    }
  }, [bridge, siteId]);
  useEffect(() => {
    void load();
  }, [load, generation]);
  // A build in progress: look again while the page is open.
  const running = h?.runs.some((r) => r.state === "pending") ?? false;
  useEffect(() => {
    if (!running) return;
    const t = setInterval(() => void load(), 15_000);
    return () => clearInterval(t);
  }, [running, load]);
  // An open running build's log grows: read it again with each check.
  useEffect(() => {
    if (!open || !running) return;
    const r = h?.runs.find((x) => x.id === open);
    if (r?.state === "pending") fetchLog(r.id, true);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [h]);

  const fetchLog = (id: string, quiet = false) => {
    if (!quiet) setLogs((m) => ({ ...m, [id]: "loading" }));
    bridge.deployLog(siteId, id).then(
      (l) => setLogs((m) => ({ ...m, [id]: l })),
      (e) => !quiet && setLogs((m) => ({ ...m, [id]: { error: errorText(e) } })),
    );
  };
  const select = (r: DeployRun) => {
    setOpen(r.id);
    if (!logs[r.id]) fetchLog(r.id);
  };
  const copy = (id: string, log: DeployLog) => {
    void navigator.clipboard?.writeText(log.lines.join("\n")).then(
      () => {
        setCopied(id);
        setTimeout(() => setCopied(""), 1500);
      },
      () => undefined,
    );
  };
  const jump = () =>
    logRef.current?.querySelector("[data-first-error]")?.scrollIntoView?.({ block: "center" });

  return (
    <div className="dp">
      <PageHeader
        title="Deploys"
        info={
          running ? (
            <span className="dp-st dp-s-pend">
              <span className="dp-ring" aria-hidden="true" />
              Building
            </span>
          ) : undefined
        }
        actions={
          h?.linked ? (
            <button
              type="button"
              className="pr-icon"
              aria-label="Refresh deploys"
              title="Refresh deploys"
              disabled={busy}
              onClick={() => void load()}
            >
              <svg viewBox="0 0 24 24" aria-hidden="true" className="pr-refresh-icon">
                <path d="M20 12a8 8 0 0 1-14.3 4.9M4 12a8 8 0 0 1 14.3-4.9M18.5 3v4.5H14M5.5 21v-4.5H10" />
              </svg>
            </button>
          ) : undefined
        }
      />
      {h?.linked && (
        <div className="dp-sum">
          {CLOUD}
          <span>{h.label ?? h.hostName ?? "Hosting"}</span>
          <b>{h.link?.project}</b>
          {h.url && (
            <>
              <span>·</span>
              <button type="button" className="pr-link" onClick={() => void bridge.openUrl(h.url!)}>
                Open the project in {h.hostName ?? "the host"}
              </button>
            </>
          )}
          {running && <span className="dp-sum-r">Checking every 15 s while a build runs</span>}
        </div>
      )}
      {error && (
        <div className="dp-notice" role="alert">
          {WARN}
          <div className="dp-grow">
            <b>Couldn't read deploys.</b> {error}
            {h && loadedAt > 0
              ? ` Showing the list from ${timeAgo(new Date(loadedAt).toISOString(), now())}.`
              : ""}
          </div>
          <button type="button" className="dp-btn" onClick={onSettings}>
            Open Settings
          </button>
        </div>
      )}
      {!h && !error && <Spinner />}
      {h && !h.linked && (
        <section className="dp-module dp-center">
          <div className="dp-emark">{CLOUD}</div>
          <h2>No hosting project linked</h2>
          <p>
            This site isn't linked to a hosting project on this device, so there are no builds to
            show. Linking is per device and only reads build status.
          </p>
          <button type="button" className="dp-cta" onClick={onSettings}>
            Link a host in Settings
          </button>
        </section>
      )}
      {h?.linked && h.runs.length === 0 && (
        <section className="dp-module dp-center">
          <div className="dp-emark">
            <svg viewBox="0 0 24 24" className="dp-ico" aria-hidden="true">
              <path d="M12 3v12M7 10l5 5 5-5M5 21h14" />
            </svg>
          </div>
          <h2>Nothing built yet</h2>
          <p>
            {h.link?.project} is linked, but The host has no builds for it. Publish something, or
            push to the main branch, and the build appears here.
          </p>
        </section>
      )}
      {h?.linked &&
        h.runs.length > 0 &&
        (() => {
          const sel = h.runs.find((r) => r.id === open);
          const log = sel ? logs[sel.id] : undefined;
          const loaded = log && typeof log === "object" && "lines" in log ? log : null;
          const err = loaded ? firstError(loaded.lines) : null;
          const first = loaded ? loaded.total - loaded.lines.length + 1 : 1;
          return (
            <div className={`dp-split${sel ? " dp-split-on" : ""}`}>
              <ul className="dp-module dp-list" aria-label="Builds, newest first">
                {h.runs.map((r) => (
                  <li key={r.id} className={r.id === open ? "dp-sel" : undefined}>
                    <button
                      type="button"
                      className="dp-row"
                      aria-current={r.id === open ? "true" : undefined}
                      onClick={() => select(r)}
                    >
                      <span className={`dp-st dp-s-${r.state}`}>
                        <Mark state={r.state} />
                        <span className="dp-w">{WORD[r.state]}</span>
                      </span>
                      <span className="dp-msg">
                        <b>
                          {r.message || `No commit message${r.trigger ? ` (${r.trigger})` : ""}`}
                        </b>
                        <span className="dp-meta">
                          <span>{r.detail}</span>
                          {r.trigger && (
                            <>
                              <span>·</span>
                              <span>{r.trigger}</span>
                            </>
                          )}
                          {r.branch && (
                            <>
                              <span>·</span>
                              <span>{r.branch}</span>
                            </>
                          )}
                          {r.commit && <span className="dp-mono">{r.commit.slice(0, 7)}</span>}
                          <span className="dp-tm">· {timeAgo(r.created, now())}</span>
                        </span>
                      </span>
                      <time className="dp-t" dateTime={r.created}>
                        {timeAgo(r.created, now())}
                      </time>
                      <svg viewBox="0 0 24 24" className="dp-ico dp-chev" aria-hidden="true">
                        <path d="M9 6l6 6-6 6" />
                      </svg>
                    </button>
                  </li>
                ))}
              </ul>
              {sel && (
                <section
                  className="dp-module dp-pane"
                  aria-label={`Build ${sel.commit ? sel.commit.slice(0, 7) : sel.id}`}
                >
                  <header className="dp-phead">
                    <button type="button" className="dp-btn dp-back" onClick={() => setOpen("")}>
                      ← Builds
                    </button>
                    <span className={`dp-st dp-s-${sel.state}`}>
                      <Mark state={sel.state} />
                      <span>{WORD[sel.state]}</span>
                    </span>
                    <span className="dp-msg">
                      <b>
                        {sel.message ||
                          `No commit message${sel.trigger ? ` (${sel.trigger})` : ""}`}
                      </b>
                      <span className="dp-meta">
                        <span>{sel.detail}</span>
                        {sel.commit && <span className="dp-mono">{sel.commit.slice(0, 7)}</span>}
                        <span>· {timeAgo(sel.created, now())}</span>
                      </span>
                    </span>
                    <button
                      type="button"
                      className="dp-btn dp-close"
                      aria-label="Close the log"
                      title="Close the log"
                      onClick={() => setOpen("")}
                    >
                      <svg viewBox="0 0 24 24" className="dp-ico dp-ico-xs" aria-hidden="true">
                        <path d="M6 6l12 12M18 6L6 18" />
                      </svg>
                    </button>
                  </header>
                  <div className="dp-tools">
                    {sel.url && (
                      <button
                        type="button"
                        className="pr-link"
                        onClick={() => void bridge.openUrl(sel.url!)}
                      >
                        View this build in {h?.hostName ?? "the host"}
                      </button>
                    )}
                    <span className="dp-spacer" />
                    {loaded && loaded.lines.length > 0 && (
                      <>
                        {err && (
                          <button type="button" className="dp-btn" onClick={jump}>
                            Jump to error
                          </button>
                        )}
                        <button
                          type="button"
                          className="dp-btn"
                          aria-pressed={wrap}
                          onClick={() => setWrap(!wrap)}
                        >
                          Wrap lines
                        </button>
                        <button
                          type="button"
                          className="dp-btn"
                          onClick={() => copy(sel.id, loaded)}
                        >
                          {copied === sel.id ? "Copied" : "Copy log"}
                        </button>
                      </>
                    )}
                  </div>
                  {sel.state === "pending" && (
                    <div className="dp-why" role="status">
                      <span className="dp-ring dp-blue" aria-hidden="true" />
                      Building. The log updates with each check.
                    </div>
                  )}
                  {err && (
                    <div className="dp-why dp-bad">
                      {WARN}Line {first + err.index}:{" "}
                      {err.text.length > 160 ? `${err.text.slice(0, 160)}…` : err.text}
                    </div>
                  )}
                  {log === "loading" && (
                    <div className="dp-skel" aria-busy="true" aria-label="Build log, loading">
                      <span style={{ width: "80%" }} />
                      <span style={{ width: "64%" }} />
                      <span style={{ width: "72%" }} />
                      <em>Loading the log…</em>
                    </div>
                  )}
                  {log && typeof log === "object" && "error" in log && (
                    <div className="dp-notice" role="alert">
                      {WARN}
                      <div className="dp-grow">
                        <b>The log didn't load.</b> {log.error} The build itself is unaffected.
                      </div>
                      <button type="button" className="dp-btn" onClick={() => fetchLog(sel.id)}>
                        Load again
                      </button>
                    </div>
                  )}
                  {loaded && loaded.lines.length === 0 && (
                    <div className="dp-emptylog" aria-label="Build log">
                      The host returned no build log for this deployment.
                    </div>
                  )}
                  {loaded && loaded.lines.length > 0 && (
                    <LogView
                      ref={logRef}
                      numbered
                      wrap={wrap}
                      lines={loaded.lines}
                      firstLine={first}
                      label={`Build log for ${sel.commit ? sel.commit.slice(0, 7) : sel.id}, ${loaded.total} lines`}
                      truncatedNote={
                        loaded.truncated
                          ? `… ${loaded.total - loaded.lines.length} earlier lines`
                          : undefined
                      }
                      onOpenUrl={(u) => void bridge.openUrl(u)}
                    />
                  )}
                </section>
              )}
            </div>
          );
        })()}
    </div>
  );
}
