import { Button, Segmented } from "@pressroom/components";
import { useState } from "react";
import type { ActivityItem } from "@pressroom/bridge";
import { groupActivity, type ActivityType } from "./homeModel";

const TYPES: { key: ActivityType; label: string }[] = [
  { key: "all", label: "All" },
  { key: "save", label: "Saved" },
  { key: "publish", label: "Published" },
  { key: "sync", label: "Synced" },
];
const VERB: Record<string, string> = {
  "site-added": "Added site",
  save: "Saved draft",
  publish: "Published",
  discard: "Discarded draft",
  sync: "Synced",
};
const time = (at: string) =>
  new Date(at).toLocaleTimeString(undefined, { hour: "numeric", minute: "2-digit" });

export interface ActivityPaneProps {
  items: ActivityItem[];
  siteName(id: string): string;
  sites: { id: string; name: string }[];
  loading: boolean;
  onOpen(item: ActivityItem): void;
}

/** The activity column: filters on top, then days with the newest first. */
export function ActivityPane({ items, siteName, sites, loading, onOpen }: ActivityPaneProps) {
  const [type, setType] = useState<ActivityType>("all");
  const [siteId, setSiteId] = useState("");
  const [days, setDays] = useState(7);
  const [open, setOpen] = useState<Set<string>>(new Set());
  // Scrolled down: the title row folds away and the filters share one row.
  const [compact, setCompact] = useState(false);
  const { days: grouped, more } = groupActivity(items, { type, siteId, days, now: new Date() });
  return (
    <aside className="hm-act ctl-panel" aria-label="Activity across sites">
      <div className="hm-bar hm-actbar" data-compact={compact || undefined}>
        <div className="hm-acthead">
          <b>Activity</b>
          <span className="hm-muted">across sites</span>
          {sites.length > 1 && (
            <label className="hm-sort">
              <span className="hm-sr">Site</span>
              <select
                className="ctl-inp"
                aria-label="Activity site"
                value={siteId}
                onChange={(e) => setSiteId(e.target.value)}
              >
                <option value="">All sites</option>
                {sites.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </select>
            </label>
          )}
        </div>
        {compact ? (
          <label className="hm-sort">
            <span className="hm-sr">Activity type</span>
            <select
              className="ctl-inp"
              aria-label="Activity type"
              value={type}
              onChange={(e) => setType(e.target.value as ActivityType)}
            >
              {TYPES.map((t) => (
                <option key={t.key} value={t.key}>
                  {t.key === "all" ? "All activity" : t.label}
                </option>
              ))}
            </select>
          </label>
        ) : (
          <Segmented
            compact
            fill
            label="Activity type"
            value={type}
            onChange={setType}
            options={TYPES.map((t) => ({ value: t.key, label: t.label }))}
          />
        )}
      </div>
      <div className="hm-scroll" onScroll={(e) => setCompact(e.currentTarget.scrollTop > 8)}>
        {loading && (
          <p className="hm-muted" role="status">
            Loading activity…
          </p>
        )}
        {!loading && items.length === 0 && (
          <div className="hm-empty">
            <h2>No activity yet</h2>
            <p>Saves, publishes and syncs from every site show up here, newest first.</p>
          </div>
        )}
        {!loading && items.length > 0 && grouped.length === 0 && (
          <p className="hm-muted hm-clear">Nothing matches these filters.</p>
        )}
        {grouped.map((d) => (
          <div key={d.id} role="list" aria-label={d.label}>
            <h3 className="hm-day">{d.label}</h3>
            {d.rows.map((r) =>
              "collapsed" in r ? (
                <div key={r.id} role="listitem" className="hm-ev grp">
                  <button
                    type="button"
                    className="hm-evbtn"
                    aria-expanded={open.has(r.id)}
                    onClick={() =>
                      setOpen((o) => {
                        const n = new Set(o);
                        if (n.has(r.id)) n.delete(r.id);
                        else n.add(r.id);
                        return n;
                      })
                    }
                  >
                    <span className="hm-tx">
                      <span>
                        <b>Synced</b> {new Set(r.collapsed.map((x) => x.siteId)).size} sites
                      </span>
                      <span className="hm-muted">
                        {r.collapsed.length} syncs{open.has(r.id) ? "" : " · press Enter to expand"}
                      </span>
                    </span>
                    <time dateTime={r.collapsed[0]!.at}>{time(r.collapsed[0]!.at)}</time>
                  </button>
                  {open.has(r.id) &&
                    r.collapsed.map((x) => (
                      <div key={x.id} className="hm-sub">
                        <span>{siteName(x.siteId)}</span>
                        <time dateTime={x.at}>{time(x.at)}</time>
                      </div>
                    ))}
                </div>
              ) : (
                <div key={r.id} role="listitem" className="hm-ev">
                  <button type="button" className="hm-evbtn" onClick={() => onOpen(r.item)}>
                    <span className="hm-tx">
                      <span>
                        <b>{VERB[r.item.kind] ?? r.item.kind}</b>
                      </span>
                      {r.item.entry && <span className="hm-mono">{r.item.entry.path}</span>}
                      <span className="hm-muted">{siteName(r.item.siteId)}</span>
                    </span>
                    <time dateTime={r.item.at}>{time(r.item.at)}</time>
                  </button>
                </div>
              ),
            )}
          </div>
        ))}
        {more && (
          <div className="hm-more">
            <Button size="small" onPress={() => setDays((n) => n + 7)}>
              Show older
            </Button>
          </div>
        )}
      </div>
    </aside>
  );
}
