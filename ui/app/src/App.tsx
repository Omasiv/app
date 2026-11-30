import { useCallback, useEffect, useRef, useState } from "react";
import { createMemoryRouter, Outlet, RouterProvider } from "react-router";
import type { PreferenceStore } from "@omasiv/theme";
import { ThemeProvider } from "@omasiv/theme/web";
import { ToastProvider } from "@omasiv/components";
import { CommandProvider, useCommands } from "@omasiv/commands";
import type { Account, Bridge, Collection, SiteSummary, SchemaFile } from "@omasiv/bridge";
import { AddSiteProvider } from "./onboarding";
import { withSimulation } from "./dev/simulate";
import {
  useNav,
  DirtyProvider,
  MenuBridge,
  WindowCloseGuard,
  ShellContext,
  type ShellValue,
  type Screen,
} from "./shell";
import { timeAgo } from "./drafts";
import { CloseNudge, heldEverywhere } from "./held";
import { appRoutes } from "./routes";
import { NARROW, useWidth } from "./shell/useWidth";
import { readCadence, useBackgroundSync, useFeedRefresh, type SyncCadenceId } from "./sync";
import { CaptureSessionProvider } from "./notes/captureSession";
import { UpdateNotice } from "./updates";
import { NotificationRouter } from "./notifications";

const SIDEBAR_KEY = "omasiv.sidebar";
const readSidebar = () => {
  try {
    return localStorage.getItem(SIDEBAR_KEY) !== "closed";
  } catch {
    return true;
  }
};

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

export interface AppProps {
  bridge: Bridge;
  /** Per-device preferences (theme); the shell's store. */
  preferences?: PreferenceStore;
  /** A debug build: adds the Developer tools screen (⌘⇧D). */
  dev?: boolean;
}

/** The whole app, themed. */
export function App({ bridge: raw, preferences, dev = false }: AppProps) {
  // Debug builds can pretend to be offline, empty or failing (Developer tools).
  const [bridge] = useState(() => (dev ? withSimulation(raw) : raw));
  // A memory router: the desktop window has no address bar, but every screen still has an address (ADR 0038).
  const [router] = useState(() =>
    createMemoryRouter(appRoutes(<Shell bridge={bridge} preferences={preferences} dev={dev} />), {
      initialEntries: ["/loading"],
    }),
  );
  return (
    <ThemeProvider store={preferences}>
      <ToastProvider>
        <CommandProvider>
          <RouterProvider router={router} />
        </CommandProvider>
      </ToastProvider>
    </ThemeProvider>
  );
}

