import { useCallback, useEffect, useMemo, useState } from "react";
import { Button, Notice, Spinner } from "@pressroom/components";
import { errorText, type Bridge, type DraftRef, type EntryRef, type HealthIssue, type HealthReport } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { timeAgo } from "../drafts";

type Tab = "seo" | "media" | "drafts";
const TABS: { id: Tab; label: string }[] = [
  { id: "seo", label: "SEO" },
  { id: "media", label: "Media" },
  { id: "drafts", label: "Old drafts" },
];

export interface HealthProps {
  bridge: Bridge;
  siteId: string;
  onOpen(ref: EntryRef): void;
  /** Called after a draft was discarded here. */
  onChanged?(): void;
  /** Changes after each background sync: the check runs again. */
  generation?: number;
  now?: () => number;
}

const of = (r: HealthReport | null, check: HealthIssue["check"]) => (r?.issues ?? []).filter((i) => i.check === check);

/** What needs attention on the site, from the last synced revision. */
export function Health({ bridge, siteId, onOpen, onChanged, generation = 0, now = Date.now }: HealthProps) {
  const [report, setReport] = useState<HealthReport | null>(null);
  const [error, setError] = useState("");
  const [running, setRunning] = useState(true);
  const [tab, setTab] = useState<Tab | null>(null);
  const [discardError, setDiscardError] = useState("");
  const [discarding, setDiscarding] = useState<DraftRef | null>(null);
  const [run, setRun] = useState(0);

  useEffect(() => {
    let live = true;
    setRunning(true);
    bridge.checkHealth(siteId).then(
      (r) => {
        if (!live) return;
        setReport(r);
        setError("");
        setRunning(false);
      },
      (e) => {
        if (!live) return;
        setError(errorText(e));
        setRunning(false);
      },
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, generation, run]);

  const seo = useMemo(() => of(report, "seo"), [report]);
  const large = useMemo(() => of(report, "largeImage"), [report]);
  const missing = useMemo(() => of(report, "missingImage"), [report]);
  const old = useMemo(() => of(report, "draft"), [report]);
  const shown: Tab = tab ?? (seo.length ? "seo" : large.length + missing.length ? "media" : old.length ? "drafts" : "seo");

  const discard = useCallback(async (d: DraftRef) => {
    setDiscarding(null);
    setDiscardError("");
    try {
      await bridge.discardDraft(siteId, d);
      onChanged?.();
    } catch (e) {
      setDiscardError(errorText(e));
    }
    setRun((n) => n + 1);
  }, [bridge, siteId, onChanged]);

  const tiles: { label: string; count: number; tab: Tab }[] = [
    { label: "Missing a description", count: seo.length, tab: "seo" },
    { label: "Images over 500 KB", count: large.length, tab: "media" },
    { label: "Missing images", count: missing.length, tab: "media" },
    { label: "Drafts older than 30 days", count: old.length, tab: "drafts" },
  ];
  const open = (i: HealthIssue) => i.ref && <button type="button" onClick={() => onOpen(i.ref!)}>Open</button>;
  const list = (issues: HealthIssue[], extra?: (i: HealthIssue) => React.ReactNode) =>
    issues.map((i, n) => (
      <li key={`${i.check}-${i.file ?? i.ref?.path ?? i.draft?.name}-${n}`} className="pr-draft-row">
        <span className="pr-entry-title">{i.title}</span>
        <span className="pr-entry-date">{i.detail}</span>
        {extra?.(i)}
        <span className="pr-row-actions">
          {open(i)}
          {i.draft && <button type="button" onClick={() => setDiscarding(i.draft!)}>Discard</button>}
        </span>
      </li>
    ));
  const group = (title: string, issues: HealthIssue[], extra?: (i: HealthIssue) => React.ReactNode) =>
    issues.length > 0 && (
      <>
        <h2 className="pr-sidebar-heading">{title}</h2>
        <ul className="pr-entries" aria-label={title}>{list(issues, extra)}</ul>
      </>
    );
  const used = (i: HealthIssue) => i.usedBy?.length ? <span className="pr-entry-date">{`Used in ${i.usedBy.length} ${i.usedBy.length === 1 ? "entry" : "entries"}`}</span> : null;
  const empty = (n: number) => n === 0 && report && <Notice kind="info" title="Nothing to fix" />;

  return (
    <section aria-label="Health">
      <PageHeader
        title="Health"
        actions={<Button onPress={() => setRun((n) => n + 1)} disabled={running}>Run check</Button>}
      />
      {running && <Spinner label="Checking the site" />}
      {error && <Notice kind="error" title="Could not check the site">{error}</Notice>}
      {discardError && <Notice kind="error" title="Could not discard the draft">{discardError}</Notice>}
      {report?.truncated && <Notice kind="warn" title="Showing the first 500 issues of each check." />}
      {report && (
        <div role="group" aria-label="Summary" className="pr-row">
          {tiles.map((t) => (
            <button key={t.label} type="button" onClick={() => setTab(t.tab)}>
              <strong>{t.count}</strong> <span>{t.label}</span>
            </button>
          ))}
        </div>
      )}
      {report && (
        <>
          <div role="tablist" aria-label="Checks" className="pr-settings-tabs">
            {TABS.map((t) => (
              <button key={t.id} type="button" role="tab" aria-selected={shown === t.id} onClick={() => setTab(t.id)}>{t.label}</button>
            ))}
          </div>
          <div role="tabpanel">
            {shown === "seo" && (seo.length ? <ul className="pr-entries" aria-label="Missing a description">{list(seo)}</ul> : empty(0))}
            {shown === "media" && (
              large.length + missing.length === 0 ? empty(0) : (
                <>
                  {group("Images over 500 KB", large, used)}
                  {group("Missing images", missing)}
                </>
              )
            )}
            {shown === "drafts" && (old.length ? <ul className="pr-entries" aria-label="Old drafts">{list(old)}</ul> : empty(0))}
          </div>
        </>
      )}
      {report && (
        <p className="pr-muted">
          {`Checked ${timeAgo(report.checkedAt, now())} · ${report.entries} ${report.entries === 1 ? "entry" : "entries"}`}
        </p>
      )}
      {discarding && (
        <div role="alertdialog" aria-labelledby="pr-health-discard" className="pr-dialog">
          <p id="pr-health-discard">Discard the draft {discarding.name}? Its changes are deleted for every device.</p>
          <button type="button" onClick={() => setDiscarding(null)}>Cancel</button>
          <button type="button" className="pr-danger" onClick={() => void discard(discarding)}>Discard</button>
        </div>
      )}
    </section>
  );
}
