import { useCallback, useEffect, useRef, useState } from "react";
import { createMemoryRouter, RouterProvider } from "react-router";
import type { PreferenceStore } from "@pressroom/theme";
import { ThemeProvider } from "@pressroom/theme/web";
import { CommandProvider, useCommands } from "@pressroom/commands";
import { PaletteProvider } from "@pressroom/palette";
import type { Account, Bridge, Collection, SiteSummary, SchemaFile} from "@pressroom/bridge";
import { useNav, type Screen, Sidebar, APP_NAME, Header, type Crumb, HeaderSlotsContext, PaletteSources } from "./shell";
import { Settings } from "./settings";
import { SignIn, AddSite } from "./onboarding";
import { LibraryScreen } from "./library";
import { EntryList, EntryScreen, NewEntry } from "./content";
import { Drafts, timeAgo } from "./drafts";
import { Health } from "./health";
import { Home } from "./home";
import { Overview } from "./overview";
import { MediaLibrary } from "./media";
import { Taxonomies } from "./taxonomy";
import { FileScreen } from "./files";
import { readCadence, useBackgroundSync, writeCadence, type SyncCadenceId } from "./sync";

const SIDEBAR_KEY = "pressroom.sidebar";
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
}

/** The whole app, themed. */
export function App({ bridge, preferences }: AppProps) {
  // A memory router: the desktop window has no address bar, but every screen still has an address (ADR 0038).
  const [router] = useState(() =>
    createMemoryRouter([{ path: "*", element: <Shell bridge={bridge} preferences={preferences} /> }], { initialEntries: ["/loading"] }),
  );
  return (
    <ThemeProvider store={preferences}>
      <CommandProvider>
        <RouterProvider router={router} />
      </CommandProvider>
    </ThemeProvider>
  );
}

