/** One collection in a feed the app writes (Astro, Eleventy). url: Astro entry address pattern, /posts/{slug}/. */
export interface FeedSource {
  name: string;
  path?: string;
  url?: string;
  date?: string;
}

/** A site's RSS feed essentials. limit 0 = every entry. */
export interface FeedSettings {
  enabled: boolean;
  title: string;
  description: string;
  limit: number;
  fullContent: boolean;
  collections: FeedSource[];
  siteUrl: string;
}

/** Which settings the site's feed lets the app change. */
export type FeedCan = {
  [
    K in "enabled" | "title" | "description" | "limit" | "fullContent" | "collections" | "siteUrl"
  ]: boolean;
};

/**
 * builtin: the generator's own feed (Hugo, Zola, jekyll-feed); app: a feed file the app wrote;
 * custom: the site's own feed, not edited; none: no feed, can be set up; unknown: no feed, can't.
 */
export type FeedKind = "builtin" | "app" | "custom" | "none" | "unknown";

export interface FeedStatus {
  generator: string;
  kind: FeedKind;
  how: string;
  feedPath: string;
  files: string[];
  settings: FeedSettings;
  can: FeedCan;
  fixed?: string[];
  notes?: string[];
  /** For a site's own feed (kind custom): which settings were read from its files; the rest are unknown. */
  read: FeedCan;
  /** The start of that feed's file, and which file it is. */
  preview?: string;
  previewFile?: string;
}
