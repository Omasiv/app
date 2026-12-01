import type { ReactNode } from "react";
import type { Account, Bridge, SiteSummary } from "@omasiv/bridge";
import { Icon } from "../reader/icons";
import { PageHeader } from "../shell/PageHeader";
import type { SyncCadenceId } from "../sync/cadence";
import { GithubAccounts } from "./GithubAccounts";
import { GitIdentities } from "./GitIdentities";
import { StorageIdentities } from "./StorageIdentities";
import { AtprotoIdentities } from "./AtprotoIdentities";
import { FediverseIdentities } from "./FediverseIdentities";
import { MicropubIdentities } from "./MicropubIdentities";
import { DevtoIdentities } from "./DevtoIdentities";
import { DeployHostAccounts } from "./DeployHost";
import { SyncSettings } from "./SyncSettings";
import { RepositorySettings } from "./RepositorySettings";
import { CaptureShortcut } from "./CaptureShortcut";
import { KeyboardShortcuts } from "./KeyboardShortcuts";
import { isServiceTab, settingsLabel, type SettingsTab } from "./settingsTabs";
import { AboutApp, AboutUpdates } from "../updates";
import { NotificationSettings } from "../notifications";

export interface AccountSettingsProps {
  bridge: Bridge;
  tab: SettingsTab;
  /** Kept for the caller; the sidebar changes the tab. */
  onTab(tab: SettingsTab): void;
  accounts: Account[];
  onAccountsChanged(accounts: Account[]): void;
  onAddGit(): void;
  appearance?: ReactNode;
  site?: SiteSummary;
  /** Every site on this device: what each account, identity and bucket is used for. */
  sites: SiteSummary[];
  syncCadence: SyncCadenceId;
  onSyncCadence(id: SyncCadenceId): void;
  onSitesChanged(): void;
  /** Open a site's settings (the link when an account can't be removed because that site uses it). */
  onOpenSite?(siteId: string, tab?: "deploy"): void;
}

type Part =
  | "capture"
  | "git"
  | "identities"
  | "storage"
  | "atproto"
  | "fediverse"
  | "micropub"
  | "devto"
  | "deploy-hosts"
  | "library"
  | "reader"
  | "appearance"
  | "keyboard"
  | "sync"
  | "notifications"
  | "about"
  | "updates";
const PAGES: Record<
  string,
  { part: Part; title: string; help?: string; icon?: "library" | "rss" }[]
> = {
  git: [
    {
      part: "git",
      title: "Git host accounts",
      help: "GitHub and GitLab sign-ins, used to clone, push and read deploy status.",
    },
    {
      part: "identities",
      title: "Git identities",
      help: "The name and email on commits the app makes.",
    },
  ],
  library: [
    {
      part: "library",
      icon: "library",
      title: "Library repository",
      help: "Where saved links are kept: on this device, and on a repository if you connect one.",
    },
    {
      part: "reader",
      icon: "rss",
      title: "Reader repository",
      help: "Where your feed subscriptions are kept: on this device, and on a repository if you connect one.",
    },
  ],
  about: [
    {
      part: "about",
      title: "About omasiv",
      help: "What this app is, and where its code and its releases are.",
    },
    {
      part: "updates",
      title: "Updates",
      help: "New versions download in the background and take effect when you restart.",
    },
  ],
  appearance: [
    {
      part: "appearance",
      title: "Theme",
      help: "Light, dark, or follow the system, and a colour palette. Kept on this device.",
    },
  ],
  keyboard: [
    { part: "keyboard", title: "Keyboard", help: "The shortcuts in effect on this screen." },
  ],
  capture: [
    {
      part: "capture",
      title: "Capture",
      help: "A shortcut that opens a quick-note window from any app. Kept on this device.",
    },
  ],
  sync: [
    {
      part: "sync",
      title: "Sync & offline",
      help: "How drafts and changes to your live site reach your host. Kept on this device.",
    },
  ],
  notifications: [
    {
      part: "notifications",
      title: "Notifications",
      help: "What may notify when omasiv is in the background. Kept on this device.",
    },
  ],
};

/** The account and app settings: a strip of tabs, one section shown at a time. */
export function AccountSettings(p: AccountSettingsProps) {
  const body = (tab: Part) => {
    switch (tab) {
      case "git":
        return (
          <GithubAccounts
            bridge={p.bridge}
            accounts={p.accounts}
            sites={p.sites}
            onChanged={p.onAccountsChanged}
            onAdd={p.onAddGit}
          />
        );
      case "identities":
        return (
          <GitIdentities
            bridge={p.bridge}
            accounts={p.accounts}
            sites={p.sites}
            onChanged={p.onAccountsChanged}
            onAdd={p.onAddGit}
            identitiesOnly
          />
        );
      case "storage":
        return <StorageIdentities bridge={p.bridge} sites={p.sites} />;
      case "atproto":
        return <AtprotoIdentities bridge={p.bridge} sites={p.sites} onOpenSite={p.onOpenSite} />;
      case "fediverse":
        return <FediverseIdentities bridge={p.bridge} sites={p.sites} onOpenSite={p.onOpenSite} />;
      case "devto":
        return <DevtoIdentities bridge={p.bridge} sites={p.sites} onOpenSite={p.onOpenSite} />;
      case "micropub":
        return <MicropubIdentities bridge={p.bridge} sites={p.sites} onOpenSite={p.onOpenSite} />;
      case "deploy-hosts":
        return <DeployHostAccounts bridge={p.bridge} sites={p.sites} onOpenSite={p.onOpenSite} />;
      case "library":
        return <RepositorySettings bridge={p.bridge} accounts={p.accounts} kind="library" />;
      case "reader":
        return <RepositorySettings bridge={p.bridge} accounts={p.accounts} kind="reader" />;
      case "keyboard":
        return <KeyboardShortcuts />;
      case "capture":
        return <CaptureShortcut bridge={p.bridge} />;
      case "about":
        return <AboutApp bridge={p.bridge} />;
      case "updates":
        return <AboutUpdates bridge={p.bridge} />;
      case "notifications":
        return <NotificationSettings bridge={p.bridge} />;
      case "appearance":
        return (
          <div className="pr-pref-theme">
            {p.appearance ?? <p>The theme control is part of the app.</p>}
          </div>
        );
      default:
        return <SyncSettings cadence={p.syncCadence} onCadence={p.onSyncCadence} />;
    }
  };

  // A service tab's page (ServicePage) carries its own title and line, so only its body is drawn here.
  if (isServiceTab(p.tab))
    return (
      <section className="pr-settings pr-account-settings" aria-label="Accounts and settings">
        <PageHeader title="Services" />
        {body(p.tab)}
      </section>
    );
  const parts = PAGES[p.tab] ?? PAGES.git!;
  return (
    <section className="pr-settings pr-account-settings" aria-label="Accounts and settings">
      <PageHeader title={settingsLabel(p.tab)} />
      {parts.map((x) => (
        <section
          key={x.part}
          id={`pr-set-${x.part}`}
          className="pr-set-section"
          aria-label={x.title}
        >
          <h2>
            {x.icon && (
              <span className="pr-set-h-ic" aria-hidden>
                <Icon name={x.icon} />
              </span>
            )}
            {x.title}
          </h2>
          {x.help && <p>{x.help}</p>}
          {body(x.part)}
        </section>
      ))}
    </section>
  );
}
