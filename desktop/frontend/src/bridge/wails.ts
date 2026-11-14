import type { Bridge, SiteSummary } from "@pressroom/bridge";
import { Service } from "../../bindings/github.com/webxsid/pressroom/core/api";
import type { SiteSummary as BoundSite } from "../../bindings/github.com/webxsid/pressroom/core/api";

// Copy to a plain object so ui/* never sees Wails-generated classes.
const toSite = (s: BoundSite): SiteSummary => ({
  id: s.id, name: s.name, host: s.host, repoUrl: s.repoUrl, branch: s.branch, lastSync: s.lastSync,
});

export const wailsBridge: Bridge = {
  version: () => Service.Version(),
  listSites: async () => (await Service.ListSites()).map(toSite),
  addSite: async (repoUrl, branch) => toSite(await Service.AddSite(repoUrl, branch)),
  sync: async (siteId) => {
    const r = await Service.Sync(siteId);
    return { site: toSite(r.site), mainRev: r.mainRev };
  },
};
