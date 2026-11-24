import { useCallback, useEffect, useMemo, useState } from "react";
import { Notice } from "@pressroom/components";
import {
  errorText,
  type Bridge,
  type EntrySummary,
  type DraftRef,
  type EntryRef,
  type HealthIssue,
  type HealthReport,
  type Link,
  type LinkReport,
} from "@pressroom/bridge";
import { TabStrip } from "../shell/TabStrip";
import { PageHeader } from "../shell/PageHeader";
import { timeAgo } from "../drafts";
import { useOnline } from "../sync";
import { ExternalCheck } from "./ExternalCheck";
import { LinksTab, linkKey } from "./LinksTab";
import { PointTo, type PointChoice } from "./PointTo";
import { Spinner } from "../loading";

type Tab = "links" | "seo" | "media" | "relations" | "validation" | "drafts";
const TABS: { id: Tab; label: string }[] = [
  { id: "links", label: "Links" },
  { id: "seo", label: "SEO" },
  { id: "media", label: "Media" },
  { id: "relations", label: "Relations" },
  { id: "validation", label: "Validation" },
  { id: "drafts", label: "Old drafts" },
];

export interface HealthProps {
  bridge: Bridge;
  siteId: string;
  onOpen(ref: EntryRef, line?: number): void;
  /** Called after a draft was discarded here. */
  onChanged?(): void;
  /** Goes to Settings > Collections, to set a collection's page address. */
  onSettings?(collection?: string): void;
  /** Changes after each background sync: the check runs again. */
  generation?: number;
  now?: () => number;
}

const slugWords = (s: string) =>
  s
    .toLowerCase()
    .split(/[^a-z0-9]+/)
    .filter(Boolean);
const overlap = (a: string[], b: string[]) => {
  const sb = new Set(b);
  const shared = a.filter((w) => sb.has(w)).length;
  return shared / (new Set([...a, ...b]).size || 1);
};

