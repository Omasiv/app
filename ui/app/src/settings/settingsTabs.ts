export type ServiceTab =
  "storage" | "atproto" | "fediverse" | "micropub" | "devto" | "deploy-hosts";

export type SettingsTab =
  | "git"
  | ServiceTab
  | "library"
  | "appearance"
  | "keyboard"
  | "capture"
  | "sync"
  | "notifications"
  | "about"
  | "general"
  | "collections"
  | "media"
  | "deploy"
  | "openweb"
  | "feed"
  | "seo";

export interface SettingsTabInfo {
  id: SettingsTab;
  label: string;
  /** The sidebar group: account-wide, about this device, or about the open site. */
  group: "accounts" | "app" | "site";
  icon:
    | "git"
    | "library"
    | "person"
    | "keyboard"
    | "feed"
    | "storage"
    | "atproto"
    | "appearance"
    | "sync"
    | "site"
    | "settings"
    | "collections"
    | "feed"
    | "seo";
  /** The badge colour, from the canvas. */
  color: string;
}

export const SETTINGS_TABS: SettingsTabInfo[] = [
  { id: "git", label: "Git", group: "accounts", icon: "git", color: "#24292f" },
  { id: "storage", label: "Object storage", group: "accounts", icon: "storage", color: "#0f766e" },
  {
    id: "atproto",
    label: "Bluesky and Standard.site",
    group: "accounts",
    icon: "atproto",
    color: "#1d4ed8",
  },
  { id: "fediverse", label: "Fediverse", group: "accounts", icon: "feed", color: "#6364ff" },
  { id: "micropub", label: "Micropub", group: "accounts", icon: "sync", color: "#b45309" },
  { id: "devto", label: "dev.to", group: "accounts", icon: "feed", color: "#111827" },
  { id: "deploy-hosts", label: "Deploy hosts", group: "accounts", icon: "sync", color: "#c2410c" },
  {
    id: "library",
    label: "Library & Reader",
    group: "accounts",
    icon: "library",
    color: "#2252b8",
  },
  { id: "appearance", label: "Appearance", group: "app", icon: "appearance", color: "#6b7280" },
  { id: "keyboard", label: "Keyboard", group: "app", icon: "keyboard", color: "#475569" },
  { id: "capture", label: "Capture", group: "app", icon: "keyboard", color: "#7c5cbf" },
  { id: "sync", label: "Sync & offline", group: "app", icon: "sync", color: "#0f766e" },
  {
    id: "notifications",
    label: "Notifications",
    group: "app",
    icon: "settings",
    color: "#4f46e5",
  },
  { id: "about", label: "About & updates", group: "app", icon: "settings", color: "#475569" },
  { id: "general", label: "General", group: "site", icon: "site", color: "#2f6f5e" },
  { id: "collections", label: "Collections", group: "site", icon: "collections", color: "#7a3e8f" },
  { id: "media", label: "Media", group: "site", icon: "storage", color: "#0f766e" },
  { id: "deploy", label: "Deploy", group: "site", icon: "sync", color: "#c2410c" },
  { id: "openweb", label: "Open web", group: "site", icon: "atproto", color: "#1d4ed8" },
  { id: "feed", label: "Feed", group: "site", icon: "feed", color: "#b45309" },
  { id: "seo", label: "SEO", group: "site", icon: "seo", color: "#2252b8" },
];

const SERVICE_TABS: readonly ServiceTab[] = [
  "storage",
  "atproto",
  "fediverse",
  "micropub",
  "devto",
  "deploy-hosts",
];

export const isServiceTab = (tab: SettingsTab): tab is ServiceTab =>
  (SERVICE_TABS as readonly string[]).includes(tab);

/** The service tab that signs in or connects a cross-post destination (its id as the Outbox names it). */
export function serviceTabFor(dest: string): ServiceTab {
  switch (dest) {
    case "bluesky":
      return "atproto";
    case "fediverse":
      return "fediverse";
    case "micropub":
      return "micropub";
    case "devto":
      return "devto";
    default:
      return "storage";
  }
}

export const settingsLabel = (tab: SettingsTab) =>
  SETTINGS_TABS.find((t) => t.id === tab)?.label ?? "Settings";

/** Account and app settings are one scrolling page; the site's own settings are separate. */
export const isAccountTab = (tab: SettingsTab) =>
  SETTINGS_TABS.find((t) => t.id === tab)?.group !== "site";