function Shell({ bridge, preferences }: { bridge: Bridge; preferences?: PreferenceStore }) {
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
  const [wideInEditor, setWideInEditor] = useState(false);
  useEffect(() => {
    if (!editing) setWideInEditor(false);
  }, [editing]);
  const toggleSidebar = useCallback(() => {
    if (editing) {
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
  }, [editing]);
  const sidebarShown = editing ? wideInEditor : sidebarOpen;
  // The header's slots, as nodes, so pages can portal into them once mounted.
  const [titleSlot, setTitleSlot] = useState<HTMLElement | null>(null);
  const [infoSlot, setInfoSlot] = useState<HTMLElement | null>(null);
  const [actionsSlot, setActionsSlot] = useState<HTMLElement | null>(null);

  useCommands([
    { id: "back", title: "Back", keys: "$mod+[", group: "Navigation", run: () => dispatch({ type: "back" }) },
    { id: "forward", title: "Forward", keys: "$mod+]", group: "Navigation", run: () => dispatch({ type: "forward" }) },
    { id: "toggle-sidebar", title: "Show or hide the sidebar", keys: "$mod+\\", group: "View", allowInInputs: true, run: toggleSidebar },
  ]);

  // Start: sites and accounts decide between onboarding and the first site.
  useEffect(() => {
    let live = true;
    Promise.all([bridge.listSites(), bridge.listAccounts()])
      .then(([s, a]) => {
        if (!live) return;
        setSites(s);
        setAccounts(a);
        if (s.length === 0) dispatch({ type: "replace", screen: { kind: "onboarding", step: a.some((x) => x.auth === "github-app") ? "add-site" : "sign-in" } });
        else {
          startOnHome.current = true;
          dispatch({ type: "replace", screen: { kind: "home" } });
          setSiteId(s[0].id);
        }
      })
      .catch((e) => live && setError(message(e)));
    return () => {
      live = false;
    };
  }, [bridge]);

  const refreshSite = useCallback(async (id: string, land: boolean) => {
    setError("");
    setSchemaError("");
    try {
      // The drafts count does not depend on the schema; a broken config must not hide it.
      void bridge.listDrafts(id).then((d) => currentSite.current === id && setDraftCount(d.length), () => {});
      const schema = await bridge.getSchema(id);
      if (currentSite.current !== id) return;
      // A sync must not unmount an entry with unsaved changes: keep its collection.
      const open = navRef.current.screen;
      const keep = !land && navRef.current.dirty && open.kind === "entry" && !schema.collections.some((c) => c.name === open.ref.collection);
      if (!keep) setCollections(schema.collections);
      setSchemaSite(id);
      setFiles(schema.files ?? []);
      if (land) {
        const first = schema.collections[0];
        dispatch({ type: "replace", screen: first ? { kind: "collection", siteId: id, collection: first.name } : { kind: "drafts", siteId: id } });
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
  }, [bridge]);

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
    if (nav.how !== "REPLACE" && "siteId" in current && current.siteId && current.siteId !== siteId) {
      setSiteId(current.siteId);
    }
  }, [nav.screen]);

  const [syncedAt, setSyncedAt] = useState(0);
  const selectSite = useCallback((id: string) => {
    if (nav.dirty) setPendingSite(id);
    else setSiteId(id);
  }, [nav.dirty]);
  const [cadence, setCadence] = useState<SyncCadenceId>(() => readCadence(preferences));
  const bg = useBackgroundSync({
    bridge, siteId, paused: busy, cadence,
    onSynced: (r) => {
      setSites((all) => all.map((s) => (s.id === r.site.id ? r.site : s)));
      void refreshSite(r.site.id, false);
      setSyncedAt(Date.now());
    },
  });
  const sync = async () => {
    setError("");
    const err = await bg.syncNow();
    if (err) setError(err);
  };
  const status = bg.error ? "Offline — will retry" : bg.lastSync ? `Synced ${timeAgo(bg.lastSync, Date.now())}` : "";

  // Drafts and conflicts for every site, for the sidebar's site list.
  const [counts, setCounts] = useState<Record<string, { drafts: number; conflicts: number; health: number }>>({});
  useEffect(() => {
    if (sites.length === 0) return;
    let live = true;
    bridge.listSitesWithStats().then(
      (page) => {
        if (!live) return;
        const next: Record<string, { drafts: number; conflicts: number; health: number }> = {};
        for (const x of page.sites) if (x.overview) next[x.site.id] = { drafts: x.overview.draftCount, conflicts: x.overview.conflictCount, health: x.overview.health?.issues ?? 0 };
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
    Promise.all(collections.map(async (c) => [c.name, (await bridge.listEntries(siteId, c.name)).entries.length] as const)).then(
      (all) => live && setEntryCounts(Object.fromEntries(all)),
      () => {},
    );
    return () => {
      live = false;
    };
    // Once per site: the open collection keeps its own count current (onCount).
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bridge, siteId, schemaSite, collectionKey]);
  const onCount = useCallback((collection: string, n: number) => setEntryCounts((all) => (all[collection] === n ? all : { ...all, [collection]: n })), []);

  const s = nav.screen;
  const collection = schemaSite !== siteId || ("siteId" in s && s.siteId !== siteId) ? undefined :
    s.kind === "collection" || s.kind === "new-entry" ? collections.find((c) => c.name === s.collection)
    : s.kind === "entry" ? collections.find((c) => c.name === s.ref.collection) : undefined;
  const { notifySaved } = bg;
  const onSaved = useCallback(() => {
    void bridge.listDrafts(siteId).then((d) => setDraftCount(d.length), () => {});
    notifySaved(); // the save is on this device; the cadence decides when it goes to the host
  }, [bridge, siteId, notifySaved]);
  const onChanged = useCallback(() => {
    onSaved();
    setRefresh((n) => n + 1);
  }, [onSaved]);
  const site = sites.find((x) => x.id === siteId);
  const crumbs: Crumb[] = [];
  const inEditor = (s.kind === "entry" || s.kind === "new-entry") && !!collection;
  // In the editor the site is on the rail already: the trail is just the way back to the collection.
  if (site && !inEditor && s.kind !== "home") {
    const first = collections[0];
    crumbs.push({ label: site.name, onClick: first ? () => go({ kind: "collection", siteId, collection: first.name }) : undefined });
  }
  if ((s.kind === "entry" || s.kind === "new-entry") && collection) {
    crumbs.push({ label: collection.label || collection.name, back: true, onClick: () => go({ kind: "collection", siteId, collection: collection.name }) });
  }

  if (s.kind === "onboarding" || (s.kind === "loading" && !siteId)) {
    return (
      <div className="pr-onboarding">
        {error && <p role="alert" className="pr-error">{error}</p>}
        {s.kind === "onboarding" && s.step === "sign-in" && (
          <SignIn
            bridge={bridge}
            onSignedIn={(a) => {
              setAccounts((all) => [...all.filter((x) => x.id !== a.id), a]);
              dispatch({
                type: "replace",
                screen: s.fromSettings ? { kind: "settings", siteId: s.fromSettings, tab: "git" } : { kind: "onboarding", step: "add-site" },
              });
            }}
          />
        )}
        {s.kind === "onboarding" && s.step === "add-site" && (
          <AddSite
            bridge={bridge}
            accounts={accounts}
            onSignIn={() => dispatch({ type: "replace", screen: { kind: "onboarding", step: "sign-in" } })}
            onAdded={(site) => {
              setSites((all) => [...all, site]);
              if (site.id === siteId) void refreshSite(site.id, true);
              else setSiteId(site.id);
            }}
          />
        )}
        {s.kind === "onboarding" && siteId && (
          <p>
            <button type="button" onClick={() => void refreshSite(siteId, true)}>Back to {sites.find((x) => x.id === siteId)?.name}</button>
          </p>
        )}
        {s.kind === "loading" && <p>Loading {APP_NAME}…</p>}
      </div>
    );
  }

  return (
    <PaletteProvider scope={site?.name}>
    <PaletteSources bridge={bridge} sites={sites} siteId={siteId} collections={collections} syncedAt={syncedAt} go={go} selectSite={selectSite} />
    <div className={`pr-app${sidebarShown ? "" : " pr-collapsed"}`}>
      <Sidebar
        collapsed={!sidebarShown}
        sites={sites} siteId={siteId} collections={collections} files={files} draftCount={draftCount} counts={counts}
        entryCounts={entryCounts} healthIssues={counts[siteId]?.health} account={accounts[0]} screen={s}
        onSite={(id) => {
          // Same as opening a site from Home: the selected site has no change to react to, so land in it.
          if (id === siteId) void refreshSite(id, true);
          else selectSite(id);
        }}
        onGo={go}
        onAddSite={() => go({ kind: "onboarding", step: "add-site" })}
      />
      <div className="pr-pane">
      <Header
        canBack={nav.canBack} canForward={nav.canForward}
        onBack={() => dispatch({ type: "back" })} onForward={() => dispatch({ type: "forward" })}
        sidebarOpen={sidebarShown} onToggleSidebar={toggleSidebar}
        onFullscreen={() => void bridge.toggleFullscreen().catch(() => {})}
        crumbs={crumbs} syncing={bg.syncing} onSync={() => void sync()} status={status}
        titleRef={setTitleSlot} infoRef={setInfoSlot} actionsRef={setActionsSlot}
      />
      <HeaderSlotsContext.Provider value={{ title: titleSlot, info: infoSlot, actions: actionsSlot }}>
      <main className={`pr-main${editing ? " pr-main-editor" : ""}`}>
        {error && <p role="alert" className="pr-error">{error}</p>}
        {schemaError && (
          <div role="alert" className="pr-error">
            <p><strong>This site's config can't be read</strong>, so its collections aren't shown. Fix the file and Sync.</p>
            <p className="pr-path">{schemaError}</p>
          </div>
        )}
        {s.kind === "home" && (
          <Home
            bridge={bridge} generation={bg.generation + refresh}
            onOpenSite={(id) => {
              if (id === siteId) void refreshSite(id, true);
              else selectSite(id);
            }}
            onOpenActivity={(item) => {
              if (item.entry) go({ kind: "entry", siteId: item.siteId, ref: item.entry });
              else go({ kind: "drafts", siteId: item.siteId });
            }}
            onAddSite={() => go({ kind: "onboarding", step: "add-site" })}
          />
        )}
        {s.kind === "overview" && site && (
          <Overview
            bridge={bridge} site={site} generation={bg.generation + refresh}
            onOpenDrafts={() => go({ kind: "drafts", siteId: s.siteId })}
            onOpenHealth={() => go({ kind: "health", siteId: s.siteId })}
            onOpenActivity={(item) => (item.entry ? go({ kind: "entry", siteId: item.siteId, ref: item.entry }) : go({ kind: "drafts", siteId: item.siteId }))}
          />
        )}
        {s.kind === "taxonomies" && (
          <Taxonomies key={s.siteId} bridge={bridge} siteId={s.siteId} collections={collections} generation={bg.generation + refresh} onChanged={onSaved} onOpenDrafts={() => go({ kind: "drafts", siteId: s.siteId })} />
        )}
        {s.kind === "media" && <MediaLibrary key={s.siteId} bridge={bridge} siteId={s.siteId} generation={bg.generation + refresh} onChanged={onSaved} />}
        {s.kind === "collection" && collection && (
          <EntryList
            key={refresh} generation={bg.generation}
            bridge={bridge} siteId={s.siteId} collection={collection} collections={collections} term={s.term}
            onOpen={(ref) => go({ kind: "entry", siteId: s.siteId, ref })} onCount={(n) => onCount(collection.name, n)}
            onNew={() => go({ kind: "new-entry", siteId: s.siteId, collection: collection.name })}
          />
        )}
        {s.kind === "entry" && collection && (
          <EntryScreen
            key={s.ref.path} bridge={bridge} siteId={s.siteId} collection={collection} entryRef={s.ref} onDirty={setDirty} onSaved={onSaved}
            onChanged={onChanged}
            onGone={() => {
              onChanged();
              dispatch({ type: "replace", screen: { kind: "collection", siteId: s.siteId, collection: collection.name } });
            }}
            directConfirmed={directConfirmed} onDirectConfirmed={() => setDirectConfirmed(true)}
            generation={bg.generation} onBusy={setBusy}
            collections={collections} onOpen={(ref) => go({ kind: "entry", siteId: s.siteId, ref })}
          />
        )}
        {s.kind === "new-entry" && collection && (
          <NewEntry
            bridge={bridge} siteId={s.siteId} collection={collection} onDirty={setDirty}
            onCreated={(ref) => {
              onSaved();
              dispatch({ type: "replace", screen: { kind: "entry", siteId: s.siteId, ref } });
            }}
          />
        )}
        {s.kind === "drafts" && (
          <Drafts
            key={refresh} generation={bg.generation} bridge={bridge} siteId={s.siteId} onChanged={onSaved}
            onOpen={(ref) => go({ kind: "entry", siteId: s.siteId, ref })} onOpenFile={(name) => go({ kind: "file", siteId: s.siteId, name })}
          />
        )}
        {s.kind === "health" && (
          <Health
            key={refresh} generation={bg.generation} bridge={bridge} siteId={s.siteId} onChanged={onSaved}
            onOpen={(ref) => go({ kind: "entry", siteId: s.siteId, ref })}
            onSettings={() => go({ kind: "settings", siteId: s.siteId, tab: "collections" })}
          />
        )}
        {s.kind === "file" && files.find((f) => f.name === s.name) && (
          <FileScreen
            key={s.name} bridge={bridge} siteId={s.siteId} file={files.find((f) => f.name === s.name)!}
            onDirty={setDirty} onChanged={onSaved} generation={bg.generation} onBusy={setBusy}
          />
        )}
        {s.kind === "library" && (
          <LibraryScreen
            bridge={bridge} accounts={accounts} itemId={s.item}
            onOpen={(item) => dispatch({ type: "replace", screen: item ? { kind: "library", siteId: s.siteId, item } : { kind: "library", siteId: s.siteId } })}
          />
        )}
        {s.kind === "settings" && (
          <Settings
            bridge={bridge} site={sites.find((x) => x.id === s.siteId)} accounts={accounts} tab={s.tab}
            onTab={(tab) => dispatch({ type: "replace", screen: { ...s, tab } })}
            onAccountsChanged={setAccounts}
            onSitesChanged={() => void bridge.listSites().then(setSites, () => {})}
            onSchemaChanged={() => void refreshSite(s.siteId, false)}
            onSiteRemoved={(id) => {
              const rest = sites.filter((x) => x.id !== id);
              setSites(rest);
              if (rest.length === 0) setSiteId("");
              if (rest.length === 0) dispatch({ type: "replace", screen: { kind: "onboarding", step: accounts.some((x) => x.auth === "github-app") ? "add-site" : "sign-in" } });
              else setSiteId(rest[0].id);
            }}
            onAddGit={() => go({ kind: "onboarding", step: "sign-in", fromSettings: s.siteId })}
            syncCadence={cadence}
            onSyncCadence={(id) => {
              setCadence(id);
              writeCadence(preferences, id);
            }}
          />
        )}
        {(nav.pending || pendingSite) && (
          <div role="alertdialog" aria-labelledby="pr-leave-title" className="pr-dialog">
            <p id="pr-leave-title">Discard unsaved changes?</p>
            <button
              type="button"
              onClick={() => {
                setPendingSite("");
                dispatch({ type: "cancelLeave" });
              }}
            >
              Cancel
            </button>
            <button
              type="button"
              className="pr-danger"
              onClick={() => {
                if (pendingSite) {
                  setPendingSite("");
                  dispatch({ type: "setDirty", dirty: false });
                  setSiteId(pendingSite);
                } else dispatch({ type: "confirmLeave" });
              }}
            >
              Discard
            </button>
          </div>
        )}
      </main>
      </HeaderSlotsContext.Provider>
      </div>
    </div>
    </PaletteProvider>
  );
}
