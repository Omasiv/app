import { useCallback, useEffect, useMemo, useRef, useState } from "react";
import { Outlet } from "react-router";
import type { PreferenceStore } from "@omasiv/theme";
import { useCommands } from "@omasiv/commands";
import type { Account, Bridge, Collection, SiteSummary, SchemaFile } from "@omasiv/bridge";
import { AddSiteProvider } from "../onboarding";
import { useNav } from "./useNav";
import { DirtyProvider, WindowCloseGuard } from "./dirty";
import { MenuBridge } from "./MenuBridge";
import { ShellContext, type ShellValue } from "./ShellContext";
import type { Screen } from "./nav";
import { useSidebarLayout } from "./useSidebarLayout";
import { useSiteCounts } from "./useSiteCounts";
import { markOnboarded, readOnboarded } from "./onboarded";
import { timeAgo } from "../time";
import { CloseNudge, heldEverywhere } from "../held";
import { readCadence, useBackgroundSync, useFeedRefresh, type SyncCadenceId } from "../sync";
import { CaptureSessionProvider } from "../notes/captureSession";
import { UpdateNotice } from "../updates";
import { NotificationRouter } from "../notifications";
import { useWindowVisible } from "./useWindowVisible";

const message = (e: unknown) => (e instanceof Error ? e.message : String(e));

/**
 * The shell around every screen: site and account state, sync, navigation commands, the sidebar's
 * layout, and the providers the screens read. The screens themselves render through the Outlet.
 */
export function Shell({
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
  const [sitesLoaded, setSitesLoaded] = useState(false);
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
  // The entry editor folds the sidebar, so the layout needs to know when it is open.
  const editing = nav.screen.kind === "entry" || nav.screen.kind === "new-entry";
  const { sidebarShown, toggleSidebar, reading, setReading } = useSidebarLayout(editing);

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
        setSitesLoaded(true);
        // First run: no site or account yet, on a device that has never had a site (onboarded.ts).
        if (s.length === 0 && a.length === 0 && !readOnboarded())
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
  // A device that has a site is past first run.
  useEffect(() => {
    if (sites.length > 0) markOnboarded();
  }, [sites]);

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
  useWindowVisible(bridge);
  const sync = useCallback(async () => {
    setError("");
    const err = await bg.syncNow();
    if (err) setError(err);
  }, [bg.syncNow]);
  const requestSync = useCallback(() => void sync(), [sync]);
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

  const { counts, entryCounts, onCount } = useSiteCounts({
    bridge,
    sites,
    generation: bg.generation,
    refresh,
    draftCount,
    siteId,
    schemaSite,
    collections,
  });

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
  // One value per real change, so screens that read the Shell do not re-render when the Shell
  // re-renders for something they do not use.
  const value: ShellValue = useMemo(
    () => ({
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
      sitesLoaded,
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
      sync: requestSync,
      status,
      syncedAt,
      pendingSite,
      setPendingSite,
    }),
    [
      dev,
      devFirstRun,
      bridge,
      preferences,
      nav,
      s,
      dispatch,
      go,
      sites,
      sitesLoaded,
      accounts,
      siteId,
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
      bg.generation,
      feeds.generation,
      error,
      schemaError,
      refreshSite,
      selectSite,
      onSaved,
      onChanged,
      setDirty,
      directConfirmed,
      cadence,
      sidebarShown,
      toggleSidebar,
      reading,
      editing,
      bg.syncing,
      requestSync,
      status,
      syncedAt,
      pendingSite,
    ],
  );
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
