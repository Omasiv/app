import type { Field } from "./schema";

export type SEOPartState = "on" | "app" | "own" | "off" | "none" | "unknown";

/** A sitemap, robots.txt or social sharing tags. */
export interface SEOPart {
  state: SEOPartState;
  how: string;
  /** Where it is on the site. */
  path?: string;
  files?: string[];
  /** The app can turn it on (and, when on, off). */
  can: boolean;
  notes?: string[];
}

export interface SEOStatus {
  generator: string;
  sitemap: SEOPart;
  robots: SEOPart;
  social: SEOPart;
  siteUrl: string;
  /** Collections missing the fields the sharing tags read. */
  fields: { collection: string; missing: Field[] }[];
  recommended: Field[];
  /** Pass back as seen in saveSeo. */
  key: string;
}

export interface SEOChange {
  sitemap?: boolean;
  robots?: boolean;
  social?: boolean;
  siteUrl?: string;
}
