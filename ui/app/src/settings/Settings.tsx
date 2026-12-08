import { useEffect, useState, type ReactNode } from "react";
import type { Account, Bridge, SiteSummary } from "@omasiv/bridge";
import { Button, ChangesBar, CheckIcon, CloseIcon, IconButton, Tabs } from "@omasiv/components";
import { PageHeader } from "../shell/PageHeader";
import { SiteSettings } from "./SiteSettings";
import { Seo } from "./Seo";
import { Collections } from "./Collections";
import { MediaSettings } from "./MediaSettings";
import { MediaBindings } from "./MediaBindings";
import { DeployHost } from "./DeployHost";
import { BuildMarkerCard } from "./DeployCheck";
import { OpenWeb } from "./OpenWeb";
import { Feed } from "./Feed";
import type { SyncCadenceId } from "../sync/cadence";
import { SETTINGS_TABS, type ServiceTab, type SettingsTab } from "./settingsTabs";
import {
  ActionContext,
  EditorContext,
  SaveContext,
  type EditorState,
  type HeaderAction,
  type SaveState,
} from "./headerSave";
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
  /** Opens one of the account settings' service tabs (a service's sign-in or connect). */
  onOpenAccounts?(tab: ServiceTab): void;
  /** How often the app syncs in the background, on this device. */
  syncCadence: SyncCadenceId;
  onSyncCadence(id: SyncCadenceId): void;
}

type SitePane = "general" | "collections" | "media" | "deploy" | "openweb" | "feed" | "seo";
const SITE_PANES: { id: SitePane; label: string }[] = SETTINGS_TABS.filter(
  (t) => t.group === "site",
).map((t) => ({ id: t.id as SitePane, label: t.label }));
const isSitePane = (tab: string): tab is SitePane => SITE_PANES.some((t) => t.id === tab);

/** The site's own settings, as the canvas: a header with Save changes, a pill of sections, and a column of cards. */
function SiteSettingsPage(p: SettingsProps) {
  const [pane, setPane] = useState<SitePane>(isSitePane(p.tab) ? p.tab : "general");
  const [save, setSave] = useState<SaveState | null>(null);
  const [editor, setEditor] = useState<EditorState | null>(null);
  const [action, setAction] = useState<HeaderAction | null>(null);
  const [counts, setCounts] = useState<{ collections?: number }>({});
  const { bridge, site } = p;
  useEffect(() => {
    if (!site) return;
    let live = true;
    void bridge
      .getSchema(site.id)
      .catch(() => null)
      .then((sc) => {
        if (live) setCounts({ collections: sc?.collections.length });
      });
    return () => {
      live = false;
    };
  }, [bridge, site?.id]);
  const go = (id: SitePane) => {
    setPane(id);
    p.onTab(id);
  };
  const count = (id: SitePane) => (id === "collections" ? counts.collections : undefined);
  const tabBar = (
    <Tabs
      id="pr-settings"
      label="Settings sections"
      value={pane}
      onChange={go}
      tabs={SITE_PANES.map((t) => ({ value: t.id, label: t.label, count: count(t.id) }))}
    />
  );
  return (
    <SaveContext.Provider value={setSave}>
      <ActionContext.Provider value={setAction}>
        <EditorContext.Provider value={setEditor}>
          <section className="pr-settings pr-ss-page">
            {editor ? (
              <PageHeader
                title={editor.title}
                info={
                  <>
                    <Button variant="ghost" size="small" onPress={editor.back}>
                      Collections
                    </Button>
                    <span className="ss-mono">{editor.subtitle}</span>
                  </>
                }
                actions={
                  <>
                    <IconButton label="Cancel" size="pill" tone="filled" onPress={editor.cancel}>
                      <CloseIcon size={16} />
                    </IconButton>
                    <IconButton
                      label={editor.doneLabel}
                      size="pill"
                      tone="primary"
                      onPress={editor.done}
                    >
                      <CheckIcon size={16} />
                    </IconButton>
                  </>
                }
              />
            ) : (
              <PageHeader
                title="Site settings"
                info={tabBar}
                actions={
                  action && (
                    <IconButton
                      label={action.label}
                      size="pill"
                      tone="primary"
                      onPress={action.onPress}
                    >
                      {action.icon}
                    </IconButton>
                  )
                }
              />
            )}
            <div
              role="tabpanel"
              id="pr-settings-panel"
              aria-labelledby={`pr-settings-tab-${pane}`}
              className="pr-ss-col"
              key={pane}
            >
              {!site && <p>Add a site first.</p>}
              {site && pane === "general" && (
                <SiteSettings
                  bridge={bridge}
                  site={site}
                  accounts={p.accounts}
                  onChanged={p.onSitesChanged}
                  onRemoved={p.onSiteRemoved}
                />
              )}
              {site && pane === "collections" && (
                <Collections
                  bridge={bridge}
                  site={site}
                  openCollection={p.openCollection}
                  onChanged={() => p.onSchemaChanged?.()}
                />
              )}
              {site && pane === "media" && (
                <>
                  <MediaSettings
                    bridge={bridge}
                    site={site}
                    onChanged={() => p.onSchemaChanged?.()}
                  />
                  <MediaBindings bridge={bridge} site={site} onChanged={p.onSitesChanged} />
                </>
              )}
              {site && pane === "deploy" && (
                <>
                  <DeployHost
                    bridge={bridge}
                    site={site}
                    onOpenAccounts={p.onOpenAccounts ?? (() => undefined)}
                  />
                  <BuildMarkerCard bridge={bridge} site={site} />
                </>
              )}
              {site && pane === "openweb" && (
                <OpenWeb
                  bridge={bridge}
                  site={site}
                  onChanged={p.onSitesChanged}
                  onOpenServices={p.onOpenAccounts ?? (() => undefined)}
                />
              )}
              {site && pane === "feed" && <Feed bridge={bridge} site={site} />}
              {site && pane === "seo" && (
                <Seo bridge={bridge} site={site} onSchemaChanged={() => p.onSchemaChanged?.()} />
              )}
            </div>
            {save?.dirty && (
              <ChangesBar
                summary={
                  save.changes?.length
                    ? `${save.changes.length} ${save.changes.length === 1 ? "change" : "changes"} to save`
                    : "Unsaved changes"
                }
                changes={save.changes}
                busy={save.busy}
                onSave={() => void save.save()}
                onDiscard={save.discard}
              />
            )}
          </section>
        </EditorContext.Provider>
      </ActionContext.Provider>
    </SaveContext.Provider>
  );
}

/** A site's own settings (account and app settings are AccountSettings). */
export function Settings(p: SettingsProps) {
  return <SiteSettingsPage {...p} />;
}
