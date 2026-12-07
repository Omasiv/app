import type { EntryRef } from "@omasiv/bridge";

/** Which saved items the Library lists: the sidebar sets it. */
export type LibraryFilter = "highlights" | "discussion" | "nocopy" | "hn" | "other";

export type Screen =
  | { kind: "loading" }
  /** Every site with its counts, and activity across them. */
  | { kind: "home" }
  /** Developer tools (debug builds only): open the gated screens on demand. */
  | { kind: "dev" }
  | {
      kind: "onboarding";
      step: "sign-in" | "add-site";
      /** Started from Settings: go back there after signing in. */ fromSettings?: string;
    }
  | {
      kind: "collection";
      siteId: string;
      collection: string;
      term?: { field: string; value: string };
    }
  | { kind: "entry"; siteId: string; ref: EntryRef; line?: number }
  | {
      kind: "new-entry";
      siteId: string;
      collection: string;
      /** A Planned node of a map that this draft will become. */
      plan?: { mapId: string; key: string };
    }
  | { kind: "overview"; siteId: string }
  | { kind: "media"; siteId: string }
  | { kind: "taxonomies"; siteId: string }
  | { kind: "drafts"; siteId: string }
  | { kind: "health"; siteId: string }
  | { kind: "deploys"; siteId: string }
  | { kind: "file"; siteId: string; name: string }
  /** The account-wide library: not inside any site. */
  | { kind: "library"; item?: string; filter?: LibraryFilter }
  | { kind: "library-notes"; noteId?: string }
  | { kind: "library-scratchpad" }
  /** Mind maps: the list; `create` opens the new-map dialog over it. */
  | { kind: "library-maps"; create?: boolean }
  | { kind: "library-map"; mapId: string }
  /** The Reader: account-wide. `all` shows read items too; `source` or `folder` narrows the list. */
  | { kind: "explore"; source?: string }
  | { kind: "reader"; source?: string; folder?: string; item?: string; all?: boolean }
  | {
      kind: "settings";
      siteId: string;
      tab:
        | "git"
        | "storage"
        | "atproto"
        | "fediverse"
        | "micropub"
        | "devto"
        | "deploy-hosts"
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
      edit?: string;
    };
