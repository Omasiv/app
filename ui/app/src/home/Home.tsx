import { useEffect, useState } from "react";
import { Badge, Button, Card } from "@pressroom/components";
import type { ActivityItem, Bridge, SiteStats } from "@pressroom/bridge";
import { timeAgo } from "../drafts";

export interface HomeProps {
  bridge: Bridge;
  /** Bumped when something changed elsewhere, so the counts reload. */
  generation?: number;
  onOpenSite(siteId: string): void;
  onOpenActivity(item: ActivityItem): void;
  onAddSite(): void;
}

const activityLabels: Record<string, string> = {
  "site-added": "Added site", save: "Saved draft", publish: "Published", discard: "Discarded draft", sync: "Synced",
};

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

/** The account-wide start: every site with its counts, then what happened across them. */
export function Home({ bridge, generation = 0, onOpenSite, onOpenActivity, onAddSite }: HomeProps) {
  const [stats, setStats] = useState<SiteStats[] | null>(null);
  const [activity, setActivity] = useState<ActivityItem[]>([]);
  const [error, setError] = useState("");

  useEffect(() => {
    let live = true;
    setError("");
    Promise.all([bridge.listSitesWithStats(), bridge.listActivity({ limit: 10 })])
      .then(([s, a]) => {
        if (!live) return;
        setStats(s.sites);
        setActivity(a.items);
      })
      .catch((e) => live && setError(message(e)));
    return () => {
      live = false;
    };
  }, [bridge, generation]);

  const nameOf = (id: string) => stats?.find((s) => s.site.id === id)?.site.name ?? id;

  return (
    <section aria-labelledby="pr-home-title" className="pr-home">
      <div className="pr-row pr-list-head">
        <h1 id="pr-home-title">Sites</h1>
        <Button variant="primary" onPress={onAddSite}>Add site</Button>
      </div>
      {error && <p role="alert" className="pr-error">{error}</p>}
      {stats === null && !error && <p role="status" className="pr-status">Loading sites…</p>}
      {stats && (
        <ul className="pr-site-cards">
          {stats.map(({ site, overview, unavailable }) => (
            <li key={site.id}>
              <Card>
                <button type="button" className="pr-site-open" onClick={() => onOpenSite(site.id)}>
                  <span className="pr-site-tile" aria-hidden="true">{site.name.slice(0, 2)}</span>
                  <span className="pr-site-title">{site.name}</span>
                </button>
                <p className="pr-path">{site.repoUrl.replace(/^https?:\/\//, "").replace(/\.git$/, "")}</p>
                {overview ? (
                  <dl className="pr-stats">
                    <div><dd>{overview.draftCount}</dd><dt>Drafts</dt></div>
                    <div><dd>{overview.conflictCount}</dd><dt>Conflicts</dt></div>
                    <div><dd>{overview.health ? overview.health.issues : "–"}</dd><dt>Health</dt></div>
                  </dl>
                ) : (
                  <p className="pr-status">{unavailable || "Counts unavailable"}</p>
                )}
                <div className="pr-row">
                  {overview && overview.conflictCount > 0 && <Badge state="error">Conflict</Badge>}
                  {overview?.deploy?.status.state === "failure" && <Badge state="error">Deploy failed</Badge>}
                  {overview && overview.draftCount > 0 && <Badge state="draft">{overview.draftCount} drafts</Badge>}
                </div>
              </Card>
            </li>
          ))}
        </ul>
      )}
      <Card>
        <h2 className="pr-home-heading">Activity across sites</h2>
        {activity.length === 0 ? (
          <p className="pr-status">Nothing yet. Saves and publishes show up here.</p>
        ) : (
          <ul className="pr-activity">
            {activity.map((item) => (
              <li key={item.id}>
                <button type="button" onClick={() => onOpenActivity(item)}>
                  <b>{item.entry?.path ?? activityLabels[item.kind] ?? item.kind}</b>
                  <span className="pr-status"> {activityLabels[item.kind] ?? item.kind} on {nameOf(item.siteId)}</span>
                  <time dateTime={item.at}>{timeAgo(item.at, Date.now())}</time>
                </button>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </section>
  );
}