function Shell({
  bridge,
  preferences,
  dev,
}: {
  bridge: Bridge;
  preferences?: PreferenceStore;
  dev: boolean;
}) {
  const [devFirstRun, setDevFirstRun] = useState(false);
  const [nav, dispatch] = useNav();
  const [sites, setSites] = useState<SiteSummary[]>([]);
  const [accounts, setAccounts] = useState<Account[]>([]);
  const [siteId, setSiteId] = useState("");
  const [collections, setCollections] = useState<Collection[]>([]);
  const [schemaSite, setSchemaSite] = useState("");
  const [files, setFiles] = useState<SchemaFile[]>([]);
  const [draftCount, setDraftCount] = useState(0);
  const [error, setError] = useState("");
  const [schemaError, setSchemaError] = useState("");
  // A save or publish is in flight: background syncs wait.
  const [busy, setBusy] = useState(false);
  // "Save & publish" asks once per session.
  const [directConfirmed, setDirectConfirmed] = useState(false);
  // A site switch asked for while the screen is dirty.
  const [pendingSite, setPendingSite] = useState("");
  const setDirty = useCallback((dirty: boolean) => dispatch({ type: "setDirty", dirty }), []);

  // The site the screen is for; answers for any other site are dropped.
  const currentSite = useRef("");
  // The first site load keeps the Home screen the app starts on.
  const startOnHome = useRef(false);
  currentSite.current = siteId;
  const [refresh, setRefresh] = useState(0);
  const navRef = useRef(nav);
  navRef.current = nav;
  const go = useCallback((screen: Screen) => dispatch({ type: "go", screen }), []);
  const [sidebarOpen, setSidebarOpen] = useState(readSidebar);
  // The entry editor needs the width: it starts on the icon rail, whatever the saved choice is.
  // Opening the sidebar there is for this visit only; the saved choice is not touched.
  const editing = nav.screen.kind === "entry" || nav.screen.kind === "new-entry";
  // A narrow window folds the sidebar too; opening it then is for this visit only as well.
  const narrow = useWidth() < NARROW;
  // Reading mode in the Reader folds the sidebar for as long as it is on.
  const [reading, setReading] = useState(false);
  const forced = editing || narrow || reading;
  const [wideInEditor, setWideInEditor] = useState(false);
  useEffect(() => {
    if (!forced) setWideInEditor(false);
  }, [forced]);
  const toggleSidebar = useCallback(() => {
    if (forced) {
      setWideInEditor((w) => !w);
      return;
    }
    setSidebarOpen((open) => {
      try {
        localStorage.setItem(SIDEBAR_KEY, open ? "closed" : "open");
      } catch {
        // A remembered layout is a convenience only.
      }
      return !open;
    });
  }, [forced]);
  const sidebarShown = forced ? wideInEditor : sidebarOpen;

  useCommands([
    ...(dev
      ? [
          {
            id: "dev-tools",
            title: "Developer tools",
            keys: "$mod+Shift+d",
            group: "Navigation",
            run: () => go({ kind: "dev" }),
          },
        ]
      : []),
    {
      id: "go-home",
      title: "Sites",
      keys: "$mod+Shift+h",
      group: "Navigation",
      run: () => go({ kind: "home" }),
    },
    {
      id: "back",
      title: "Back",
      keys: "$mod+[",
      group: "Navigation",
      run: () => dispatch({ type: "back" }),
    },
    {
      id: "forward",
      title: "Forward",
      keys: "$mod+]",
      group: "Navigation",
      run: () => dispatch({ type: "forward" }),
    },
    {
      id: "toggle-sidebar",
      title: "Show or hide the sidebar",
      keys: "$mod+\\",
      group: "View",
      allowInInputs: true,
      run: toggleSidebar,
    },
  ]);

  // Start: sites and accounts decide between onboarding and the first site.
  useEffect(() => {
    let live = true;
    Promise.all([bridge.listSites(), bridge.listAccounts()])
      .then(([s, a]) => {
        if (!live) return;
        setSites(s);
        setAccounts(a);
        if (s.length === 0)
          dispatch({ type: "replace", screen: { kind: "onboarding", step: "add-site" } });
        else {
          // Home, with nothing selected: a site is chosen from there.
          dispatch({ type: "replace", screen: { kind: "home" } });
        }
      })
      .catch((e) => live && setError(message(e)));
    return () => {
      live = false;
    };
  }, [bridge]);

  const refreshSite = useCallback(
    async (id: string, land: boolean) => {
      setError("");
      setSchemaError("");
      try {
        // The drafts count does not depend on the schema; a broken config must not hide it.
        void bridge.listDrafts(id).then(
          (d) => currentSite.current === id && setDraftCount(d.length),
          () => {},
        );
        const schema = await bridge.getSchema(id);
        if (currentSite.current !== id) return;
        // A sync must not unmount an entry with unsaved changes: keep its collection.
        const open = navRef.current.screen;
        const keep =
          !land &&
          navRef.current.dirty &&
          open.kind === "entry" &&
          !schema.collections.some((c) => c.name === open.ref.collection);
        if (!keep) setCollections(schema.collections);
        setSchemaSite(id);
        setFiles(schema.files ?? []);
        if (land) {
          const first = schema.collections[0];
          dispatch({
            type: "replace",
            screen: first
              ? { kind: "collection", siteId: id, collection: first.name }
              : { kind: "drafts", siteId: id },
          });
        }
      } catch (e) {
        if (currentSite.current !== id) return;
        // After a sync, a broken config shows its error but keeps what is open.
        if (land) {
          setCollections([]);
          setSchemaSite("");
          setFiles([]);
        }
        setSchemaError(message(e));
        if (land) dispatch({ type: "replace", screen: { kind: "drafts", siteId: id } });
      }
    },
    [bridge],
  );

  useEffect(() => {
    if (siteId) {
      const current = navRef.current.screen;
      const matchesDestination = "siteId" in current && current.siteId === siteId;
      const land = !matchesDestination && !startOnHome.current;
      startOnHome.current = false;
      void refreshSite(siteId, land);
    }
  }, [siteId, refreshSite]);

  // Navigation history and global search can select a screen on another site.
  // This follows committed navigation, so the dirty-screen guard runs first.
  useEffect(() => {
    const current = nav.screen;
    // A replace is the app landing in the site it already chose; only the user's moves pick a site.
    if (
      nav.how !== "REPLACE" &&
      "siteId" in current &&
      current.siteId &&
      current.siteId !== siteId
    ) {
      setSiteId(current.siteId);
    }
  }, [nav.screen]);

  const [syncedAt, setSyncedAt] = useState(0);
  // Changes not pushed when the window closes: ask once (ADR 0062).
  const [closing, setClosing] = useState<{
    count: number;
    sites: string[];
    busy: boolean;
    close: () => void;
  } | null>(null);
  const beforeClose = useCallback(
    (close: () => void) => {
      void heldEverywhere(bridge).then(
        (list) => {
          const count = list.reduce((n, x) => n + x.n, 0);
          if (count === 0) return close();
          setClosing({ count, sites: list.map((x) => x.siteId), busy: false, close });
        },
        () => close(),
      );
    },
    [bridge],
  );
  const selectSite = useCallback(
    (id: string) => {
      if (nav.dirty) setPendingSite(id);
      else setSiteId(id);
    },
    [nav.dirty],
  );
  const [cadence, setCadence] = useState<SyncCadenceId>(() => readCadence(preferences));
  const bg = useBackgroundSync({
    bridge,
    siteId,
    paused: busy,
    cadence,
    onSynced: (r) => {
      setSites((all) => all.map((s) => (s.id === r.site.id ? r.site : s)));
      void refreshSite(r.site.id, false);
      setSyncedAt(Date.now());
    },
  });
  const feeds = useFeedRefresh({ bridge, cadence });
  const sync = async () => {
    setError("");
    const err = await bg.syncNow();
    if (err) setError(err);
  };
  useCommands([
    {
      id: "sync",
      title: "Sync now",
      keys: "$mod+Shift+s",
      group: "Sync",
      allowInInputs: true,
      run: () => void sync(),
    },
  ]);
  const status = bg.error
    ? "Offline — will retry"
    : bg.lastSync
      ? `Synced ${timeAgo(bg.lastSync, Date.now())}`
      : "";

  // Drafts and conflicts for every site, for the sidebar's site list.
  const [counts, setCounts] = useState<
    Record<string, { drafts: number; conflicts: number; health: number }>
  >({});
  useEffect(() => {
    if (sites.length === 0) return;
    let live = true;
    bridge.listSitesWithStats().then(
      (page) => {
        if (!live) return;
        const next: Record<string, { drafts: number; conflicts: number; health: number }> = {};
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
  }, [bridge, sites, bg.generation, refresh, draftCount]);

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

  const s = nav.screen;
  const collection =
    schemaSite !== siteId || ("siteId" in s && s.siteId !== siteId)
      ? undefined
      : s.kind === "collection" || s.kind === "new-entry"
        ? collections.find((c) => c.name === s.collection)
        : s.kind === "entry"
          ? collections.find((c) => c.name === s.ref.collection)
          : undefined;
  const { notifySaved } = bg;
  const onSaved = useCallback(() => {
    void bridge.listDrafts(siteId).then(
      (d) => setDraftCount(d.length),
      () => {},
    );
    notifySaved(); // the save is on this device; the cadence decides when it goes to the host
  }, [bridge, siteId, notifySaved]);
  const onChanged = useCallback(() => {
    onSaved();
    setRefresh((n) => n + 1);
  }, [onSaved]);
  const site = sites.find((x) => x.id === siteId);
  const value: ShellValue = {
    dev,
    devFirstRun,
    setDevFirstRun,
    bridge,
    preferences,
    nav,
    screen: s,
    dispatch,
    go,
    sites,
    setSites,
    accounts,
    setAccounts,
    siteId,
    setSiteId,
    site,
    collections,
    collection,
    schemaSite,
    files,
    draftCount,
    counts,
    entryCounts,
    onCount,
    refresh,
    generation: bg.generation,
    feedGeneration: feeds.generation,
    error,
    schemaError,
    refreshSite,
    selectSite,
    onSaved,
    onChanged,
    setDirty,
    setBusy,
    directConfirmed,
    setDirectConfirmed,
    cadence,
    setCadence,
    sidebarShown,
    toggleSidebar,
    reading,
    setReading,
    editing,
    syncing: bg.syncing,
    sync: () => void sync(),
    status,
    syncedAt,
    pendingSite,
    setPendingSite,
  };
  return (
    <DirtyProvider onChange={setDirty}>
      <ShellContext.Provider value={value}>
        <WindowCloseGuard bridge={bridge} beforeClose={beforeClose} />
        <MenuBridge bridge={bridge} />
        <UpdateNotice updates={bridge.updates} />
        <NotificationRouter bridge={bridge.notifications} />
        {closing && (
          <CloseNudge
            count={closing.count}
            busy={closing.busy}
            onKeep={closing.close}
            onPush={() => {
              setClosing({ ...closing, busy: true });
              void Promise.allSettled(closing.sites.map((id) => bridge.pushHeld(id))).then(
                closing.close,
              );
            }}
          />
        )}
        <AddSiteProvider bridge={bridge}>
          <CaptureSessionProvider>
            <Outlet />
          </CaptureSessionProvider>
        </AddSiteProvider>
      </ShellContext.Provider>
    </DirtyProvider>
  );
}
