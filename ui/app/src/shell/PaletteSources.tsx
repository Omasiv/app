import { useEffect, useMemo, useRef } from "react";
import type { Bridge, Collection, SiteSummary } from "@pressroom/bridge";
import { usePaletteSource, type PaletteItem, type PaletteSource } from "@pressroom/palette";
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
export function PaletteSources({ bridge, sites, siteId, collections, syncedAt, go, selectSite }: PaletteSourcesProps) {
  // Entry titles, read the first time they're searched and kept until a sync or site change.
  const cache = useRef<Promise<PaletteItem[]> | null>(null);
  useEffect(() => {
    cache.current = null;
  }, [bridge, siteId, collections, syncedAt]);

  const entries = useMemo<PaletteSource>(
    () => ({
      id: "entries",
      title: "Entries",
      limit: 6,
      items: () => {
        cache.current ??= Promise.all(
          collections.map((c) =>
            bridge.listEntries(siteId, c.name).then(
              (list) =>
                list.entries.map<PaletteItem>((e) => ({
                  id: `${c.name}/${e.ref.path}`,
                  title: e.title || e.slug,
                  subtitle: c.label || c.name,
                  badge: e.hasDraft ? { state: "draft", label: "Draft" } : { state: "published", label: "Published" },
                  run: () => go({ kind: "entry", siteId, ref: e.ref }),
                })),
              () => [],
            ),
          ),
        ).then((all) => all.flat());
        return cache.current;
      },
    }),
    [bridge, siteId, collections, go],
  );
  const places = useMemo<PaletteSource>(
    () => ({
      id: "goto",
      title: "Go to",
      emptyQuery: true,
      items: siteId
        ? [
            { id: "drafts", title: "Drafts", run: () => go({ kind: "drafts", siteId }) },
            { id: "health", title: "Health", run: () => go({ kind: "health", siteId }) },
            { id: "library", title: "Library", run: () => go({ kind: "library", siteId }) },
            { id: "settings", title: "Settings", run: () => go({ kind: "settings", siteId, tab: "site" }) },
          ]
        : [],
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
      items: sites.map((s) => ({ id: s.id, title: s.name, subtitle: s.id === siteId ? "Current site" : s.host, run: () => selectSite(s.id) })),
    }),
    [sites, siteId, selectSite],
  );

  usePaletteSource(entries);
  usePaletteSource(places);
  usePaletteSource(siteList);
  return null;
}
