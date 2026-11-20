import { Outlet } from "react-router";
import { Settings, } from "../settings";
import { LibraryScreen } from "../library";
import { EntryList, EntryScreen, NewEntry } from "../content";
import { Drafts } from "../drafts";
import { Health } from "../health";
import { FileScreen } from "../files";
import { Overview } from "../overview";
import { MediaLibrary } from "../media";
import { Taxonomies } from "../taxonomy";
import { writeCadence } from "../sync";
import { useShell } from "../shell/ShellContext";

/** Everything under /sites/:siteId: a broken config is shown once, above whichever page is open. */
export function SiteLayout() {
  const { schemaError } = useShell();
  return (
    <>
      {schemaError && (
        <div role="alert" className="pr-error">
          <p><strong>This site's config can't be read</strong>, so its collections aren't shown. Fix the file and Sync.</p>
          <p className="pr-path">{schemaError}</p>
        </div>
      )}
      <Outlet />
    </>
  );
}

export function OverviewRoute() {
  const { screen: s, bridge, site, generation, refresh, go } = useShell();
  if (s.kind !== "overview" || !site) return null;
  return (
    <Overview
      bridge={bridge} site={site} generation={generation + refresh}
      onOpenDrafts={() => go({ kind: "drafts", siteId: s.siteId })}
      onOpenHealth={() => go({ kind: "health", siteId: s.siteId })}
      onOpenActivity={(item) => (item.entry ? go({ kind: "entry", siteId: item.siteId, ref: item.entry }) : go({ kind: "drafts", siteId: item.siteId }))}
    />
  );
}

export function TaxonomiesRoute() {
  const { screen: s, bridge, collections, generation, refresh, onSaved, go } = useShell();
  if (s.kind !== "taxonomies") return null;
  return <Taxonomies key={s.siteId} bridge={bridge} siteId={s.siteId} collections={collections} generation={generation + refresh} onChanged={onSaved} onOpenDrafts={() => go({ kind: "drafts", siteId: s.siteId })} />;
}

export function MediaRoute() {
  const { screen: s, bridge, generation, refresh, onSaved } = useShell();
  if (s.kind !== "media") return null;
  return <MediaLibrary key={s.siteId} bridge={bridge} siteId={s.siteId} generation={generation + refresh} onChanged={onSaved} />;
}

export function CollectionRoute() {
  const { screen: s, bridge, collection, collections, generation, refresh, onCount, go } = useShell();
  if (s.kind !== "collection" || !collection) return null;
  return (
    <EntryList
      key={refresh} generation={generation}
      bridge={bridge} siteId={s.siteId} collection={collection} collections={collections} term={s.term}
      onOpen={(ref) => go({ kind: "entry", siteId: s.siteId, ref })} onCount={(n) => onCount(collection.name, n)}
      onNew={() => go({ kind: "new-entry", siteId: s.siteId, collection: collection.name })}
    />
  );
}

export function EntryRoute() {
  const c = useShell();
  const { screen: s, collection } = c;
  if (s.kind !== "entry" || !collection) return null;
  return (
    <EntryScreen
      key={s.ref.path} bridge={c.bridge} siteId={s.siteId} collection={collection} entryRef={s.ref} onDirty={c.setDirty} onSaved={c.onSaved}
      onChanged={c.onChanged}
      onGone={() => {
        c.onChanged();
        c.dispatch({ type: "replace", screen: { kind: "collection", siteId: s.siteId, collection: collection.name } });
      }}
      directConfirmed={c.directConfirmed} onDirectConfirmed={() => c.setDirectConfirmed(true)}
      generation={c.generation} onBusy={c.setBusy}
      collections={c.collections} onOpen={(ref) => c.go({ kind: "entry", siteId: s.siteId, ref })}
    />
  );
}

export function NewEntryRoute() {
  const { screen: s, bridge, collection, setDirty, onSaved, dispatch } = useShell();
  if (s.kind !== "new-entry" || !collection) return null;
  return (
    <NewEntry
      bridge={bridge} siteId={s.siteId} collection={collection} onDirty={setDirty}
      onCreated={(ref) => {
        onSaved();
        dispatch({ type: "replace", screen: { kind: "entry", siteId: s.siteId, ref } });
      }}
    />
  );
}

export function DraftsRoute() {
  const { screen: s, bridge, generation, refresh, onSaved, go } = useShell();
  if (s.kind !== "drafts") return null;
  return (
    <Drafts
      key={refresh} generation={generation} bridge={bridge} siteId={s.siteId} onChanged={onSaved}
      onOpen={(ref) => go({ kind: "entry", siteId: s.siteId, ref })} onOpenFile={(name) => go({ kind: "file", siteId: s.siteId, name })}
    />
  );
}

export function HealthRoute() {
  const { screen: s, bridge, generation, refresh, onSaved, go } = useShell();
  if (s.kind !== "health") return null;
  return (
    <Health
      key={refresh} generation={generation} bridge={bridge} siteId={s.siteId} onChanged={onSaved}
      onOpen={(ref) => go({ kind: "entry", siteId: s.siteId, ref })}
      onSettings={() => go({ kind: "settings", siteId: s.siteId, tab: "collections" })}
    />
  );
}

export function FileRoute() {
  const { screen: s, bridge, files, setDirty, onSaved, generation, setBusy } = useShell();
  const file = s.kind === "file" ? files.find((f) => f.name === s.name) : undefined;
  if (s.kind !== "file" || !file) return null;
  return <FileScreen key={s.name} bridge={bridge} siteId={s.siteId} file={file} onDirty={setDirty} onChanged={onSaved} generation={generation} onBusy={setBusy} />;
}

export function LibraryRoute() {
  const { screen: s, bridge, accounts, dispatch } = useShell();
  if (s.kind !== "library") return null;
  return (
    <LibraryScreen
      bridge={bridge} accounts={accounts} itemId={s.item}
      onOpen={(item) => dispatch({ type: "replace", screen: item ? { kind: "library", siteId: s.siteId, item } : { kind: "library", siteId: s.siteId } })}
    />
  );
}

export function SettingsRoute() {
  const c = useShell();
  const { screen: s } = c;
  if (s.kind !== "settings") return null;
  return (
    <Settings
      bridge={c.bridge} site={c.sites.find((x) => x.id === s.siteId)} accounts={c.accounts} tab={s.tab}
      onTab={(tab) => c.dispatch({ type: "replace", screen: { ...s, tab } })}
      onAccountsChanged={c.setAccounts}
      onSitesChanged={() => void c.bridge.listSites().then(c.setSites, () => {})}
      onSchemaChanged={() => void c.refreshSite(s.siteId, false)}
      onSiteRemoved={(id) => {
        const rest = c.sites.filter((x) => x.id !== id);
        c.setSites(rest);
        if (rest.length === 0) c.setSiteId("");
        if (rest.length === 0) c.dispatch({ type: "replace", screen: { kind: "onboarding", step: c.accounts.some((x) => x.auth === "github-app") ? "add-site" : "sign-in" } });
        else c.setSiteId(rest[0].id);
      }}
      onAddGit={() => c.go({ kind: "onboarding", step: "sign-in", fromSettings: s.siteId })}
      syncCadence={c.cadence}
      onSyncCadence={(id) => {
        c.setCadence(id);
        writeCadence(c.preferences, id);
      }}
    />
  );
}
