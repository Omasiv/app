import type { Bridge, EntryRef } from "@pressroom/bridge";
import type { PaletteSource } from "@pressroom/palette";

export interface SearchNavigation {
  openEntry(siteId: string, ref: EntryRef): void;
  openSite(siteId: string): void;
  openTag(siteId: string, collection: string, field: string, term: string): void;
}

/** Builds reusable, pre-ranked sources for the command palette. */
export function globalSearchSources(
  bridge: Bridge,
  navigation: SearchNavigation,
  siteId?: string,
): PaletteSource[] {
  const entries: PaletteSource = {
    id: "entries",
    title: "Entries",
    limit: 6,
    ranked: true,
    items: async (text) => {
      const result = await bridge.searchAll({ text, siteId, kinds: ["entry"] });
      const notice = result.coverage.some((coverage) => !coverage.complete)
        ? [
            {
              id: "coverage",
              title: "Some sites could not be fully searched",
              status: true,
              run: () => {},
            },
          ]
        : [];
      return [
        ...notice,
        ...result.hits.flatMap((hit) =>
          hit.entry
            ? [
                {
                  id: `${hit.siteId}/${hit.entry.path}`,
                  title: hit.title,
                  subtitle: hit.snippet,
                  badge: hit.draft
                    ? { state: "draft" as const, label: "Draft" }
                    : { state: "published" as const, label: "Published" },
                  runImmediately: true,
                  run: () => navigation.openEntry(hit.siteId, hit.entry!),
                },
              ]
            : [],
        ),
      ];
    },
  };
  const tags: PaletteSource = {
    id: "global-tags",
    title: "Tags",
    prefix: "#",
    limit: 8,
    ranked: true,
    items: async (text) => {
      const result = await bridge.searchAll({ text, siteId, kinds: ["tag"] });
      const notice = result.coverage.some((coverage) => !coverage.complete)
        ? [
            {
              id: "coverage",
              title: "Some sites could not be fully searched",
              status: true,
              run: () => {},
            },
          ]
        : [];
      return [
        ...notice,
        ...result.hits.map((hit) => ({
          id: `${hit.siteId}/${hit.collection}/${hit.field}/${hit.title}`,
          title: hit.title,
          subtitle: hit.collection,
          runImmediately: true,
          run: () =>
            navigation.openTag(hit.siteId, hit.collection ?? "", hit.field ?? "", hit.title),
        })),
      ];
    },
  };
  const sites: PaletteSource = {
    id: "global-sites",
    title: "Sites",
    prefix: "@",
    limit: 8,
    ranked: true,
    items: async (text) => {
      const result = await bridge.searchAll({ text, kinds: ["site"] });
      return result.hits.map((hit) => ({
        id: hit.siteId,
        title: hit.title,
        runImmediately: true,
        run: () => navigation.openSite(hit.siteId),
      }));
    },
  };
  return [entries, tags, sites];
}