/** The likeliest place a broken link meant to go: an entry with a near slug, or the closest heading. */
export function suggestion(
  l: Link,
  entries: EntrySummary[],
  headingsOf: Record<string, string[]>,
): { label: string; choice: PointChoice } | null {
  if (l.status === "anchor" && l.target) {
    const want = slugWords(l.url.split("#")[1] ?? "");
    let best: { h: string; score: number } | null = null;
    for (const h of headingsOf[l.target.path] ?? []) {
      const score = overlap(want, slugWords(h));
      if (score > (best?.score ?? 0.34)) best = { h, score };
    }
    return best ? { label: `Use #${best.h}`, choice: { heading: best.h } } : null;
  }
  if (l.kind !== "internal" || l.status !== "broken") return null;
  const last =
    l.url
      .replace(/[#?].*$/, "")
      .split("/")
      .filter(Boolean)
      .pop() ?? "";
  const want = slugWords(last);
  if (want.length === 0) return null;
  let best: { e: EntrySummary; score: number } | null = null;
  for (const e of entries) {
    if (e.ref.path === l.ref.path) continue;
    const score = overlap(want, slugWords(e.slug));
    if (score > (best?.score ?? 0.49)) best = { e, score };
  }
  return best ? { label: `Point to ${best.e.slug}`, choice: { to: best.e.ref } } : null;
}

const of = (r: HealthReport | null, check: HealthIssue["check"]) =>
  (r?.issues ?? []).filter((i) => i.check === check);

/** What needs attention on the site, from the last synced revision. */
export function Health({
  bridge,
  siteId,
  onOpen,
  onChanged,
  onSettings,
  generation = 0,
  now = Date.now,
}: HealthProps) {
  const [report, setReport] = useState<HealthReport | null>(null);
  const [links, setLinks] = useState<LinkReport | null>(null);
  const [linkError, setLinkError] = useState("");
  const [error, setError] = useState("");
  const [running, setRunning] = useState(true);
  const [tab, setTab] = useState<Tab | null>(null);
  const [discardError, setDiscardError] = useState("");
  const [discarding, setDiscarding] = useState<{ draft: DraftRef; title: string } | null>(null);
  const [focusTab, setFocusTab] = useState<Tab | null>(null);
  const [run, setRun] = useState(0);
  const [pointing, setPointing] = useState<Link | null>(null);
  const [notes, setNotes] = useState<Record<string, string>>({});
  const [fixed, setFixed] = useState<Set<string>>(new Set());
  const online = useOnline();
  // Entries and headings, to suggest where a broken link most likely meant to go.
  const [entries, setEntries] = useState<EntrySummary[]>([]);
  const [headingsOf, setHeadingsOf] = useState<Record<string, string[]>>({});

  useEffect(() => {
    let live = true;
    setRunning(true);
    const health = bridge.checkHealth(siteId).then(
      (r) => {
        if (!live) return;
        setReport(r);
        setError("");
      },
      (e) => {
        if (!live) return;
        setError(errorText(e));
      },
    );
    const linked = bridge.checkLinks(siteId).then(
      (r) => {
        if (!live) return;
        setLinks(r);
        setLinkError("");
      },
      (e) => {
        if (!live) return;
        setLinkError(errorText(e));
      },
    );
    void Promise.all([health, linked]).then(() => live && setRunning(false));
    return () => {
      live = false;
    };
  }, [bridge, siteId, generation, run]);

  // A new revision or site: what was fixed is read from the branch again, so forget the local marks.
  useEffect(() => {
    setFixed(new Set());
    setNotes({});
  }, [siteId, generation]);

  const reloadLinks = useCallback(async () => {
    try {
      setLinks(await bridge.checkLinks(siteId));
      setLinkError("");
    } catch (e) {
      setLinkError(errorText(e));
    }
  }, [bridge, siteId]);

  const ignoreLink = useCallback(
    async (url: string, ignore: boolean) => {
      try {
        await bridge.ignoreLink(siteId, url, ignore);
      } catch (e) {
        setLinkError(errorText(e));
      }
      await reloadLinks();
    },
    [bridge, siteId, reloadLinks],
  );

  const recheckLink = useCallback(
    async (l: Link) => {
      try {
        if (l.kind === "external") await bridge.recheckLink(siteId, l.url);
      } catch (e) {
        setLinkError(errorText(e));
      }
      await reloadLinks();
    },
    [bridge, siteId, reloadLinks],
  );

  useEffect(() => {
    if (!focusTab) return;
    document.getElementById(`pr-health-tab-${focusTab}`)?.focus();
    setFocusTab(null);
  }, [focusTab]);

  const fix = useCallback(
    async (l: Link, change: { to?: EntryRef; new?: string }) => {
      const key = linkKey(l);
      setNotes((n) => ({ ...n, [key]: "" }));
      try {
        await bridge.fixLink(siteId, {
          ref: l.ref,
          bodyLine: l.bodyLine,
          col: l.col,
          old: l.url,
          ...change,
        });
      } catch (e) {
        setNotes((n) => ({ ...n, [key]: errorText(e) }));
        return;
      }
      setFixed((f) => new Set(f).add(key));
      setNotes((n) => ({ ...n, [key]: "Fixed in a draft." }));
      onChanged?.();
      await reloadLinks();
    },
    [bridge, siteId, onChanged, reloadLinks],
  );

  const wayback = useCallback(
    async (l: Link) => {
      const key = linkKey(l);
      let copy: string;
      try {
        copy = await bridge.waybackCopy(l.url);
      } catch (e) {
        setNotes((n) => ({
          ...n,
          [key]: /not found/i.test(errorText(e)) ? "No archived copy found." : errorText(e),
        }));
        return;
      }
      await fix(l, { new: copy });
    },
    [bridge, fix],
  );

  const pick = useCallback(
    (l: Link, c: PointChoice) => {
      setPointing(null);
      if ("to" in c) return void fix(l, { to: c.to });
      const hash = l.url.indexOf("#");
      void fix(l, { new: `${hash < 0 ? l.url : l.url.slice(0, hash)}#${c.heading}` });
    },
    [fix],
  );

  const needsEntries = (links?.links ?? []).some(
    (l) => l.kind === "internal" && l.status === "broken" && !l.ignored,
  );
  useEffect(() => {
    if (!needsEntries) return;
    let live = true;
    bridge
      .getSchema(siteId)
      .then(async (sc) => {
        const lists = await Promise.all(
          sc.collections.map((c) => bridge.listEntries(siteId, c.name)),
        );
        if (live)
          setEntries(
            lists.flatMap((l, i) =>
              l.entries.map((e) => ({
                ...e,
                ref: { ...e.ref, collection: sc.collections[i].name },
              })),
            ),
          );
      })
      .catch(() => {});
    return () => {
      live = false;
    };
  }, [bridge, siteId, needsEntries, links]);
  const anchorTargets = useMemo(
    () =>
      Array.from(
        new Set(
          (links?.links ?? [])
            .filter((l) => l.status === "anchor" && l.target && !l.ignored)
            .map((l) => l.target!.path),
        ),
      ),
    [links],
  );
  useEffect(() => {
    let live = true;
    for (const path of anchorTargets) {
      const l = links?.links.find((x) => x.target?.path === path);
      if (!l?.target || headingsOf[path]) continue;
      bridge.entryHeadings(siteId, l.target).then(
        (h) => live && setHeadingsOf((m) => ({ ...m, [path]: h })),
        () => {},
      );
    }
    return () => {
      live = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bridge, siteId, anchorTargets]);

  const rowActions = (l: Link) => {
    if (fixed.has(linkKey(l))) return null;
    if (l.status === "moved" && l.to)
      return (
        <button
          type="button"
          onClick={() => void fix(l, { new: l.to })}
        >{`Update to ${l.to}`}</button>
      );
    if (l.kind === "internal" && (l.status === "broken" || (l.status === "anchor" && l.target))) {
      const hint = suggestion(l, entries, headingsOf);
      return (
        <>
          {hint && (
            <button type="button" className="pr-suggest" onClick={() => pick(l, hint.choice)}>
              {hint.label}
            </button>
          )}
          <button type="button" onClick={() => setPointing(l)}>
            Point to…
          </button>
        </>
      );
    }
    if (l.kind === "external" && l.status === "broken")
      return (
        <button
          type="button"
          disabled={!online}
          title={online ? undefined : "Asking the Wayback Machine needs a connection"}
          onClick={() => void wayback(l)}
        >
          Use Wayback copy
        </button>
      );
    return null;
  };

  const seo = useMemo(() => of(report, "seo"), [report]);
  const large = useMemo(() => of(report, "largeImage"), [report]);
  const missing = useMemo(() => of(report, "missingImage"), [report]);
  const relations = useMemo(() => of(report, "relation"), [report]);
  const validation = useMemo(() => of(report, "validation"), [report]);
  const old = useMemo(() => of(report, "draft"), [report]);
  const broken = useMemo(
    () =>
      (links?.links ?? []).filter(
        (l) => (l.status === "broken" || l.status === "anchor") && !l.ignored,
      ).length,
    [links],
  );
  const hasLinkRows =
    (links?.links ?? []).some((l) => !l.ignored) ||
    (links?.unchecked.length ?? 0) > 0 ||
    (links?.uncheckedExternal ?? 0) > 0;
  const shown: Tab =
    tab ??
    (hasLinkRows
      ? "links"
      : seo.length
        ? "seo"
        : large.length + missing.length
          ? "media"
          : relations.length
            ? "relations"
            : validation.length
              ? "validation"
              : old.length
                ? "drafts"
                : "seo");

  const discard = useCallback(
    async (d: DraftRef) => {
      setDiscarding(null);
      setDiscardError("");
      try {
        await bridge.discardDraft(siteId, d);
        onChanged?.();
      } catch (e) {
        setDiscardError(errorText(e));
      }
      setRun((n) => n + 1);
    },
    [bridge, siteId, onChanged],
  );

  const tiles: { label: string; count: number; tab: Tab }[] = [
    { label: "Broken links", count: broken, tab: "links" },
    { label: "Missing a description", count: seo.length, tab: "seo" },
    { label: "Images over 500 KB", count: large.length, tab: "media" },
    { label: "Missing images", count: missing.length, tab: "media" },
    { label: "Broken relations", count: relations.length, tab: "relations" },
    { label: "Validation issues", count: validation.length, tab: "validation" },
    { label: "Drafts older than 30 days", count: old.length, tab: "drafts" },
  ];
  const tabCount: Record<Tab, number> = {
    links: broken,
    seo: seo.length,
    media: large.length + missing.length,
    relations: relations.length,
    validation: validation.length,
    drafts: old.length,
  };
  const arrow = (e: React.KeyboardEvent, from: Tab) => {
    const step = e.key === "ArrowRight" ? 1 : e.key === "ArrowLeft" ? -1 : 0;
    if (!step) return;
    e.preventDefault();
    const next = TABS[(TABS.findIndex((t) => t.id === from) + step + TABS.length) % TABS.length].id;
    setTab(next);
    setFocusTab(next);
  };
  const open = (i: HealthIssue) =>
    i.ref && (
      <button type="button" onClick={() => onOpen(i.ref!)}>
        Open
      </button>
    );
  const list = (issues: HealthIssue[], extra?: (i: HealthIssue) => React.ReactNode) =>
    issues.map((i, n) => (
      <li key={`${i.check}-${i.file ?? i.ref?.path ?? i.draft?.name}-${n}`} className="pr-hl-row">
        <span className="pr-hl-main">
          <span className="pr-hl-title">{i.title}</span>
          <span className="pr-hl-detail">{i.detail}</span>
        </span>
        {extra?.(i)}
        <span className="pr-row-actions">
          {open(i)}
          {i.draft && (
            <button
              type="button"
              onClick={() => setDiscarding({ draft: i.draft!, title: i.title })}
            >
              Discard
            </button>
          )}
        </span>
      </li>
    ));
  const group = (
    title: string,
    issues: HealthIssue[],
    extra?: (i: HealthIssue) => React.ReactNode,
  ) =>
    issues.length > 0 && (
      <>
        <section className="pr-module pr-hl-group">
          <h2 className="pr-hl-head">
            <span
              className="pr-hl-chip"
              data-tone={title.includes("Missing") ? "bad" : "warn"}
              aria-hidden="true"
            >
              !
            </span>
            {title} <span aria-hidden="true">{issues.length}</span>
          </h2>
          <ul className="pr-hl-list" aria-label={title}>
            {list(issues, extra)}
          </ul>
        </section>
      </>
    );
  const used = (i: HealthIssue) => {
    if (!i.usedBy?.length) return null;
    const n = i.usedByCount ?? i.usedBy.length;
    return (
      <>
        <span className="pr-hl-detail">{`Used in ${n} ${n === 1 ? "entry" : "entries"}`}</span>
        {i.usedBy.map((r) => {
          const name = r.path.split("/").pop() ?? r.path;
          return (
            <button key={r.path} type="button" onClick={() => onOpen(r)}>{`Open ${name}`}</button>
          );
        })}
      </>
    );
  };
  const missingGroup = (
    <section className="pr-module pr-hl-group" data-group="images">
      <div className="pr-hl-headbar">
        <h2 className="pr-hl-head">
          <span className="pr-hl-chip" data-tone="bad" aria-hidden="true">
            !
          </span>
          Missing images <span aria-hidden="true">{missing.length}</span>
        </h2>
      </div>
      {missing.length === 0 ? (
        <p className="pr-hl-detail pr-hl-empty">No missing images.</p>
      ) : (
        <ul className="pr-hl-list" aria-label="Missing images">
          {list(missing)}
        </ul>
      )}
    </section>
  );
  const empty = (n: number) => n === 0 && report && <Notice kind="info" title="Nothing to fix" />;

  const tabBar = report && (
    <TabStrip label="Checks" choice={shown}>
      {TABS.map((t) => (
        <button
          key={t.id}
          type="button"
          role="tab"
          id={`pr-health-tab-${t.id}`}
          aria-controls="pr-health-panel"
          aria-selected={shown === t.id}
          tabIndex={shown === t.id ? 0 : -1}
          onClick={() => setTab(t.id)}
          onKeyDown={(e) => arrow(e, t.id)}
        >
          {t.label}
          {tabCount[t.id] > 0 && (
            <span className="pr-hl-count" aria-hidden="true">
              {tabCount[t.id]}
            </span>
          )}
        </button>
      ))}
    </TabStrip>
  );

  return (
    <section aria-label="Health" className="pr-health">
      <PageHeader
        title="Health"
        info={tabBar}
        actions={
          <button
            type="button"
            className="pr-primary"
            onClick={() => setRun((n) => n + 1)}
            disabled={running}
          >
            Run check
          </button>
        }
      />
      {running && <Spinner label="Checking the site" />}
      {error && (
        <Notice kind="error" title="Could not check the site">
          {error}
        </Notice>
      )}
      {discardError && (
        <Notice kind="error" title="Could not discard the draft">
          {discardError}
        </Notice>
      )}
      {report?.truncated && (
        <Notice kind="warn" title="Some results are cut off.">
          Health shows at most 500 issues per check and 5,000 entries per collection.
        </Notice>
      )}
      {report && report.skipped > 0 && (
        <Notice
          kind="info"
          title={`${report.skipped} ${report.skipped === 1 ? "entry" : "entries"} could not be read`}
        >
          Their images were not checked.
        </Notice>
      )}
      {fixed.size > 0 && <Notice kind="info" title="Fixed in a draft. Publish to apply it." />}
      {linkError && (
        <Notice kind="error" title="Could not check links">
          {linkError}
        </Notice>
      )}
      {report && (
        <div role="group" aria-label="Summary" className="pr-hl-sum">
          {tiles
            .filter(
              (t) =>
                t.count > 0 ||
                [
                  "Broken links",
                  "Missing a description",
                  "Images over 500 KB",
                  "Drafts older than 30 days",
                ].includes(t.label),
            )
            .map((t) => (
              <button
                key={t.label}
                type="button"
                className="pr-hl-tile"
                data-tone={
                  t.count === 0
                    ? "ok"
                    : t.tab === "drafts"
                      ? "plain"
                      : /Broken|Validation|Missing images/.test(t.label)
                        ? "bad"
                        : "warn"
                }
                aria-pressed={shown === t.tab}
                onClick={() => setTab(t.tab)}
              >
                <strong>{t.count}</strong> <span>{t.label}</span>
              </button>
            ))}
        </div>
      )}
      {report && (
        <>
          <div role="tabpanel" id="pr-health-panel" aria-labelledby={`pr-health-tab-${shown}`}>
            {shown === "links" && links && (
              <LinksTab
                report={links}
                onOpen={onOpen}
                onIgnore={(u, v) => void ignoreLink(u, v)}
                onRecheck={(l) => void recheckLink(l)}
                onSettings={(c) => onSettings?.(c)}
                rowActions={rowActions}
                notes={notes}
                online={online}
                now={now}
                aside={missingGroup}
              >
                <ExternalCheck
                  bridge={bridge}
                  siteId={siteId}
                  onFinished={() => void reloadLinks()}
                />
              </LinksTab>
            )}
            {shown === "seo" &&
              (seo.length ? (
                <ul className="pr-hl-list pr-module" aria-label="Missing a description">
                  {list(seo)}
                </ul>
              ) : (
                empty(0)
              ))}
            {shown === "media" &&
              (large.length + missing.length === 0 ? (
                empty(0)
              ) : (
                <>
                  {group("Images over 500 KB", large, used)}
                  {group("Missing images", missing)}
                </>
              ))}
            {shown === "validation" &&
              (validation.length ? (
                <ul className="pr-hl-list pr-module" aria-label="Validation issues">
                  {list(validation)}
                </ul>
              ) : (
                empty(0)
              ))}
            {shown === "relations" &&
              (relations.length ? (
                <ul className="pr-hl-list pr-module" aria-label="Broken relations">
                  {list(relations)}
                </ul>
              ) : (
                empty(0)
              ))}
            {shown === "drafts" &&
              (old.length ? (
                <ul className="pr-hl-list pr-module" aria-label="Old drafts">
                  {list(old)}
                </ul>
              ) : (
                empty(0)
              ))}
          </div>
        </>
      )}
      {report && (
        <p className="pr-hl-cap">
          {`Checked ${timeAgo(report.checkedAt, now())} · ${report.entries} ${report.entries === 1 ? "entry" : "entries"}${links && links.total > 0 ? ` · ${links.total.toLocaleString("en-US")} ${links.total === 1 ? "link" : "links"}` : ""}`}
        </p>
      )}
      {pointing && (
        <PointTo
          bridge={bridge}
          siteId={siteId}
          link={pointing}
          onPick={(c) => pick(pointing, c)}
          onCancel={() => setPointing(null)}
        />
      )}
      {discarding && (
        <div
          role="alertdialog"
          aria-labelledby="pr-health-discard"
          className="pr-dialog"
          onKeyDown={(e) => e.key === "Escape" && setDiscarding(null)}
        >
          <p id="pr-health-discard">
            Discard the draft {discarding.title}? Its changes are deleted for every device.
          </p>
          <button type="button" autoFocus onClick={() => setDiscarding(null)}>
            Cancel
          </button>
          <button
            type="button"
            className="pr-danger"
            onClick={() => void discard(discarding.draft)}
          >
            Discard
          </button>
        </div>
      )}
    </section>
  );
}
