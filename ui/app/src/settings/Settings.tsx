import { useEffect, useState, type ReactNode } from "react";
import type { Account, Bridge, SiteSummary } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { GitIdentities } from "./GitIdentities";
import { StorageIdentities } from "./StorageIdentities";
import { SiteSettings } from "./SiteSettings";
import { Seo } from "./Seo";
import { AtprotoIdentities } from "./AtprotoIdentities";
import { Collections } from "./Collections";
import { MediaSettings } from "./MediaSettings";
import { Feed } from "./Feed";
import { SyncSettings } from "./SyncSettings";
import type { SyncCadenceId } from "../sync/cadence";
import { SETTINGS_TABS, type SettingsTab } from "./settingsTabs";
import { TabStrip } from "../shell/TabStrip";
import { SaveContext, type SaveState } from "./ss";
export { SETTINGS_TABS, settingsLabel, isAccountTab } from "./settingsTabs";
export type { SettingsTab } from "./settingsTabs";

export interface SettingsProps {
  bridge: Bridge;
  /** The theme control (it lives in the app shell). */
  appearance?: ReactNode;
  /** Show only this group of sections (the app shows the site's own; account sections are AccountSettings). */
  only?: "site";
  /** Opens this collection's editor on the Collections tab (from Health: set its page address). */
  openCollection?: string;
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

type SitePane = "site" | "collections" | "media" | "feed" | "seo" | "atproto" | "sync";
const SITE_PANES: { id: SitePane; label: string }[] = [
  { id: "site", label: "Site" },
  { id: "collections", label: "Collections" },
  { id: "media", label: "Media" },
  { id: "feed", label: "Feed" },
  { id: "seo", label: "SEO" },
  { id: "atproto", label: "atproto" },
  { id: "sync", label: "Sync & offline" },
];

/** The site's own settings, as the canvas: a header with Save changes, a pill of sections, and a column of cards. */
function SiteSettingsPage(p: SettingsProps) {
  const [pane, setPane] = useState<SitePane>((["site", "collections", "media", "feed", "seo"] as string[]).includes(p.tab) ? (p.tab as SitePane) : "site");
  const [save, setSave] = useState<SaveState | null>(null);
  const [counts, setCounts] = useState<{ collections?: number; atproto?: number }>({});
  const { bridge, site } = p;
  useEffect(() => {
    if (!site) return;
    let live = true;
    void Promise.all([bridge.getSchema(site.id).catch(() => null), bridge.listAtproto().catch(() => null)]).then(([sc, at]) => {
      if (live) setCounts({ collections: sc?.collections.length, atproto: at?.length });
    });
    return () => { live = false; };
  }, [bridge, site?.id]);
  const go = (id: SitePane) => {
    setPane(id);
    if (id === "site" || id === "collections" || id === "media" || id === "feed" || id === "seo") p.onTab(id);
  };
  const count = (id: SitePane) => (id === "collections" ? counts.collections : id === "atproto" ? counts.atproto : undefined);
  const tabBar = (
    <TabStrip label="Settings sections" choice={pane} className="pr-ss-tabs">
      {SITE_PANES.map((t) => (
        <button key={t.id} type="button" role="tab" id={`pr-tab-${t.id}`} aria-selected={pane === t.id} aria-controls="pr-settings-panel" onClick={() => go(t.id)}>
          {t.label}
          {count(t.id) ? <span className="pr-hl-count" aria-hidden="true">{count(t.id)}</span> : null}
        </button>
      ))}
    </TabStrip>
  );
  return (
    <SaveContext.Provider value={setSave}>
      <section className="pr-settings pr-ss-page">
        <PageHeader
          title="Site settings"
          info={tabBar}
          actions={save && (
            <button type="button" className="pr-primary" aria-disabled={!save.dirty || save.busy} disabled={!save.dirty || save.busy} onClick={() => void save.save()}>
              {save.busy ? "Saving…" : "Save changes"}
            </button>
          )}
        />
        <div role="tabpanel" id="pr-settings-panel" aria-labelledby={`pr-tab-${pane}`} className="pr-ss-col" key={pane}>
          {!site && <p>Add a site first.</p>}
          {site && pane === "site" && <SiteSettings bridge={bridge} site={site} accounts={p.accounts} onChanged={p.onSitesChanged} onRemoved={p.onSiteRemoved} />}
          {site && pane === "collections" && <Collections bridge={bridge} site={site} openCollection={p.openCollection} onChanged={() => p.onSchemaChanged?.()} />}
          {site && pane === "media" && <MediaSettings bridge={bridge} site={site} onChanged={() => p.onSchemaChanged?.()} />}
          {site && pane === "feed" && <Feed bridge={bridge} site={site} />}
          {site && pane === "seo" && <Seo bridge={bridge} site={site} onSchemaChanged={() => p.onSchemaChanged?.()} />}
          {site && pane === "atproto" && <AtprotoIdentities bridge={bridge} />}
          {site && pane === "sync" && <SyncSettings bridge={bridge} site={site} cadence={p.syncCadence} onCadence={p.onSyncCadence} onSitesChanged={p.onSitesChanged} />}
        </div>
      </section>
    </SaveContext.Provider>
  );
}

/** Identities: git sign-ins, object storage accounts, this site's choices, and Atproto (later). */
export function Settings(p: SettingsProps) {
  if (p.only === "site" || (["site", "collections", "media", "feed", "seo"] as string[]).includes(p.tab)) return <SiteSettingsPage {...p} />;
  return (
    <section className="pr-settings">
      <PageHeader title={p.only === "site" ? "Site settings" : "Settings"} />
      <div role="tablist" aria-label="Settings" className="pr-settings-tabs">
        {SETTINGS_TABS.filter((t) => (p.only ? t.group === p.only : t.id !== "library" && t.id !== "reader" && t.id !== "keyboard")).map((t) => (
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
