import { Notice, toast } from "@omasiv/components";
import { lazy, useEffect, useMemo, useState } from "react";
import { Outlet, useParams, useSearchParams } from "react-router";
import { errorText, type Bridge, type EntryRef } from "@omasiv/bridge";
import { isAccountTab, type SettingsTab } from "../settings/settingsTabs";
import {
  attachEntryToMap,
  linkPlanToDraft,
  openResearchItem,
  planContextOf,
  PLAN_WORDS,
  type PlanContext,
  type PlanResearchItem,
} from "../maps/planDraft";
import type { SyncCadenceId } from "../sync";
import { writeCadence } from "../sync";

// Each screen is its own chunk, loaded on first visit: the entry editor, the reader and the media
// library bring most of the app's code, and a visit to Overview should not wait for them. The
// Frame's outlet holds the loading state (Suspense).
const Settings = lazy(() => import("../settings").then((m) => ({ default: m.Settings })));
const AccountSettings = lazy(() =>
  import("../settings").then((m) => ({ default: m.AccountSettings })),
);
const LibraryScreen = lazy(() => import("../library").then((m) => ({ default: m.LibraryScreen })));
const LibraryWorkspace = lazy(() =>
  import("../library").then((m) => ({ default: m.LibraryWorkspace })),
);
const NoteEditor = lazy(() => import("../notes").then((m) => ({ default: m.NoteEditor })));
const NotesList = lazy(() => import("../notes").then((m) => ({ default: m.NotesList })));
const Scratchpad = lazy(() => import("../notes").then((m) => ({ default: m.Scratchpad })));
const MapScreen = lazy(() => import("../maps").then((m) => ({ default: m.MapScreen })));
const MapsScreen = lazy(() => import("../maps").then((m) => ({ default: m.MapsScreen })));
const ExploreScreen = lazy(() => import("../reader").then((m) => ({ default: m.ExploreScreen })));
const ReaderScreen = lazy(() => import("../reader").then((m) => ({ default: m.ReaderScreen })));
const EntryList = lazy(() => import("../content").then((m) => ({ default: m.EntryList })));
const EntryScreen = lazy(() => import("../content").then((m) => ({ default: m.EntryScreen })));
const NewEntry = lazy(() => import("../content").then((m) => ({ default: m.NewEntry })));
const Drafts = lazy(() => import("../drafts").then((m) => ({ default: m.Drafts })));
const Health = lazy(() => import("../health").then((m) => ({ default: m.Health })));
const Deploys = lazy(() => import("../deploys").then((m) => ({ default: m.Deploys })));
const FileScreen = lazy(() => import("../files").then((m) => ({ default: m.FileScreen })));
const Overview = lazy(() => import("../overview").then((m) => ({ default: m.Overview })));
const MediaLibrary = lazy(() => import("../media").then((m) => ({ default: m.MediaLibrary })));
const Taxonomies = lazy(() => import("../taxonomy").then((m) => ({ default: m.Taxonomies })));

// Screens report unsaved work to the app themselves (useDirtyGuard); the old flag has one writer now.
const noop = () => {};
import { useShell } from "../shell/ShellContext";
import { parseScreen } from "../shell/routes";
import type { Screen } from "../shell/nav";
import { ThemeSwitch } from "../shell/ThemeSwitch";

/** Everything under /sites/:siteId: a broken config is shown once, above whichever page is open. */
export function SiteLayout() {
  const { schemaError } = useShell();
  return (
    <>
      {schemaError && (
        <Notice kind="error">
          <p>
            <strong>This site's config can't be read</strong>, so its collections aren't shown. Fix
            the file and Sync.
          </p>
          <p className="pr-path">{schemaError}</p>
        </Notice>
      )}
      <Outlet />
    </>
  );
}

/** The site the address names. */
function useSiteId(): string {
  return useParams().siteId ?? "";
}

/** The collection the address names, once the schema of its site has loaded. */
function useCollectionParam() {
  const { collection: name } = useParams();
  const { collections, schemaSite } = useShell();
  const siteId = useSiteId();
  return schemaSite === siteId ? collections.find((c) => c.name === name) : undefined;
}

