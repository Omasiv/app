import { useEffect, useRef, useState, type ReactNode } from "react";
import type { Account, Bridge, SiteSummary } from "@pressroom/bridge";
import { PageHeader } from "../shell/PageHeader";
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
  /** Called when scrolling brings another section to the top. */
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

/** The account-level settings as one scrolling page: the sidebar jumps to a section, scrolling updates the sidebar. */
export function AccountSettings(p: AccountSettingsProps) {
  const shown = SECTIONS;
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
  const root = useRef<HTMLElement>(null);
  const jumped = useRef<{ tab: SettingsTab; at: number }>({ tab: p.tab, at: 0 });
  const current = useRef(p.tab);
  current.current = p.tab;

  // A click in the sidebar changes the tab: scroll that section to the top.
  useEffect(() => {
    if (jumped.current.tab === p.tab && jumped.current.at === 0) {
      jumped.current = { tab: p.tab, at: 1 };
    }
    const el = root.current?.querySelector<HTMLElement>(`#pr-set-${p.tab}`);
    if (!el || typeof el.scrollIntoView !== "function") return;
    // Scrolling that came from a section already at the top needs no move.
    if (el.getBoundingClientRect().top < 80 && el.getBoundingClientRect().top >= -2) return;
    jumped.current = { tab: p.tab, at: Date.now() };
    el.scrollIntoView({ block: "start" });
  }, [p.tab]);

  // Scrolling by hand: the section nearest the top becomes the open one.
  useEffect(() => {
    const el = root.current;
    if (!el || typeof IntersectionObserver === "undefined") return;
    const seen = new Map<string, number>();
    const io = new IntersectionObserver(
      (entries) => {
        for (const e of entries) seen.set((e.target as HTMLElement).dataset.tab ?? "", e.isIntersecting ? e.boundingClientRect.top : Infinity);
        if (Date.now() - jumped.current.at < 700) return;
        const top = [...seen].filter(([, y]) => y !== Infinity).sort((a, b) => a[1] - b[1])[0]?.[0] as SettingsTab | undefined;
        if (top && top !== current.current) p.onTab(top);
      },
      { rootMargin: "0px 0px -70% 0px" },
    );
    el.querySelectorAll("[data-tab]").forEach((n) => io.observe(n));
    return () => io.disconnect();
  }, []); // eslint-disable-line react-hooks/exhaustive-deps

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

  return (
    <section ref={root} className="pr-settings pr-account-settings" aria-label="Accounts and settings">
      <PageHeader title={settingsLabel(p.tab)} />
      {shown.map((s) => (
        <section key={s.tab} id={`pr-set-${s.tab}`} data-tab={s.tab} className="pr-set-section" aria-label={s.title}>
          <h2>{s.title}</h2>
          {s.help && <p>{s.help}</p>}
          {body(s.tab)}
        </section>
      ))}
      <div className="pr-status-pill"><span className={online ? "pr-ok-dot" : "pr-bad-dot"} aria-hidden="true" />{online ? "Online" : "Offline"}<span>Secrets in system keychain</span></div>
    </section>
  );
}
