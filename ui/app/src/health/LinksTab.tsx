import { Fragment, useMemo, useState, type ReactNode } from "react";
import { Button, Notice } from "@pressroom/components";
import type { EntryRef, Link, LinkReport, LinkStatus } from "@pressroom/bridge";
import { timeAgo } from "../drafts";

const BAD: LinkStatus[] = ["broken", "anchor"];
/** Links are grouped by what is wrong: a page that is not there, an outside address that fails, or anything else. */
const GROUPS: { id: string; title: string; tone: "bad" | "warn"; has(l: Link): boolean }[] = [
  {
    id: "internal",
    title: "Links to entries that don't exist",
    tone: "bad",
    has: (l) => l.kind === "internal" && BAD.includes(l.status),
  },
  {
    id: "external",
    title: "External links failing",
    tone: "warn",
    has: (l) => l.kind === "external",
  },
  {
    id: "other",
    title: "Other link problems",
    tone: "warn",
    has: (l) => l.kind !== "external" && !BAD.includes(l.status),
  },
];

/** Identifies one link in a report: where it is. */
export const linkKey = (l: Link) => `${l.ref.path}:${l.bodyLine}:${l.col}:${l.url}`;

const cap = (s: string) => (s ? s[0].toUpperCase() + s.slice(1) : s);

export interface LinksTabProps {
  report: LinkReport;
  onOpen(ref: EntryRef, line?: number): void;
  onIgnore(url: string, ignore: boolean): void;
  onRecheck(link: Link): void;
  /** The device can reach the network: external rechecks need it. Default true. */
  online?: boolean;
  onSettings(collection?: string): void;
  /** Extra controls for each row, by link (fixes). */
  rowActions?(link: Link): ReactNode;
  /** A line under a row, by linkKey (what a fix did). */
  notes?: Record<string, string>;
  /** Shown above the notices (the check-external control). */
  children?: ReactNode;
  /** Another module placed beside the external group (missing images). */
  aside?: ReactNode;
  now?: () => number;
}

/** Links that are not ok, grouped by what is wrong with them. */
export function LinksTab({
  report,
  onOpen,
  onIgnore,
  onRecheck,
  onSettings,
  rowActions,
  notes,
  children,
  aside,
  online = true,
  now = Date.now,
}: LinksTabProps) {
  const [showIgnored, setShowIgnored] = useState(false);
  const ignored = useMemo(() => report.links.filter((l) => l.ignored), [report]);
  const shown = report.links.filter((l) => showIgnored || !l.ignored);
  return (
    <div className="pr-hl-links">
      {report.unchecked.length > 0 && (
        <Notice
          kind="info"
          title={`Can't check links to ${report.unchecked.map(cap).join(", ")} yet`}
          actions={
            <Button onPress={() => onSettings(report.unchecked[0])}>Set page address</Button>
          }
        >
          Their page addresses aren't set, so links to them can't be judged.
        </Notice>
      )}
      {report.uncheckedExternal > 0 && (
        <Notice
          kind="info"
          title={`${report.uncheckedExternal} external ${report.uncheckedExternal === 1 ? "link hasn't" : "links haven't"} been checked yet.`}
        />
      )}
      {report.truncated && (
        <Notice kind="warn" title="Some links are not listed.">
          Links shows at most 500 per kind of problem.
        </Notice>
      )}
      {ignored.length > 0 && (
        <button
          type="button"
          aria-pressed={showIgnored}
          onClick={() => setShowIgnored((v) => !v)}
        >{`Ignored (${ignored.length})`}</button>
      )}
      {shown.length === 0 && <Notice kind="info" title="Nothing to fix" />}
      <div className="pr-hl-cols">
        {GROUPS.map((g) => {
          const rows = shown.filter(g.has);
          const isExternal = g.id === "external";
          const before = isExternal ? aside : null;
          if (rows.length === 0 && !(isExternal && children)) return null;
          const section = (
            <section key={g.id} data-group={g.id} className="pr-module pr-hl-group">
              <div className="pr-hl-headbar">
                <h2 className="pr-hl-head">
                  <span className="pr-hl-chip" data-tone={g.tone} aria-hidden="true">
                    !
                  </span>
                  {g.title} <span aria-hidden="true">{rows.length}</span>
                </h2>
                {isExternal && (
                  <span className="pr-hl-head-actions">
                    {report.externalAt && (
                      <span className="pr-hl-when">{timeAgo(report.externalAt, now())}</span>
                    )}
                    {children}
                  </span>
                )}
              </div>
              {rows.length === 0 && (
                <p className="pr-hl-detail pr-hl-empty">No failing external links.</p>
              )}
              <ul className="pr-hl-list" aria-label={g.title}>
                {rows.map((l, n) => (
                  <li key={`${l.ref.path}-${l.bodyLine}-${l.col}-${n}`} className="pr-hl-row">
                    <span className="pr-hl-main">
                      <span className="pr-hl-title">{l.title}</span>
                      <span className="pr-hl-target">
                        <span>{`Line ${l.line}`}</span> → {l.text && <b>{l.text}</b>}{" "}
                        {BAD.includes(l.status) ? <s>{l.url}</s> : <span>{l.url}</span>}
                      </span>
                      {l.detail && <span className="pr-hl-detail">{l.detail}</span>}
                      {l.stale && <span className="pr-hl-detail">Out of date</span>}
                    </span>
                    <span className="pr-row-actions">
                      {rowActions?.(l)}
                      <button type="button" onClick={() => onOpen(l.ref, l.bodyLine)}>
                        Open at line
                      </button>
                      <button
                        type="button"
                        disabled={l.kind === "external" && !online}
                        title={
                          l.kind === "external" && !online
                            ? "Checking an external link needs a connection"
                            : undefined
                        }
                        onClick={() => onRecheck(l)}
                      >
                        Recheck
                      </button>
                      <button
                        type="button"
                        className="pr-ghost"
                        onClick={() => onIgnore(l.url, !l.ignored)}
                      >
                        {l.ignored ? "Unignore" : "Ignore"}
                      </button>
                    </span>
                    {notes?.[linkKey(l)] && (
                      <span role="status" className="pr-hl-detail pr-hl-note">
                        {notes[linkKey(l)]}
                      </span>
                    )}
                  </li>
                ))}
              </ul>
            </section>
          );
          return (
            <Fragment key={g.id}>
              {before}
              {section}
            </Fragment>
          );
        })}
        {!shown.some(GROUPS[1].has) && !children ? aside : null}
      </div>
    </div>
  );
}
