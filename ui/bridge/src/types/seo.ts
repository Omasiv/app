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

/** Where a site's build marker goes and whether it is on (ADR 0050). */
export interface BuildMarker {
  generator: string;
  supported: boolean;
  /** Repository path of the marker file. */
  file: string;
  /** Where the live site serves it. */
  path: string;
  on: boolean;
  /** The site's address as its config says; "" if unknown. */
  siteUrl: string;
  /** The address in the site's own config; siteUrl is the one the deploy check uses (set on this device, else this one). */
  configUrl: string;
}

export interface SEOChange {
  sitemap?: boolean;
  robots?: boolean;
  social?: boolean;
  siteUrl?: string;
}
