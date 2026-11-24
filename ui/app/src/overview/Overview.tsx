import { IconButton } from "@pressroom/components";
import { useDeployRefresh } from "../deploys";
import { useCallback, useEffect, useRef, useState } from "react";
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
export function Overview({
  bridge,
  site,
  generation = 0,
  onOpenDrafts,
  onOpenHealth,
  onOpenActivity,
}: OverviewProps) {
  const [overview, setOverview] = useState<SiteOverview | undefined>();
  const [activity, setActivity] = useState<ActivityItem[]>([]);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(true);
  const [reload, setReload] = useState(0);

  // The skeleton is for the first load of a site. After that the numbers stay on screen while they
  // refresh behind them, so a background check or a sync doesn't blink the page.
  const loadedFor = useRef<string | null>(null);

  const load = useCallback(() => setReload((n) => n + 1), []);
  useEffect(() => {
    let live = true;
    if (loadedFor.current !== site.id) {
      setLoading(true);
      setOverview(undefined);
    }
    setError("");
    Promise.all([
      bridge.siteOverview(site.id),
      bridge.listActivity({ siteId: site.id, limit: 10 }),
    ]).then(
      ([o, a]) => {
        if (!live) return;
        loadedFor.current = site.id;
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

  useDeployRefresh(bridge, site.id, generation, overview?.deploy?.status.state === "pending", load);

  return (
    <section aria-labelledby="pr-overview-title" className="pr-home pr-overview">
      <PageHeader
        title={<span id="pr-overview-title">Overview</span>}
        actions={
          <IconButton
            label="Refresh status"
            title="Refresh status"
            disabled={loading}
            onPress={load}
          >
            <svg viewBox="0 0 24 24" aria-hidden="true" className="pr-refresh-icon">
              <path d="M20 12a8 8 0 0 1-14.3 4.9M4 12a8 8 0 0 1 14.3-4.9M18.5 3v4.5H14M5.5 21v-4.5H10" />
            </svg>
          </IconButton>
        }
      />
      <OverviewCard
        overview={overview}
        loading={loading}
        error={error}
        onOpenDrafts={onOpenDrafts}
        onOpenConflicts={onOpenDrafts}
        onOpenHealth={onOpenHealth}
      />
      <ActivityCard title={`Activity in ${site.name}`} items={activity} onOpen={onOpenActivity} />
    </section>
  );
}
