import { Events } from "@wailsio/runtime";
import {
  DeployHostLink as BoundDeployHostLink,
  Service,
  type DeployConnection as BoundDeployConn,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type { Bridge, CheckState, DeployConnection, DeployStatus } from "@omasiv/bridge";

// Deploy: the host connections (Netlify, Cloudflare and so on), each site's link to one, its
// deploy status and history, and the build marker.

const toDeployConn = (c: BoundDeployConn): DeployConnection => ({
  id: c.id,
  host: c.host,
  label: c.label,
  accounts: (c.accounts ?? []).map((a) => ({ id: a.id, name: a.name })),
  createdAt: String(c.createdAt),
});

export const deployBridge = {
  deployStatus: async (siteId, rev) => {
    const d = await Service.DeployStatus(siteId, rev ?? "");
    return {
      rev: d.rev,
      state: d.state as DeployStatus["state"],
      checks: (d.checks ?? []).map((c) => ({
        name: c.name,
        state: c.state as CheckState,
        ...(c.url ? { url: c.url } : {}),
        ...(c.detail ? { detail: c.detail } : {}),
        ...(c.logsId ? { logsId: c.logsId } : {}),
      })),
      ...(d.url ? { url: d.url } : {}),
      ...(d.denied?.length ? { denied: [...d.denied] } : {}),
    };
  },
  getDeployHost: async (siteId) => {
    const d = await Service.GetDeployHost(siteId);
    return {
      hosts: (d.hosts ?? []).map((h) => ({
        ...h,
        connections: (h.connections ?? []).map(toDeployConn),
      })),
      ...(d.link ? { link: { ...d.link } } : {}),
    };
  },
  saveDeployHostToken: async (host, token, account, name) =>
    toDeployConn(await Service.SaveDeployHostToken(host, token, account ?? "", name ?? "")),
  removeDeployConnection: (id) => Service.RemoveDeployConnection(id),
  listDeployHostProjects: async (host) =>
    (await Service.ListDeployHostProjects(host)).map((p) => ({ ...p })),
  linkDeployHost: (siteId, link) => Service.LinkDeployHost(siteId, new BoundDeployHostLink(link)),
  unlinkDeployHost: (siteId) => Service.UnlinkDeployHost(siteId),
  refreshDeployStatus: (siteId) => Service.RefreshDeployStatus(siteId),
  // The core's deploy watcher reads a site again while the window is shown; the event carries the site.
  // "" listens to every site.
  onDeploysChanged: (siteId, callback) =>
    Events.On("deploys-changed", (event) => {
      if (siteId === "" || event.data === siteId) callback();
    }),
  getDeployHistory: async (siteId) => {
    const h = await Service.GetDeployHistory(siteId);
    return {
      linked: h.linked,
      runs: (h.runs ?? []).map((r) => ({
        ...r,
        state: r.state as "success" | "failure" | "pending" | "neutral",
        created: String(r.created),
      })),
      ...(h.link ? { link: { ...h.link } } : {}),
      ...(h.url ? { url: h.url } : {}),
      ...(h.hostName ? { hostName: h.hostName } : {}),
      ...(h.label ? { label: h.label } : {}),
    };
  },
  deployLog: async (siteId, id) => ({ ...(await Service.DeployLog(siteId, id)) }),
  getBuildMarker: async (siteId) => ({ ...(await Service.GetBuildMarker(siteId)) }),
  saveBuildMarker: async (siteId, on) => ({ ...(await Service.SaveBuildMarker(siteId, on)) }),
} satisfies Partial<Bridge>;
