import type { Bridge } from "@pressroom/bridge";
import { Service } from "../../bindings/github.com/webxsid/pressroom/core/api";
export const wailsBridge: Bridge = {
  version: () => Service.Version(),
  listSites: async () => (await Service.ListSites()).map(s => ({ id: s.id, name: s.name, repoUrl: s.repoUrl, branch: s.branch })),
};
