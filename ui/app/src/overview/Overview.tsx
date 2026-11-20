import { useCallback, useEffect, useState } from "react";
import type { ActivityItem, Bridge, SiteOverview, SiteSummary } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { ActivityCard } from "../home/ActivityCard";
import { OverviewCard } from "./OverviewCard";

export interface OverviewProps {
  bridge: Bridge;
  site: SiteSummary;
  /** Changes after each background sync: the numbers reload. */
  generation?: number;
  onOpenDrafts(): void;
  onOpenHealth(): void;
  onOpenActivity(item: ActivityItem): void;
}

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

/** One site at a glance: drafts, conflicts, health, the last deploy, and what happened lately. */
export function Overview({ bridge, site, generation = 0, onOpenDrafts, onOpenHealth, onOpenActivity }: OverviewProps) {
  const [overview, setOverview] = useState<SiteOverview | undefined>();
  const [activity, setActivity] = useState<ActivityItem[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [reload, setReload] = useState(0);

  const load = useCallback(() => setReload((n) => n + 1), []);
  useEffect(() => {
    let live = true;
    setLoading(true);
    setError("");
    Promise.all([bridge.siteOverview(site.id), bridge.listActivity({ siteId: site.id, limit: 10 })]).then(
      ([o, a]) => {
        if (!live) return;
        setOverview(o);
        setActivity(a.items);
        setLoading(false);
      },
      (e) => {
        if (!live) return;
        setError(message(e));
        setLoading(false);
      },
    );
    return () => {
      live = false;
    };
  }, [bridge, site.id, generation, reload]);

  return (
    <section aria-labelledby="pr-overview-title" className="pr-home">
      <PageHeader title={<span id="pr-overview-title">Overview</span>} info={<span className="pr-header-note">{site.name}</span>} />
      <OverviewCard
        overview={overview} loading={loading} error={error} onRefresh={load}
        onOpenDrafts={onOpenDrafts} onOpenConflicts={onOpenDrafts} onOpenHealth={onOpenHealth}
      />
      <ActivityCard title={`Activity in ${site.name}`} items={activity} onOpen={onOpenActivity} />
    </section>
  );
}