export function OverviewRoute() {
  const { bridge, site, generation, refresh, go } = useShell();
  const siteId = useSiteId();
  if (!site || site.id !== siteId) return null;
  const s = { siteId };
  return (
    <Overview
      bridge={bridge}
      site={site}
      generation={generation + refresh}
      onOpenDrafts={() => go({ kind: "drafts", siteId: s.siteId })}
      onOpenHealth={() => go({ kind: "health", siteId: s.siteId })}
      onOpenActivity={(item) =>
        item.entry
          ? go({ kind: "entry", siteId: item.siteId, ref: item.entry })
          : go({ kind: "drafts", siteId: item.siteId })
      }
    />
  );
}

export function TaxonomiesRoute() {
  const { bridge, collections, generation, refresh, onSaved, go } = useShell();
  const s = { siteId: useSiteId() };
  return (
    <Taxonomies
      key={s.siteId}
      bridge={bridge}
      siteId={s.siteId}
      collections={collections}
      generation={generation + refresh}
      onChanged={onSaved}
      onOpenDrafts={() => go({ kind: "drafts", siteId: s.siteId })}
    />
  );
}

export function MediaRoute() {
  const { bridge, generation, refresh, onSaved, go } = useShell();
  const s = { siteId: useSiteId() };
  return (
    <MediaLibrary
      key={s.siteId}
      bridge={bridge}
      siteId={s.siteId}
      generation={generation + refresh}
      onChanged={onSaved}
      onOpenEntry={(ref) => go({ kind: "entry", siteId: s.siteId, ref })}
    />
  );
}

export function CollectionRoute() {
  const { bridge, collections, generation, refresh, onCount, go } = useShell();
  const collection = useCollectionParam();
  const [query] = useSearchParams();
  const field = query.get("field"),
    value = query.get("value");
  const term = useMemo(() => (field && value ? { field, value } : undefined), [field, value]);
  const s = { siteId: useSiteId(), term };
  if (!collection) return null;
  return (
    <EntryList
      key={refresh}
      generation={generation}
      bridge={bridge}
      siteId={s.siteId}
      collection={collection}
      collections={collections}
      term={s.term}
      onOpen={(ref) => go({ kind: "entry", siteId: s.siteId, ref })}
      onCount={(n) => onCount(collection.name, n)}
      onNew={() => go({ kind: "new-entry", siteId: s.siteId, collection: collection.name })}
    />
  );
}

export function EntryRoute() {
  const c = useShell();
  const [query] = useSearchParams();
  const collection = c.collections.find(
    (x) => x.name === query.get("c") && c.schemaSite === c.siteId,
  );
  const path = query.get("p");
  const line = Number(query.get("l")) || undefined;
  const siteId = useSiteId();
  // The screen reads the ref by identity: keep it the same while the address is.
  const cname = collection?.name;
  const ref = useMemo<EntryRef | undefined>(
    () => (cname && path ? { collection: cname, path } : undefined),
    [cname, path],
  );
  if (!collection || !ref) return null;
  const s: { siteId: string; ref: EntryRef } = { siteId, ref };
  return (
    <EntryScreen
      key={s.ref.path}
      bridge={c.bridge}
      siteId={s.siteId}
      collection={collection}
      entryRef={s.ref}
      initialLine={line}
      onOpenResearch={(item) => openResearchFromRoute(c.bridge, c.go, item)}
      onOpenMap={(mapId) => c.go({ kind: "library-map", mapId })}
      onDirty={noop}
      onSaved={c.onSaved}
      onChanged={c.onChanged}
      onGone={() => {
        c.onChanged();
        c.dispatch({
          type: "replace",
          screen: { kind: "collection", siteId: s.siteId, collection: collection.name },
        });
      }}
      directConfirmed={c.directConfirmed}
      onDirectConfirmed={() => c.setDirectConfirmed(true)}
      generation={c.generation}
      onBusy={c.setBusy}
      collections={c.collections}
      onOpen={(ref) => c.go({ kind: "entry", siteId: s.siteId, ref })}
      onOpenServices={(tab) => c.go({ kind: "settings", siteId: "", tab })}
      sites={c.sites}
      preferences={c.preferences}
      onAddSite={() => c.go({ kind: "onboarding", step: "add-site" })}
      onConfigureMedia={(id) => c.go({ kind: "settings", siteId: id, tab: "media" })}
      onOpenSiteEntry={(id, ref) => c.go({ kind: "entry", siteId: id, ref })}
    />
  );
}

/**
 * The planned idea a new draft is made from, read from the map the address names. Undefined while
 * loading; null when there is none, or the map no longer holds it (then the draft is not linked).
 */
