import { createContext, useContext } from "react";
import type { PreferenceStore } from "@omasiv/theme";
import type { Account, Bridge, Collection, SchemaFile, SiteSummary } from "@omasiv/bridge";
import type { SyncCadenceId } from "../sync";
import type { Screen } from "./nav";
import type { NavAction, NavState } from "./useNav";

/** What the app's state offers its route components: sites, the open site's schema, navigation, saving. */
export interface ShellValue {
  bridge: Bridge;
  preferences?: PreferenceStore;
  nav: NavState;
  screen: Screen;
  dispatch(a: NavAction): void;
  go(screen: Screen): void;
  sites: SiteSummary[];
  /** The first site list has arrived; before it, a site can't be checked against the device. */
  sitesLoaded: boolean;
  setSites(f: SiteSummary[] | ((all: SiteSummary[]) => SiteSummary[])): void;
  accounts: Account[];
  setAccounts(a: Account[]): void;
  siteId: string;
  setSiteId(id: string): void;
  site?: SiteSummary;
  collections: Collection[];
  /** The collection the screen is about, once the site's schema has loaded. */
  collection?: Collection;
  /** The site the loaded schema (collections, files) belongs to. */
  schemaSite: string;
  files: SchemaFile[];
  draftCount: number;
  counts: Record<string, { drafts: number; conflicts: number; health: number }>;
  entryCounts: Record<string, number>;
  onCount(collection: string, n: number): void;
  /** Changes when something saved or published: lists reload. */
  refresh: number;
  /** Changes after each background sync. */
  generation: number;
  /** Changes when a background check brought new posts to the Reader. */
  feedGeneration: number;
  error: string;
  schemaError: string;
  refreshSite(id: string, land: boolean): Promise<void>;
  selectSite(id: string): void;
  onSaved(): void;
  onChanged(): void;
  setDirty(dirty: boolean): void;
  setBusy(busy: boolean): void;
  directConfirmed: boolean;
  setDirectConfirmed(v: boolean): void;
  cadence: SyncCadenceId;
  setCadence(id: SyncCadenceId): void;
  sidebarShown: boolean;
  toggleSidebar(): void;
  /** The Reader's reading mode: the sidebar folds and the chrome around the post dims. */
  reading: boolean;
  setReading(on: boolean): void;
  editing: boolean;
  syncing: boolean;
  sync(): void;
  status: string;
  syncedAt: number;
  /** A debug build: the developer tools exist. */
  dev: boolean;
  /** Developer tools: show onboarding as first run even though sites exist. */
  devFirstRun: boolean;
  setDevFirstRun(on: boolean): void;
  pendingSite: string;
  setPendingSite(id: string): void;
}

export const ShellContext = createContext<ShellValue | null>(null);

export function useShell(): ShellValue {
  const v = useContext(ShellContext);
  if (!v) throw new Error("useShell outside the app shell");
  return v;
}
