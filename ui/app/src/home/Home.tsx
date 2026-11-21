import { useDeployRefresh } from "../deploys";
import { useEffect, useMemo, useRef, useState } from "react";
import { PageHeader } from "../shell/PageHeader";
import type { ActivityItem, Bridge, SiteStats } from "@pressroom/bridge";
import { useCommands } from "@pressroom/commands";
import { useAddSite } from "../onboarding";
import { SitesPane } from "./SitesPane";
import { ActivityPane } from "./ActivityPane";
import { groupSites, lastActive, type SortKey } from "./homeModel";
import { loadPins, loadSort, loadView, savePins, saveSort, saveView } from "./homePrefs";

export interface HomeProps {
  bridge: Bridge;
  /** Bumped when something changed elsewhere, so the counts reload. */
  generation?: number;
  onOpenSite(siteId: string): void;
  onOpenActivity(item: ActivityItem): void;
  onAddSite(): void;
}

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));
const PHASES: Record<string, string> = {
  validating: "Checking access",
  cloning: "Downloading a copy",
  checking: "Checking the site",
};

/** The account-wide start: sites (cards or rows, grouped by what needs attention) beside what happened across them. */
export function Home({ bridge, generation = 0, onOpenSite, onOpenActivity, onAddSite }: HomeProps) {
  const adding = useAddSite();
  const [stats, setStats] = useState<SiteStats[] | null>(null);
  const [activity, setActivity] = useState<ActivityItem[] | null>(null);
  const [error, setError] = useState("");
  const [chosen, setChosen] = useState<"grid" | "list" | null>(loadView);
  const [sort, setSort] = useState<SortKey>(loadSort);
  const [pins, setPins] = useState<Set<string>>(() => new Set(loadPins()));
  const [query, setQuery] = useState("");
  const [tab, setTab] = useState<"sites" | "activity">("sites");
  const filterRef = useRef<HTMLInputElement>(null);

  useEffect(() => {
    let live = true;
    setError("");
    Promise.all([bridge.listSitesWithStats(), bridge.listActivity({ limit: 300 })])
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

  // Hosting projects know more than the saved status: ask them, then read the stats again.
  const anyPending = stats?.some((s) => s.overview?.deploy?.status.state === "pending") ?? false;
  useDeployRefresh(bridge, "", generation, anyPending, () => {
    bridge.listSitesWithStats().then(
      (s) => setStats(s.sites),
      () => undefined,
    );
  });

  const count = stats?.length ?? 0;
  // Up to 12 sites show as cards, more as rows, until someone picks.
  const view = chosen ?? (count > 12 ? "list" : "grid");
  const last = useMemo(() => lastActive(activity ?? []), [activity]);
  const groups = useMemo(
    () => groupSites(stats ?? [], { pins, sort, query, last }),
    [stats, pins, sort, query, last],
  );
  const nameOf = (id: string) => stats?.find((s) => s.site.id === id)?.site.name ?? id;

  const pick = (v: "grid" | "list") => {
    setChosen(v);
    saveView(v);
  };
  const pin = (id: string) =>
    setPins((p) => {
      const n = new Set(p);
      if (n.has(id)) n.delete(id);
      else n.add(id);
      savePins([...n]);
      return n;
    });
  useCommands([
    {
      id: "home.filter",
      title: "Filter sites",
      keys: "/",
      group: "Home",
      enabled: count > 6,
      run: () => filterRef.current?.focus(),
    },
  ]);

  const job =
    adding &&
    adding.job.status !== "idle" &&
    adding.job.status !== "cancelled" &&
    adding.job.status !== "done"
      ? adding.job
      : null;

  return (
    <section aria-labelledby="pr-home-title" className="pr-home">
      <PageHeader
        title={<span id="pr-home-title">Sites</span>}
        info={stats && <span className="pr-count-pill">{stats.length}</span>}
        actions={
          <>
            <span className="pr-seg" role="group" aria-label="Layout">
              <button
                type="button"
                aria-pressed={view === "grid"}
                aria-label="Cards"
                title="Cards"
                onClick={() => pick("grid")}
              >
                <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
                  <path
                    d="M2 2h5v5H2zM9 2h5v5H9zM2 9h5v5H2zM9 9h5v5H9z"
                    fill="none"
                    stroke="currentColor"
                  />
                </svg>
              </button>
              <button
                type="button"
                aria-pressed={view === "list"}
                aria-label="Rows"
                title="Rows"
                onClick={() => pick("list")}
              >
                <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
                  <path d="M2 4h12M2 8h12M2 12h12" stroke="currentColor" />
                </svg>
              </button>
            </span>
            <button type="button" className="pr-primary" onClick={onAddSite}>
              Add site
            </button>
          </>
        }
      />
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {stats && stats.length === 0 && !job ? (
        <section className="hm-none ctl-panel">
          <h2>No sites yet</h2>
          <p>
            A site is a git repository of Markdown files. Add one you already have, or start a new
            one. Library and Reader work without a site.
          </p>
          <button type="button" className="ctl-cta" onClick={onAddSite}>
            Add a site
          </button>
        </section>
      ) : (
        <>
          <div className="hm-tabs pr-seg" role="group" aria-label="Show">
            <button type="button" aria-pressed={tab === "sites"} onClick={() => setTab("sites")}>
              Sites
            </button>
            <button
              type="button"
              aria-pressed={tab === "activity"}
              onClick={() => setTab("activity")}
            >
              Activity
            </button>
          </div>
          <div className={`hm hm-on-${tab}`}>
            <SitesPane
              groups={groups}
              total={count}
              view={view}
              pins={pins}
              last={last}
              sort={sort}
              query={query}
              loading={stats === null && !error}
              filterRef={filterRef}
              adding={
                job
                  ? {
                      label: job.label,
                      running: job.status === "running",
                      phase: PHASES[job.phase] ?? "Adding it to the app",
                      failure: job.failure?.title,
                      onOpen: adding!.open,
                      onCancel: adding!.cancel,
                      onDismiss: adding!.reset,
                    }
                  : null
              }
              onQuery={setQuery}
              onSort={(s) => {
                setSort(s);
                saveSort(s);
              }}
              onOpen={onOpenSite}
              onPin={pin}
            />
            <ActivityPane
              items={activity ?? []}
              loading={activity === null && !error}
              siteName={nameOf}
              sites={(stats ?? []).map((s) => ({ id: s.site.id, name: s.site.name }))}
              onOpen={onOpenActivity}
            />
          </div>
        </>
      )}
    </section>
  );
}