/** Opens a research item from a route; a failure is a toast, and the draft or entry stays as it is. */
function openResearchFromRoute(
  bridge: Bridge,
  go: (screen: Screen) => void,
  item: PlanResearchItem,
) {
  openResearchItem(bridge, go, item).catch((e: unknown) => {
    toast({ title: PLAN_WORDS.openFailed, body: errorText(e), kind: "error" });
  });
}

function usePlanContext(bridge: Bridge, mapId: string | null, key: string | null) {
  const [ctx, setCtx] = useState<PlanContext | null | undefined>(mapId && key ? undefined : null);
  useEffect(() => {
    if (!mapId || !key) {
      setCtx(null);
      return;
    }
    let live = true;
    setCtx(undefined);
    bridge.getMap(mapId).then(
      (m) => {
        if (!live) return;
        const found = planContextOf(m.graph, key, m.title, m.id);
        if (!found) toast({ title: PLAN_WORDS.missingPlan, body: PLAN_WORDS.missingPlanHelp });
        setCtx(found);
      },
      (e) => {
        if (!live) return;
        toast({ title: PLAN_WORDS.linkFailed, body: errorText(e), kind: "error" });
        setCtx(null);
      },
    );
    return () => {
      live = false;
    };
  }, [bridge, mapId, key]);
  return ctx;
}

export function NewEntryRoute() {
  const { bridge, onSaved, dispatch, go, sites } = useShell();
  const collection = useCollectionParam();
  const s = { siteId: useSiteId() };
  const [query] = useSearchParams();
  const mapId = query.get("map");
  const planKey = query.get("plan");
  const plan = usePlanContext(bridge, mapId, planKey);
  if (!collection || plan === undefined) return null;
  // Leaving for a research item goes through the usual unsaved-changes check, so nothing is lost.
  const openResearch = (item: PlanResearchItem) => openResearchFromRoute(bridge, go, item);
  return (
    <NewEntry
      bridge={bridge}
      siteId={s.siteId}
      collection={collection}
      onDirty={noop}
      plan={plan ?? undefined}
      onOpenResearch={(item) => void openResearch(item)}
      onOpenMap={mapId ? () => go({ kind: "library-map", mapId }) : undefined}
      sites={sites}
      onDraftMade={(entry, title, attachMapId) => {
        // A planned idea links its node to the draft; a draft made from the pane joins its map.
        const job =
          mapId && planKey
            ? linkPlanToDraft(bridge, { mapId, key: planKey }, s.siteId, entry, title)
            : attachMapId
              ? attachEntryToMap(bridge, attachMapId, s.siteId, entry.path, title)
              : null;
        return job
          ? job.catch((e: unknown) => {
              toast({ title: PLAN_WORDS.linkFailed, body: errorText(e), kind: "error" });
            })
          : Promise.resolve();
      }}
      onCreated={(ref) => {
        onSaved();
        dispatch({ type: "replace", screen: { kind: "entry", siteId: s.siteId, ref } });
      }}
    />
  );
}

export function DraftsRoute() {
  const { bridge, generation, refresh, onSaved, go } = useShell();
  const s = { siteId: useSiteId() };
  return (
    <Drafts
      key={refresh}
      generation={generation}
      bridge={bridge}
      siteId={s.siteId}
      onChanged={onSaved}
      onOpen={(ref) => go({ kind: "entry", siteId: s.siteId, ref })}
      onOpenFile={(name) => go({ kind: "file", siteId: s.siteId, name })}
    />
  );
}

export function HealthRoute() {
  const { bridge, generation, refresh, onSaved, go } = useShell();
  const s = { siteId: useSiteId() };
  return (
    <Health
      key={refresh}
      generation={generation}
      bridge={bridge}
      siteId={s.siteId}
      onChanged={onSaved}
      onOpen={(ref, line) => go({ kind: "entry", siteId: s.siteId, ref, line })}
      onSettings={(collection) =>
        go({ kind: "settings", siteId: s.siteId, tab: "collections", edit: collection })
      }
    />
  );
}

export function DeploysRoute() {
  const { bridge, generation, go } = useShell();
  const siteId = useSiteId();
  return (
    <Deploys
      bridge={bridge}
      siteId={siteId}
      generation={generation}
      onSettings={() => go({ kind: "settings", siteId, tab: "deploy" })}
    />
  );
}

