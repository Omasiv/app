import { useCallback, useEffect, useState } from "react";
import type { Bridge, Collection, SiteSummary } from "@omasiv/bridge";

// The sidebar's counts: drafts, conflicts and health for every site, and the entries in each
// collection of the current site.

type SiteCount = { drafts: number; conflicts: number; health: number };

export function useSiteCounts({
  bridge,
  sites,
  generation,
  refresh,
  draftCount,
  siteId,
  schemaSite,
  collections,
}: {
  bridge: Bridge;
  sites: SiteSummary[];
  generation: number;
  refresh: number;
  draftCount: number;
  siteId: string;
  schemaSite: string;
  collections: Collection[];
}) {
  // Drafts and conflicts for every site, for the sidebar's site list.
  const [counts, setCounts] = useState<Record<string, SiteCount>>({});
  useEffect(() => {
    if (sites.length === 0) return;
    let live = true;
    bridge.listSitesWithStats().then(
      (page) => {
        if (!live) return;
        const next: Record<string, SiteCount> = {};
        for (const x of page.sites)
          if (x.overview)
            next[x.site.id] = {
              drafts: x.overview.draftCount,
              conflicts: x.overview.conflictCount,
              health: x.overview.health?.issues ?? 0,
            };
        setCounts(next);
      },
      () => {},
    );
    return () => {
      live = false;
    };
  }, [bridge, sites, generation, refresh, draftCount]);

  // How many entries each collection of the current site has, for the sidebar.
  const collectionKey = collections.map((c) => c.name).join("|");
  const [entryCounts, setEntryCounts] = useState<Record<string, number>>({});
  useEffect(() => {
    if (!siteId || schemaSite !== siteId || collections.length === 0) return;
    let live = true;
    Promise.all(
      collections.map(
        async (c) => [c.name, (await bridge.listEntries(siteId, c.name)).entries.length] as const,
      ),
    ).then(
      (all) => live && setEntryCounts(Object.fromEntries(all)),
      () => {},
    );
    return () => {
      live = false;
    };
    // Once per site: the open collection keeps its own count current (onCount).
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bridge, siteId, schemaSite, collectionKey]);
  const onCount = useCallback(
    (collection: string, n: number) =>
      setEntryCounts((all) => (all[collection] === n ? all : { ...all, [collection]: n })),
    [],
  );

  return { counts, entryCounts, onCount };
}
