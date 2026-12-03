import {
  ActivityQuery as BoundActivityQuery,
  SearchQuery as BoundSearchQuery,
  Service,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge, SearchHit } from "@omasiv/bridge";

// Activity feed and search across every site.

export const searchBridge = {
  listActivity: async (query) => {
    const page = await Service.ListActivity(new BoundActivityQuery(query));
    return {
      ...page,
      items: (page.items ?? []).map((item) => ({
        ...item,
        at: String(item.at),
        entry: item.entry ?? undefined,
      })),
    };
  },
  searchAll: async (query) => {
    const page = await Service.SearchAll(new BoundSearchQuery(query));
    return {
      hits: (page.hits ?? []).map((hit) => ({
        ...hit,
        kind: hit.kind as SearchHit["kind"],
        entry: hit.entry ?? undefined,
      })),
      coverage: page.coverage ?? [],
    };
  },
} satisfies Partial<Bridge>;