export function FileRoute() {
  const { bridge, files, onSaved, generation, setBusy } = useShell();
  const { name } = useParams();
  const s = { siteId: useSiteId(), name: name ?? "" };
  const file = files.find((f) => f.name === s.name);
  if (!file) return null;
  return (
    <FileScreen
      key={s.name}
      bridge={bridge}
      siteId={s.siteId}
      file={file}
      onDirty={noop}
      onChanged={onSaved}
      generation={generation}
      onBusy={setBusy}
    />
  );
}

export function LibraryRoute() {
  const { bridge, accounts, dispatch } = useShell();
  const [query] = useSearchParams();
  const at = parseScreen("/library", query.toString());
  const s = at.kind === "library" ? at : { kind: "library" as const };
  return (
    <LibraryScreen
      bridge={bridge}
      accounts={accounts}
      itemId={s.item}
      filter={s.filter}
      onTab={(screen) => dispatch({ type: "go", screen })}
      onOpen={(item) =>
        dispatch({
          type: "replace",
          screen: {
            kind: "library",
            ...(item ? { item } : {}),
            ...(s.filter ? { filter: s.filter } : {}),
          },
        })
      }
    />
  );
}

export function LibraryMapsRoute() {
  const { bridge, accounts, sites, dispatch } = useShell();
  const [query] = useSearchParams();
  const at = parseScreen("/library/maps", query.toString());
  const creating = at.kind === "library-maps" && !!at.create;
  // A new map replaces the ?new=1 entry, so Back does not reopen a blank dialog.
  return (
    <LibraryWorkspace
      bridge={bridge}
      accounts={accounts}
      tab="maps"
      onNavigate={(screen) => dispatch({ type: "go", screen })}
    >
      <MapsScreen
        bridge={bridge}
        sites={sites}
        creating={creating}
        onCreating={(open) =>
          dispatch({
            type: open ? "go" : "replace",
            screen: open ? { kind: "library-maps", create: true } : { kind: "library-maps" },
          })
        }
        onOpen={(mapId) => dispatch({ type: "go", screen: { kind: "library-map", mapId } })}
        onCreated={(mapId) => dispatch({ type: "replace", screen: { kind: "library-map", mapId } })}
      />
    </LibraryWorkspace>
  );
}

export function LibraryMapRoute() {
  const { bridge, accounts, sites, dispatch } = useShell();
  const { mapId } = useParams();
  return (
    <LibraryWorkspace
      bridge={bridge}
      accounts={accounts}
      tab="maps"
      onNavigate={(screen) => dispatch({ type: "go", screen })}
    >
      <MapScreen
        key={mapId}
        bridge={bridge}
        sites={sites}
        mapId={mapId ?? ""}
        onNavigate={(screen) => dispatch({ type: "go", screen })}
      />
    </LibraryWorkspace>
  );
}

export function LibraryNotesRoute() {
  const { bridge, accounts, dispatch } = useShell();
  const { noteId } = useParams();
  return (
    <LibraryWorkspace
      bridge={bridge}
      accounts={accounts}
      tab="notes"
      onNavigate={(screen) => dispatch({ type: "go", screen })}
    >
      {!noteId ? (
        <NotesList
          bridge={bridge}
          onOpen={(id) =>
            dispatch({
              type: "go",
              screen: id ? { kind: "library-notes", noteId: id } : { kind: "library-notes" },
            })
          }
        />
      ) : (
        <NoteEditor
          key={noteId}
          bridge={bridge}
          noteId={noteId}
          onOpen={(id) => dispatch({ type: "go", screen: { kind: "library-notes", noteId: id } })}
          onOpenSaved={(id) => dispatch({ type: "go", screen: { kind: "library", item: id } })}
          onDeleted={() => dispatch({ type: "replace", screen: { kind: "library-notes" } })}
        />
      )}
    </LibraryWorkspace>
  );
}

export function ScratchpadRoute() {
  const { bridge, accounts, dispatch } = useShell();
  return (
    <LibraryWorkspace
      bridge={bridge}
      accounts={accounts}
      tab="notes"
      onNavigate={(screen) => dispatch({ type: "go", screen })}
    >
      <Scratchpad
        bridge={bridge}
        onOpen={(id) => dispatch({ type: "go", screen: { kind: "library-notes", noteId: id } })}
        onOpenSaved={(id) => dispatch({ type: "go", screen: { kind: "library", item: id } })}
      />
    </LibraryWorkspace>
  );
}

