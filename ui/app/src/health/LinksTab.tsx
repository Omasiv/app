import { useMemo, useState, type ReactNode } from "react";
import { Button, Notice } from "@pressroom/components";
import type { EntryRef, Link, LinkReport, LinkStatus } from "@pressroom/bridge";
import { timeAgo } from "../drafts";

const GROUPS: { status: LinkStatus; title: string }[] = [
  { status: "broken", title: "Broken" },
  { status: "anchor", title: "Heading missing" },
  { status: "moved", title: "Moved" },
  { status: "unreachable", title: "Unreachable" },
  { status: "unknown", title: "Can't tell" },
];

/** Identifies one link in a report: where it is. */
export const linkKey = (l: Link) => `${l.ref.path}:${l.bodyLine}:${l.col}:${l.url}`;

const cap = (s: string) => (s ? s[0].toUpperCase() + s.slice(1) : s);

export interface LinksTabProps {
  report: LinkReport;
  onOpen(ref: EntryRef): void;
  onIgnore(url: string, ignore: boolean): void;
  onRecheck(link: Link): void;
  /** The device can reach the network: external rechecks need it. Default true. */
  online?: boolean;
  onSettings(): void;
  /** Extra controls for each row, by link (fixes). */
  rowActions?(link: Link): ReactNode;
  /** A line under a row, by linkKey (what a fix did). */
  notes?: Record<string, string>;
  /** Shown above the notices (the check-external control). */
  children?: ReactNode;
  now?: () => number;
}

/** Links that are not ok, grouped by what is wrong with them. */
export function LinksTab({ report, onOpen, onIgnore, onRecheck, onSettings, rowActions, notes, children, online = true, now = Date.now }: LinksTabProps) {
  const [showIgnored, setShowIgnored] = useState(false);
  const ignored = useMemo(() => report.links.filter((l) => l.ignored), [report]);
  const shown = report.links.filter((l) => showIgnored || !l.ignored);
  return (
    <div>
      {children}
      {report.unchecked.length > 0 && (
        <Notice kind="info" title={`Can't check links to ${report.unchecked.map(cap).join(", ")} yet`}>
          Their page addresses aren't set, so links to them can't be judged. <Button onPress={onSettings}>Set page address</Button>
        </Notice>
      )}
      {report.uncheckedExternal > 0 && (
        <Notice kind="info" title={`${report.uncheckedExternal} external ${report.uncheckedExternal === 1 ? "link hasn't" : "links haven't"} been checked yet.`} />
      )}
      {report.externalAt && <p className="pr-muted">{`External links checked ${timeAgo(report.externalAt, now())}`}</p>}
      {report.truncated && <Notice kind="warn" title="Some links are not listed.">Links shows at most 500 per kind of problem.</Notice>}
      {ignored.length > 0 && (
        <button type="button" aria-pressed={showIgnored} onClick={() => setShowIgnored((v) => !v)}>{`Ignored (${ignored.length})`}</button>
      )}
      {shown.length === 0 && <Notice kind="info" title="Nothing to fix" />}
      {GROUPS.map((g) => {
        const rows = shown.filter((l) => l.status === g.status);
        return (
          rows.length > 0 && (
            <section key={g.status}>
              <h2 className="pr-sidebar-heading">{g.title}</h2>
              <ul className="pr-entries" aria-label={g.title}>
                {rows.map((l, n) => (
                  <li key={`${l.ref.path}-${l.bodyLine}-${l.col}-${n}`} className="pr-draft-row">
                    <span className="pr-entry-title">{l.title}</span>
                    <span className="pr-entry-date">{`Line ${l.line}`}</span>
                    {l.text && <span>{l.text}</span>}
                    <span className="pr-muted">{l.url}</span>
                    <span className="pr-entry-date">{l.detail}</span>
                    {l.stale && <span className="pr-entry-date">Out of date</span>}
                    <span className="pr-row-actions">
                      <button type="button" onClick={() => onOpen(l.ref)}>Open</button>
                      <button type="button" disabled={l.kind === "external" && !online} title={l.kind === "external" && !online ? "Checking an external link needs a connection" : undefined} onClick={() => onRecheck(l)}>Recheck</button>
                      {rowActions?.(l)}
                      <button type="button" onClick={() => onIgnore(l.url, !l.ignored)}>{l.ignored ? "Unignore" : "Ignore"}</button>
                    </span>
                    {notes?.[linkKey(l)] && <span role="status" className="pr-muted">{notes[linkKey(l)]}</span>}
                  </li>
                ))}
              </ul>
            </section>
          )
        );
      })}
    </div>
  );
}
