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
import { SETTINGS_TABS, type SettingsTab } from "./settingsTabs";
export { SETTINGS_TABS, settingsLabel, isAccountTab } from "./settingsTabs";
export type { SettingsTab } from "./settingsTabs";

export interface SettingsProps {
  bridge: Bridge;
  /** The theme control (it lives in the app shell). */
  appearance?: ReactNode;
  /** Show only this group of sections (the app shows the site's own; account sections are AccountSettings). */
  only?: "site";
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
      <PageHeader title={p.only === "site" ? "Site settings" : "Settings"} />
      <div role="tablist" aria-label="Settings" className="pr-settings-tabs">
        {SETTINGS_TABS.filter((t) => (p.only ? t.group === p.only : t.id !== "reader" && t.id !== "keyboard")).map((t) => (
          <button
            key={t.id} type="button" role="tab" id={`pr-tab-${t.id}`} aria-selected={p.tab === t.id} aria-controls="pr-settings-panel"
            onClick={() => p.onTab(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>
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