export function ReaderRoute() {
  const { bridge, dispatch, feedGeneration, setReading } = useShell();
  const [query] = useSearchParams();
  const at = parseScreen("/reader", query.toString());
  const s = at.kind === "reader" ? at : { kind: "reader" as const };
  return (
    <ReaderScreen
      bridge={bridge}
      source={s.source}
      folder={s.folder}
      itemId={s.item}
      all={!!s.all}
      generation={feedGeneration}
      onReadingChange={setReading}
      onOpenSettings={() =>
        dispatch({ type: "go", screen: { kind: "settings", siteId: "", tab: "storage" } })
      }
      onExplore={() => dispatch({ type: "go", screen: { kind: "explore" } })}
      onOpen={(item) =>
        dispatch({
          type: "replace",
          screen: {
            kind: "reader",
            ...(s.source ? { source: s.source } : {}),
            ...(s.folder ? { folder: s.folder } : {}),
            ...(s.all ? { all: true } : {}),
            ...(item ? { item } : {}),
          },
        })
      }
      onView={(all) =>
        dispatch({
          type: "replace",
          screen: {
            kind: "reader",
            ...(s.source ? { source: s.source } : {}),
            ...(s.folder ? { folder: s.folder } : {}),
            ...(all ? { all: true } : {}),
          },
        })
      }
    />
  );
}

export function ExploreRoute() {
  const { bridge, dispatch } = useShell();
  const [query] = useSearchParams();
  const at = parseScreen("/reader/explore", query.toString());
  const source = at.kind === "explore" ? at.source : undefined;
  return (
    <ExploreScreen
      bridge={bridge}
      source={source}
      onSource={(id) => dispatch({ type: "replace", screen: { kind: "explore", source: id } })}
    />
  );
}

export function SettingsRoute() {
  const c = useShell();
  const { tab } = useParams();
  const [query] = useSearchParams();
  const s = { siteId: useSiteId(), tab: tab as SettingsTab };
  const site = c.sites.find((x) => x.id === s.siteId);
  const onCadence = (id: SyncCadenceId) => {
    c.setCadence(id);
    writeCadence(c.preferences, id);
  };
  if (isAccountTab(s.tab)) {
    return (
      <AccountSettings
        bridge={c.bridge}
        tab={s.tab}
        appearance={<ThemeSwitch />}
        site={site}
        sites={c.sites}
        accounts={c.accounts}
        onTab={(t) =>
          c.dispatch({ type: "replace", screen: { kind: "settings", siteId: s.siteId, tab: t } })
        }
        onAccountsChanged={c.setAccounts}
        onSitesChanged={() => void c.bridge.listSites().then(c.setSites, () => {})}
        onAddGit={() => c.go({ kind: "onboarding", step: "sign-in", fromSettings: s.siteId })}
        onOpenSite={(id, tab) => c.go({ kind: "settings", siteId: id, tab: tab ?? "openweb" })}
        syncCadence={c.cadence}
        onSyncCadence={onCadence}
      />
    );
  }
  return (
    <Settings
      only="site"
      openCollection={query.get("edit") ?? undefined}
      bridge={c.bridge}
      site={site}
      accounts={c.accounts}
      tab={s.tab}
      onTab={(tab) =>
        c.dispatch({ type: "replace", screen: { kind: "settings", siteId: s.siteId, tab } })
      }
      onAccountsChanged={c.setAccounts}
      onOpenAccounts={(tab) => c.go({ kind: "settings", siteId: "", tab })}
      onSitesChanged={() => void c.bridge.listSites().then(c.setSites, () => {})}
      onSchemaChanged={() => void c.refreshSite(s.siteId, false)}
      onSiteRemoved={(id) => {
        const rest = c.sites.filter((x) => x.id !== id);
        c.setSites(rest);
        // The last site going is not first run: Home, where Accounts stays reachable.
        if (rest.length === 0) {
          c.setSiteId("");
          c.dispatch({ type: "replace", screen: { kind: "home" } });
        } else c.setSiteId(rest[0].id);
      }}
      onAddGit={() => c.go({ kind: "onboarding", step: "sign-in", fromSettings: s.siteId })}
      syncCadence={c.cadence}
      onSyncCadence={onCadence}
    />
  );
}
