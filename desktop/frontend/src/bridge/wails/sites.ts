import { Events } from "@wailsio/runtime";
import {
  AddSiteRequest as BoundAddSiteRequest,
  Service,
  type SiteSummary as BoundSite,
} from "../../../bindings/github.com/omasiv/app/core/api";
import type {
  Bridge,
  CheckState,
  CloneProgress,
  DeployStatus,
  SaveHistory,
  SiteSummary,
} from "@omasiv/bridge";

// Sites: the list, adding and removing them (remote or local folder), icons, sync and per-site
// settings that are not content, feed or cross-post.

export const toSite = (s: BoundSite): SiteSummary => ({
  id: s.id,
  name: s.name,
  ...(s.icon ? { icon: s.icon } : {}),
  host: s.host,
  repoUrl: s.repoUrl,
  branch: s.branch,
  lastSync: s.lastSync,
  ...(s.accountId ? { accountId: s.accountId } : {}),
  ...(s.held ? { held: s.held } : {}),
  ...(s.atprotoDid ? { atprotoDid: s.atprotoDid } : {}),
  ...(s.fediverseAcct ? { fediverseAcct: s.fediverseAcct } : {}),
  ...(s.micropubEndpoint ? { micropubEndpoint: s.micropubEndpoint } : {}),
  ...(s.devtoOn ? { devtoOn: true } : {}),
  ...(s.devtoAccount ? { devtoAccount: s.devtoAccount } : {}),
  ...(s.blueskyDid ? { blueskyDid: s.blueskyDid } : {}),
  ...(s.root ? { root: s.root } : {}),
  ...(s.liveUrl ? { liveUrl: s.liveUrl } : {}),
  ...(s.kind === "local" ? { kind: "local" as const } : {}),
  ...(s.folder ? { folder: s.folder } : {}),
  ...(s.repoDir ? { repoDir: s.repoDir } : {}),
  ...(s.signCommits ? { signCommits: true } : {}),
  ...(s.unavailable ? { unavailable: s.unavailable } : {}),
  saveHistory: (s.saveHistory === "squash" ? "squash" : "each") as SaveHistory,
  ...(s.storageBindings && Object.keys(s.storageBindings).length
    ? { storageBindings: { ...s.storageBindings } as Record<string, string> }
    : {}),
});

export const sitesBridge = {
  siteOverview: async (siteId) => {
    const result = await Service.SiteOverview(siteId);
    return {
      ...result,
      health: result.health
        ? { ...result.health, checkedAt: String(result.health.checkedAt) }
        : null,
      deploy: result.deploy
        ? {
            checkedAt: String(result.deploy.checkedAt),
            status: {
              ...result.deploy.status,
              state: result.deploy.status.state as DeployStatus["state"],
              checks: (result.deploy.status.checks ?? []).map((check) => ({
                ...check,
                state: check.state as CheckState,
              })),
              denied: result.deploy.status.denied ?? [],
            },
          }
        : null,
    };
  },
  addSiteTracked: async (request, signal) => {
    if (signal?.aborted) throw new DOMException("Adding site cancelled", "AbortError");
    const pending = Service.AddSiteTracked(new BoundAddSiteRequest(request));
    const abort = () => pending.cancel();
    signal?.addEventListener("abort", abort, { once: true });
    try {
      return toSite(await pending);
    } finally {
      signal?.removeEventListener("abort", abort);
    }
  },
  onCloneProgress: (operationId, callback) =>
    Events.On("clone-progress", (event) => {
      const progress = event.data as CloneProgress;
      if (progress.operationId === operationId) callback(progress);
    }),
  listSites: async () => (await Service.ListSites()).map(toSite),
  listSitesWithStats: async () => {
    const page = await Service.ListSitesWithStats();
    return {
      sites: (page.sites ?? []).map((item) => ({
        site: toSite(item.site),
        overview: item.overview
          ? {
              ...item.overview,
              health: item.overview.health
                ? { ...item.overview.health, checkedAt: String(item.overview.health.checkedAt) }
                : null,
              deploy: item.overview.deploy
                ? {
                    checkedAt: String(item.overview.deploy.checkedAt),
                    status: {
                      ...item.overview.deploy.status,
                      state: item.overview.deploy.status.state as DeployStatus["state"],
                      checks: (item.overview.deploy.status.checks ?? []).map((check) => ({
                        ...check,
                        state: check.state as CheckState,
                      })),
                      denied: item.overview.deploy.status.denied ?? [],
                    },
                  }
                : null,
            }
          : null,
        unavailable: item.unavailable,
      })),
    };
  },
  addSite: async (repoUrl, branch, accountId, root) =>
    toSite(await Service.AddSite(repoUrl, branch, accountId ?? "", root ?? "")),
  setSiteName: (siteId, name) => Service.SetSiteName(siteId, name),
  refreshSiteIcon: async (siteId) => toSite(await Service.RefreshSiteIcon(siteId)),
  findSiteIcons: async (siteId) =>
    (await Service.FindSiteIcons(siteId)).map((i) => ({
      url: i.url,
      type: i.type,
      size: i.size,
      tooLarge: i.tooLarge,
      data: i.data,
    })),
  setSiteIcon: async (siteId, icon) => toSite(await Service.SetSiteIcon(siteId, icon)),
  probeLocalFolder: async (folder) => {
    const f = await Service.ProbeLocalFolder(folder);
    return {
      repoDir: f.repoDir,
      root: f.root,
      branch: f.branch,
      branches: f.branches ?? [],
      detached: f.detached,
      bare: f.bare,
      shallow: f.shallow,
      inProgress: f.inProgress,
      unsupported: f.unsupported ?? [],
      signing: f.signing,
      name: f.name,
      email: f.email,
    };
  },
  addLocalSite: async (folder, branch, signCommits) =>
    toSite(await Service.AddLocalSite(folder, branch, signCommits)),
  setSiteSignCommits: (siteId, on) => Service.SetSiteSignCommits(siteId, on),
  setLocalSiteBranch: (siteId, branch) => Service.SetLocalSiteBranch(siteId, branch),
  relocateLocalSite: async (siteId, folder) =>
    toSite(await Service.RelocateLocalSite(siteId, folder)),
  listRepositories: async (accountId) => {
    const r = await Service.ListRepositories(accountId);
    return {
      repositories: (r.repositories ?? []).map((x) => ({
        fullName: x.fullName,
        cloneUrl: x.cloneUrl,
        htmlUrl: x.htmlUrl,
        defaultBranch: x.defaultBranch,
        private: x.private,
        archived: x.archived,
        canPush: x.canPush,
        added: x.added,
      })),
      installUrl: r.installUrl,
      truncated: r.truncated,
    };
  },
  remoteInfo: async (repoUrl, accountId) => {
    const r = await Service.RemoteInfo(repoUrl, accountId ?? "");
    return { defaultBranch: r.defaultBranch, branches: [...(r.branches ?? [])] };
  },
  sync: async (siteId) => {
    const r = await Service.Sync(siteId);
    return {
      site: toSite(r.site),
      mainRev: r.mainRev,
      published: [...(r.published ?? [])],
      pushed: [...(r.pushed ?? [])],
      blocked: (r.blocked ?? []).map((b) => ({ draft: b.draft, message: b.message })),
    };
  },
  removeSite: (siteId) => Service.RemoveSite(siteId),
  setSaveHistory: (siteId, mode) => Service.SetSaveHistory(siteId, mode),
  setLiveUrl: (siteId, address) => Service.SetLiveURL(siteId, address),
} satisfies Partial<Bridge>;
