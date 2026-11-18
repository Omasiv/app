import type { Account, Bridge, SiteSummary } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { GitIdentities } from "./GitIdentities";
import { StorageIdentities } from "./StorageIdentities";
import { SiteSettings } from "./SiteSettings";
import { Seo } from "./Seo";
import { AtprotoIdentities } from "./AtprotoIdentities";
import { Collections } from "./Collections";
import { Feed } from "./Feed";

export type SettingsTab = "git" | "storage" | "site" | "collections" | "feed" | "seo" | "atproto";

const TABS: { id: SettingsTab; label: string }[] = [
  { id: "git", label: "Git" },
  { id: "storage", label: "Object storage" },
  { id: "site", label: "This site" },
  { id: "collections", label: "Collections" },
  { id: "feed", label: "Feed" },
  { id: "seo", label: "SEO" },
  { id: "atproto", label: "Atproto" },
];

export interface SettingsProps {
  bridge: Bridge;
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
}

/** Identities: git sign-ins, object storage accounts, this site's choices, and Atproto (later). */
export function Settings(p: SettingsProps) {
  return (
    <section className="pr-settings">
      <PageHeader title="Settings" />
      <div role="tablist" aria-label="Settings" className="pr-settings-tabs">
        {TABS.map((t) => (
          <button
            key={t.id} type="button" role="tab" id={`pr-tab-${t.id}`} aria-selected={p.tab === t.id} aria-controls="pr-settings-panel"
            onClick={() => p.onTab(t.id)}
          >
            {t.label}
          </button>
        ))}
      </div>
      <div role="tabpanel" id="pr-settings-panel" aria-labelledby={`pr-tab-${p.tab}`}>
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
      </div>
    </section>
  );
}
