import { Button, Notice, PlusIcon, Segmented } from "@omasiv/components";
import { useDeployRefresh } from "../deploys";
import { useEffect, useMemo, useRef, useState } from "react";
import { PageHeader } from "../shell/PageHeader";
import type { ActivityItem, Bridge, SiteStats } from "@omasiv/bridge";
import { useCommands } from "@omasiv/commands";
import { useAddSite } from "../onboarding";
import { SitesPane } from "./SitesPane";
import { ActivityPane } from "./ActivityPane";
import { groupSites, lastActive, type SortKey } from "./homeModel";
import { loadPins, loadSort, savePins, saveSort } from "./homePrefs";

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

  // Hosting projects know more than the saved status: ask them, then read the stats again. The core
  // asks again while a build runs and says so, for every site.
  useDeployRefresh(bridge, "", generation, () => {
    bridge.listSitesWithStats().then(
      (s) => setStats(s.sites),
      () => undefined,
    );
  });

  const count = stats?.length ?? 0;
  const last = useMemo(() => lastActive(activity ?? []), [activity]);
  const groups = useMemo(
    () => groupSites(stats ?? [], { pins, sort, query, last }),
    [stats, pins, sort, query, last],
  );
  const nameOf = (id: string) => stats?.find((s) => s.site.id === id)?.site.name ?? id;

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
            <Button variant="primary" size="pill" icon={<PlusIcon size={14} />} onPress={onAddSite}>
              Add site
            </Button>
          </>
        }
      />
      {error && <Notice kind="error">{error}</Notice>}
      {stats && stats.length === 0 && !job ? (
        <section className="pr-start" aria-labelledby="pr-start-title">
          <h2 id="pr-start-title">No sites yet</h2>
          <p>
            A site is a git repository of Markdown files. Add one you already have, or start a new
            one. Library and Reader work without a site.
          </p>
          <div>
            <Button variant="primary" onPress={onAddSite}>
              Add a site
            </Button>
          </div>
        </section>
      ) : (
        <>
          <div className="hm-tabs">
            <Segmented
              compact
              label="Show"
              value={tab}
              onChange={setTab}
              options={[
                { value: "sites", label: "Sites" },
                { value: "activity", label: "Activity" },
              ]}
            />
          </div>
          <div className={`hm hm-on-${tab}`}>
            <SitesPane
              groups={groups}
              total={count}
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
