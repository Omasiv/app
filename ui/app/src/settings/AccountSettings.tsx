import { useEffect, useState, type ReactNode } from "react";
import type { Account, Bridge, SiteSummary } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
import { TabStrip } from "../shell/TabStrip";
import type { SyncCadenceId } from "../sync/cadence";
import { GithubAccounts } from "./GithubAccounts";
import { GitIdentities } from "./GitIdentities";
import { StorageIdentities } from "./StorageIdentities";
import { AtprotoIdentities } from "./AtprotoIdentities";
import { DeployHostAccounts } from "./DeployHost";
import { SyncSettings } from "./SyncSettings";
import { RepositorySettings } from "./RepositorySettings";
import { KeyboardShortcuts } from "./KeyboardShortcuts";
import { settingsLabel, type SettingsTab } from "./settingsTabs";

export interface AccountSettingsProps {
  bridge: Bridge;
  tab: SettingsTab;
  /** Called when another tab is chosen. */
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
}

const SECTIONS: { tab: SettingsTab; title: string; help?: string; words?: string }[] = [
  { tab: "git", title: "Git host accounts", help: "GitHub and GitLab sign-ins, used to clone, push and read deploy status (GitHub).", words: "sign in sign out token" },
  { tab: "identities", title: "Git identities", help: "The name and email on commits the app makes.", words: "author commit email name" },
  { tab: "storage", title: "Object storage", help: "S3-compatible buckets for large media. Secrets stay in the system keychain.", words: "s3 r2 bucket media keys" },
  { tab: "atproto", title: "atproto", help: "Accounts for Standard.site documents and Bluesky posts.", words: "bluesky standard.site handle did" },
  { tab: "deploy-hosts", title: "Deploy hosts", help: "Hosting providers (Cloudflare) the app reads build status and logs from. Each site picks its project in its own Settings > Deploy.", words: "cloudflare pages workers netlify vercel token builds logs" },
  { tab: "library", title: "Library repository", help: "Where saved links are kept: on this device, and on a repository if you connect one.", words: "library saved links unlink remove" },
  { tab: "reader", title: "Reader repository", help: "Where your feed subscriptions are kept: on this device, and on a repository if you connect one.", words: "reader feeds subscriptions rss unlink remove" },
  { tab: "appearance", title: "Theme", help: "Light, dark, or follow the system. Kept on this device.", words: "appearance dark light" },
  { tab: "keyboard", title: "Keyboard", help: "The shortcuts in effect on this screen.", words: "shortcuts keys" },
  { tab: "sync", title: "Sync & offline", help: "How often saves go to the host, kept on this device.", words: "background offline history commits" },
];

/** The account and app settings: a strip of tabs, one section shown at a time. */
export function AccountSettings(p: AccountSettingsProps) {
  const [online, setOnline] = useState(typeof navigator === "undefined" ? true : navigator.onLine);
  useEffect(() => {
    const on = () => setOnline(true), off = () => setOnline(false);
    window.addEventListener("online", on);
    window.addEventListener("offline", off);
    return () => {
      window.removeEventListener("online", on);
      window.removeEventListener("offline", off);
    };
  }, []);
  const body = (tab: SettingsTab) => {
    switch (tab) {
      case "git": return <GithubAccounts bridge={p.bridge} accounts={p.accounts} sites={p.sites} onChanged={p.onAccountsChanged} onAdd={p.onAddGit} />;
      case "identities": return <GitIdentities bridge={p.bridge} accounts={p.accounts} sites={p.sites} onChanged={p.onAccountsChanged} onAdd={p.onAddGit} identitiesOnly />;
      case "storage": return <StorageIdentities bridge={p.bridge} sites={p.sites} />;
      case "atproto": return <AtprotoIdentities bridge={p.bridge} sites={p.sites} />;
      case "deploy-hosts": return <DeployHostAccounts bridge={p.bridge} />;
      case "library": return <RepositorySettings bridge={p.bridge} accounts={p.accounts} kind="library" />;
      case "reader": return <RepositorySettings bridge={p.bridge} accounts={p.accounts} kind="reader" />;
      case "keyboard": return <KeyboardShortcuts />;
      case "appearance": return <div className="pr-module pr-set-card">{p.appearance ?? <p>The theme control is part of the app.</p>}</div>;
      default: return <div className="pr-module pr-set-card"><SyncSettings cadence={p.syncCadence} onCadence={p.onSyncCadence} /></div>;
    }
  };

  const section = SECTIONS.find((x) => x.tab === p.tab) ?? SECTIONS[0]!;
  const tabBar = (
    <TabStrip label="Account and app settings" choice={section.tab} className="pr-ss-tabs">
      {SECTIONS.map((t) => (
        <button key={t.tab} type="button" role="tab" id={`pr-tab-${t.tab}`} aria-selected={section.tab === t.tab} aria-controls="pr-settings-panel" onClick={() => p.onTab(t.tab)}>
          {settingsLabel(t.tab)}
        </button>
      ))}
    </TabStrip>
  );
  return (
    <section className="pr-settings pr-account-settings" aria-label="Accounts and settings">
      <PageHeader title="Settings" info={tabBar} />
      <section id="pr-settings-panel" role="tabpanel" aria-labelledby={`pr-tab-${section.tab}`} data-tab={section.tab} className="pr-set-section" aria-label={section.title}>
        <h2>{section.title}</h2>
        {section.help && <p>{section.help}</p>}
        {body(section.tab)}
      </section>
      <div className="pr-status-pill"><span className={online ? "pr-ok-dot" : "pr-bad-dot"} aria-hidden="true" />{online ? "Online" : "Offline"}<span>Secrets in system keychain</span></div>
    </section>
  );
}
