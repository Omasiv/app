import { useSyncExternalStore } from "react";
import type {
  ActivityPage,
  ActivityQuery,
  Bridge,
  DeployHistory,
  SiteStatsPage,
} from "@pressroom/bridge";
import { setSimulatedOffline } from "../sync/useOnline";

/** Debug builds: states to pretend the app is in. Held in memory, never saved. */
export interface Simulation {
  offline: boolean;
  /** Every call waits this many ms before it runs (0 = off, -1 = never answers): to see loading states. */
  delay: number;
  /** Which lists answer as empty. */
  empty: {
    entries: boolean;
    drafts: boolean;
    saved: boolean;
    feeds: boolean;
    home: boolean;
    deploys: boolean;
  };
  /** The next Add site fails like this ("" = works). */
  failAdd: "" | "offline" | "not-installed" | "auth" | "folder" | "other";
}

const initial: Simulation = {
  offline: false,
  delay: 0,
  empty: { entries: false, drafts: false, saved: false, feeds: false, home: false, deploys: false },
  failAdd: "",
};

let state = initial;
const listeners = new Set<() => void>();
const emit = () => listeners.forEach((l) => l());

export const simulation = () => state;
export function simulate(patch: Partial<Simulation>) {
  state = { ...state, ...patch };
  if (patch.offline !== undefined) setSimulatedOffline(patch.offline);
  emit();
}
export const resetSimulation = () => simulate({ ...initial, empty: { ...initial.empty } });
export const useSimulation = (): Simulation =>
  useSyncExternalStore(
    (l) => {
      listeners.add(l);
      return () => listeners.delete(l);
    },
    () => state,
  );

/** What needs the network: refused with the core's offline tag while offline is simulated. */
const NETWORK = new Set([
  "sync",
  "listRepositories",
  "remoteInfo",
  "addSiteTracked",
  "addSite",
  "startSignIn",
  "waitSignIn",
  "addAccount",
  "publish",
  "pushHeld",
  "checkLinks",
  "startExternalCheck",
  "checkFeedLive",
  "discoverFeeds",
  "subscribe",
  "followFeeds",
  "refreshFeeds",
  "readArticle",
  "getHNThread",
  "deployStatus",
  "refreshDeployStatus",
  "getDeployHistory",
  "deployLog",
  "entryHistory",
  "getEntryAt",
  "restoreEntry",
  "uploadMedia",
  "syncLibrary",
  "syncReaderRepo",
  "exploreDirectory",
  "getExploreSource",
  "getReactions",
  "likeFeedItem",
  "replyToFeedItem",
  "postToBluesky",
  "postEntryToFediverse",
  "postEntryToDevto",
  "postEntryToMicropub",
  "checkStorage",
  "checkAtprotoLive",
  "retryAtproto",
  "listDeployHostProjects",
  "linkDeployHost",
  "waitAtprotoSignIn",
]);

const FAILURES: Record<Exclude<Simulation["failAdd"], "">, string> = {
  offline: "no connection [offline]",
  "not-installed":
    "the app is not installed [add:not-installed:https://github.com/apps/pressroom-dev/installations/new]",
  auth: "authentication required [add:auth]",
  folder: "no such folder [add:folder]",
  other: "something unexpected went wrong while cloning",
};

const wait = (ms: number) => new Promise((r) => setTimeout(r, ms));

/** The bridge with the simulation applied. Only used in debug builds. */
export function withSimulation(bridge: Bridge): Bridge {
  return new Proxy(bridge, {
    get(target, prop, recv) {
      const value = Reflect.get(target, prop, recv);
      if (typeof value !== "function" || typeof prop !== "string") return value;
      return (...args: unknown[]) => {
        const s = state;
        // Only onCloneProgress answers synchronously (it returns its unsubscribe).
        if (s.delay !== 0 && prop !== "onCloneProgress") {
          const hold = s.delay < 0 ? new Promise<void>(() => {}) : wait(s.delay);
          return hold.then(() => run(prop, value, target, args));
        }
        return run(prop, value, target, args);
      };
    },
  });
}

function run(prop: string, value: (...a: unknown[]) => unknown, target: Bridge, args: unknown[]) {
  const s = state;
  if (s.offline && NETWORK.has(prop)) return Promise.reject(new Error("You're offline [offline]"));
  if (prop === "addSiteTracked" && s.failAdd) {
    const msg = FAILURES[s.failAdd];
    return wait(1500).then(() => Promise.reject(new Error(msg)));
  }
  if (s.empty.entries && prop === "listEntries")
    return Promise.resolve({ entries: [], truncated: false, rev: "" });
  if (s.empty.drafts && prop === "listDrafts") return Promise.resolve([]);
  if (s.empty.saved && prop === "listSaved") return Promise.resolve([]);
  if (s.empty.feeds && (prop === "listFeedSources" || prop === "listFeedItems"))
    return Promise.resolve([]);
  if (s.empty.home && prop === "listSitesWithStats")
    return Promise.resolve({ sites: [] } satisfies SiteStatsPage);
  if (s.empty.home && prop === "listActivity" && !(args[0] as ActivityQuery).siteId)
    return Promise.resolve({ items: [], available: true } satisfies ActivityPage);
  if (s.empty.deploys && prop === "getDeployHistory")
    return Promise.resolve({
      linked: true,
      link: { host: "cloudflare", accountId: "dev", project: "Example project" },
      hostName: "Cloudflare",
      runs: [],
    } satisfies DeployHistory);
  return value.apply(target, args);
}
