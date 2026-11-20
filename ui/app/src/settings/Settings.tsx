import type { ReactNode } from "react";
import type { Account, Bridge, SiteSummary } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { GitIdentities } from "./GitIdentities";
import { StorageIdentities } from "./StorageIdentities";
import { SiteSettings } from "./SiteSettings";
import { Seo } from "./Seo";
import { AtprotoIdentities } from "./AtprotoIdentities";
import { Collections } from "./Collections";
import { Feed } from "./Feed";
import { SyncSettings } from "./SyncSettings";
import type { SyncCadenceId } from "../sync/cadence";

export type SettingsTab = "git" | "appearance" | "storage" | "site" | "collections" | "feed" | "seo" | "atproto" | "sync";

export interface SettingsTabInfo {
  id: SettingsTab;
  label: string;
  /** The sidebar group: account-wide, about this device, or about the open site. */
  group: "accounts" | "app" | "site";
  icon: "git" | "storage" | "atproto" | "appearance" | "sync" | "site" | "collections" | "feed" | "seo";
  /** The badge colour, from the canvas. */
  color: string;
}

export const SETTINGS_TABS: SettingsTabInfo[] = [
  { id: "git", label: "GitHub & git identities", group: "accounts", icon: "git", color: "#24292f" },
  { id: "storage", label: "Object storage", group: "accounts", icon: "storage", color: "#0f766e" },
  { id: "atproto", label: "atproto", group: "accounts", icon: "atproto", color: "#1d4ed8" },
  { id: "appearance", label: "Appearance", group: "app", icon: "appearance", color: "#6b7280" },
  { id: "sync", label: "Sync & offline", group: "app", icon: "sync", color: "#6b7280" },
  { id: "site", label: "Site", group: "site", icon: "site", color: "#2f6f5e" },
  { id: "collections", label: "Collections", group: "site", icon: "collections", color: "#7a3e8f" },
  { id: "feed", label: "Feed", group: "site", icon: "feed", color: "#b45309" },
  { id: "seo", label: "SEO", group: "site", icon: "seo", color: "#2252b8" },
];

export const settingsLabel = (tab: SettingsTab) => SETTINGS_TABS.find((t) => t.id === tab)?.label ?? "Settings";

export interface SettingsProps {
  bridge: Bridge;
  /** The theme control (it lives in the app shell). */
  appearance?: ReactNode;
  /** Where the section list lives: here as tabs, or in the app's sidebar. */
  nav?: "tabs" | "sidebar";
  site?: SiteSummary;
  accounts: Account[];
  tab: SettingsTab;
  onTab(tab: SettingsTab): void;
  onAccountsChanged(accounts: Account[]): void;
  /** Sites changed (e.g. bindings); reload them. */
  onSitesChanged(): void;
  /** The site's collections changed; reload its schema. */
  onSchemaChanged?(): void;
  /** The site was removed from this device. */
  onSiteRemoved?(siteId: string): void;
  /** Start the git sign-in flow. */
  onAddGit(): void;
  /** How often the app syncs in the background, on this device. */
  syncCadence: SyncCadenceId;
  onSyncCadence(id: SyncCadenceId): void;
}

/** Identities: git sign-ins, object storage accounts, this site's choices, and Atproto (later). */
export function Settings(p: SettingsProps) {
  return (
    <section className="pr-settings">
      <PageHeader title={p.nav === "sidebar" ? settingsLabel(p.tab) : "Settings"} />
      {p.nav !== "sidebar" && <div role="tablist" aria-label="Settings" className="pr-settings-tabs">
        {SETTINGS_TABS.map((t) => (
          <button
            key={t.id} type="button" role="tab" id={`pr-tab-${t.id}`} aria-selected={p.tab === t.id} aria-controls="pr-settings-panel"
            onClick={() => p.onTab(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>}
      <div role="tabpanel" id="pr-settings-panel" aria-labelledby={`pr-tab-${p.tab}`}>
        {p.tab === "appearance" && (
          <section className="pr-set-section">
            <h2>Theme</h2>
            <p>Light, dark, or follow the system. Kept on this device.</p>
            <div className="pr-module pr-set-card">{p.appearance ?? <p>The theme control is part of the app.</p>}</div>
          </section>
        )}
        {p.tab === "git" && <GitIdentities bridge={p.bridge} accounts={p.accounts} onChanged={p.onAccountsChanged} onAdd={p.onAddGit} />}
        {p.tab === "storage" && <StorageIdentities bridge={p.bridge} />}
        {p.tab === "site" && (p.site
          ? <SiteSettings bridge={p.bridge} site={p.site} accounts={p.accounts} onChanged={p.onSitesChanged} onRemoved={p.onSiteRemoved} />
          : <p>Add a site first.</p>)}
        {p.tab === "collections" && (p.site
          ? <Collections bridge={p.bridge} site={p.site} onChanged={() => p.onSchemaChanged?.()} />
          : <p>Add a site first.</p>)}
        {p.tab === "feed" && (p.site ? <Feed bridge={p.bridge} site={p.site} /> : <p>Add a site first.</p>)}
        {p.tab === "seo" && (p.site ? <Seo bridge={p.bridge} site={p.site} onSchemaChanged={() => p.onSchemaChanged?.()} /> : <p>Add a site first.</p>)}
        {p.tab === "atproto" && <AtprotoIdentities bridge={p.bridge} />}
        {p.tab === "sync" && <SyncSettings bridge={p.bridge} site={p.site} cadence={p.syncCadence} onCadence={p.onSyncCadence} onSitesChanged={p.onSitesChanged} />}
      </div>
    </section>
  );
}
