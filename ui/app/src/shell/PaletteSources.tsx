import { useMemo } from "react";
import type { Bridge, Collection, SiteSummary } from "@pressroom/bridge";
import { usePaletteSource, type PaletteSource } from "@pressroom/palette";
import { globalSearchSources } from "../activity";
import type { Screen } from "./nav";

export interface PaletteSourcesProps {
  bridge: Bridge;
  sites: SiteSummary[];
  siteId: string;
  collections: Collection[];
  /** Bumped after each sync, so entry titles are read again. */
  syncedAt: number;
  go(screen: Screen): void;
  selectSite(id: string): void;
}

/** The app's palette groups: entries of the current site, places, sites. */
export function PaletteSources({ bridge, sites, siteId, go, selectSite }: PaletteSourcesProps) {
  const places = useMemo<PaletteSource>(
    () => ({
      id: "goto",
      title: "Go to",
      emptyQuery: true,
      items: [
        { id: "library", title: "Library", run: () => go({ kind: "library" }) },
        { id: "reader", title: "Reader", run: () => go({ kind: "reader" }) },
        { id: "explore", title: "Explore feeds", run: () => go({ kind: "explore" }) },
        ...(siteId
          ? [
              { id: "drafts", title: "Drafts", run: () => go({ kind: "drafts", siteId }) },
              { id: "health", title: "Health", run: () => go({ kind: "health", siteId }) },
              { id: "deploys", title: "Deploys", run: () => go({ kind: "deploys", siteId }) },
              {
                id: "settings",
                title: "Settings",
                run: () => go({ kind: "settings", siteId, tab: "general" }),
              },
            ]
          : []),
      ],
    }),
    [siteId, go],
  );
  const siteList = useMemo<PaletteSource>(
    () => ({
      id: "sites",
      title: "Sites",
      prefix: "@",
      emptyQuery: true,
      limit: 8,
      items: sites.map((s) => ({
        id: s.id,
        title: s.name,
        subtitle: s.id === siteId ? "Current site" : s.host,
        run: () => selectSite(s.id),
      })),
    }),
    [sites, siteId, selectSite],
  );

  const global = useMemo(
    () =>
      globalSearchSources(bridge, {
        openEntry: (id, ref) => go({ kind: "entry", siteId: id, ref }),
        openSite: selectSite,
        openTag: (id, collection, field, value) =>
          go({ kind: "collection", siteId: id, collection, term: { field, value } }),
      }),
    [bridge, go, selectSite],
  );
  usePaletteSource(global[0]);
  usePaletteSource(global[1]);
  usePaletteSource(places);
  usePaletteSource(siteList);
  return null;
}
