export type SettingsTab = "git" | "identities" | "library" | "reader" | "keyboard" | "appearance" | "storage" | "deploy-hosts" | "general" | "collections" | "media" | "deploy" | "publishing" | "feed" | "seo" | "atproto" | "sync";

export interface SettingsTabInfo {
  id: SettingsTab;
  label: string;
  /** The sidebar group: account-wide, about this device, or about the open site. */
  group: "accounts" | "app" | "site";
  icon: "git" | "library" | "person" | "keyboard" | "feed" | "storage" | "atproto" | "appearance" | "sync" | "site" | "collections" | "feed" | "seo";
  /** The badge colour, from the canvas. */
  color: string;
}

export const SETTINGS_TABS: SettingsTabInfo[] = [
  { id: "git", label: "Git hosts", group: "accounts", icon: "git", color: "#24292f" },
  { id: "identities", label: "Git identities", group: "accounts", icon: "person", color: "#c2410c" },
  { id: "storage", label: "Object storage", group: "accounts", icon: "storage", color: "#0f766e" },
  { id: "atproto", label: "atproto", group: "accounts", icon: "atproto", color: "#1d4ed8" },
  { id: "deploy-hosts", label: "Deploy hosts", group: "accounts", icon: "sync", color: "#c2410c" },
  { id: "library", label: "Library repository", group: "accounts", icon: "library", color: "#2252b8" },
  { id: "reader", label: "Reader repository", group: "accounts", icon: "feed", color: "#b45309" },
  { id: "appearance", label: "Appearance", group: "app", icon: "appearance", color: "#6b7280" },
  { id: "keyboard", label: "Keyboard", group: "app", icon: "keyboard", color: "#6b7280" },
  { id: "sync", label: "Sync & offline", group: "app", icon: "sync", color: "#6b7280" },
  { id: "general", label: "General", group: "site", icon: "site", color: "#2f6f5e" },
  { id: "collections", label: "Collections", group: "site", icon: "collections", color: "#7a3e8f" },
  { id: "media", label: "Media", group: "site", icon: "storage", color: "#0f766e" },
  { id: "deploy", label: "Deploy", group: "site", icon: "sync", color: "#c2410c" },
  { id: "publishing", label: "Publishing", group: "site", icon: "atproto", color: "#1d4ed8" },
  { id: "feed", label: "Feed", group: "site", icon: "feed", color: "#b45309" },
  { id: "seo", label: "SEO", group: "site", icon: "seo", color: "#2252b8" },
];

export const settingsLabel = (tab: SettingsTab) => SETTINGS_TABS.find((t) => t.id === tab)?.label ?? "Settings";


/** Account and app settings are one scrolling page; the site's own settings are separate. */
export const isAccountTab = (tab: SettingsTab) => SETTINGS_TABS.find((t) => t.id === tab)?.group !== "site";
