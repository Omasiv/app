import { useEffect, useState } from "react";
import { PageHeader } from "../shell/PageHeader";
import { Badge, Card } from "@pressroom/components";
import type { ActivityItem, Bridge, SiteStats } from "@pressroom/bridge";
import { ActivityCard } from "./ActivityCard";
import { useAddSite } from "../onboarding";

export interface HomeProps {
  bridge: Bridge;
  /** Bumped when something changed elsewhere, so the counts reload. */
  generation?: number;
  onOpenSite(siteId: string): void;
  onOpenActivity(item: ActivityItem): void;
  onAddSite(): void;
}

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

/** The account-wide start: every site with its counts, then what happened across them. */
export function Home({ bridge, generation = 0, onOpenSite, onOpenActivity, onAddSite }: HomeProps) {
  const adding = useAddSite();
  const [stats, setStats] = useState<SiteStats[] | null>(null);
  const [activity, setActivity] = useState<ActivityItem[]>([]);
  const [error, setError] = useState("");
  const [view, setView] = useState<"grid" | "list">("grid");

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
      <PageHeader
        title={<span id="pr-home-title">Sites</span>}
        info={stats && <span className="pr-count-pill">{stats.length}</span>}
        actions={
          <>
            <span className="pr-seg" role="group" aria-label="Layout">
              <button type="button" aria-pressed={view === "grid"} aria-label="Grid" title="Grid" onClick={() => setView("grid")}>
                <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M2 2h5v5H2zM9 2h5v5H9zM2 9h5v5H2zM9 9h5v5H9z" fill="none" stroke="currentColor" /></svg>
              </button>
              <button type="button" aria-pressed={view === "list"} aria-label="List" title="List" onClick={() => setView("list")}>
                <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true"><path d="M2 4h12M2 8h12M2 12h12" stroke="currentColor" /></svg>
              </button>
            </span>
            <button type="button" className="pr-primary" onClick={onAddSite}>Add site</button>
          </>
        }
      />
      {error && <p role="alert" className="pr-error">{error}</p>}
      {stats === null && !error && <p role="status" className="pr-status">Loading sites…</p>}
      <div className="pr-home-body">
      {stats && (
        <ul className={`pr-site-cards${view === "list" ? " pr-site-cards-list" : ""}`}>
          {adding && adding.job.status !== "idle" && adding.job.status !== "cancelled" && adding.job.status !== "done" && (
            <li key="adding">
              <Card>
                <button type="button" className="pr-site-open" onClick={adding.open}>
                  <span className="pr-site-tile as-tile-busy" aria-hidden="true">{adding.job.label.slice(0, 2)}</span>
                  <span className="pr-site-title">{adding.job.label}</span>
                </button>
                {adding.job.status === "running" ? (
                  <p className="pr-status" role="status"><span className="as-bar" aria-hidden="true" /> {adding.job.phase === "validating" ? "Checking access" : adding.job.phase === "cloning" ? "Downloading a copy" : adding.job.phase === "checking" ? "Checking the site" : "Adding it to the app"}</p>
                ) : (
                  <p role="alert" className="pr-status">{adding.job.failure?.title ?? "Couldn't add the site"}</p>
                )}
                <div className="pr-row">
                  {adding.job.status === "running" ? <button type="button" onClick={adding.cancel}>Cancel</button> : <button type="button" onClick={adding.reset}>Dismiss</button>}
                </div>
              </Card>
            </li>
          )}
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
      <aside className="pr-home-side" aria-label="Activity">
        <ActivityCard title="Activity across sites" items={activity} siteName={nameOf} onOpen={onOpenActivity} />
      </aside>
      </div>
    </section>
  );
}
