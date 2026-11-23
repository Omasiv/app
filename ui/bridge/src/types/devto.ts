/** A dev.to account on this device. Its API key stays in the keychain. */
export interface DevtoIdentity {
  id: string;
  /** The dev.to username; a site's settings name it. */
  username: string;
  /** "@username". */
  label: string;
  createdAt: string;
  /** This device has no working key: add one again. */
  signedOut?: boolean;
}
/** How one collection posts. Nothing is sent that is not asked for. */
export interface DevtoCollection {
  post: "explicit" | "auto" | "off";
  /** Path on the site, with {slug} and optionally {year} {month} {day}. */
  url: string;
  /** Publish at once; off = saved as a draft on dev.to. */
  publish: boolean;
  /** Also send the entry's tags (the first four, cleaned). */
  tags: boolean;
  /** Also send the entry's image as the cover. */
  cover: boolean;
}
/** A site's committed dev.to settings (.pressroom/devto.yml). */
export interface DevtoSettings {
  /** The dev.to username it posts as; "" = this device's only account. */
  account?: string;
  url: string;
  key: string;
  collections: Record<string, DevtoCollection>;
}
export interface DevtoSiteStatus {
  on: boolean;
  settings?: DevtoSettings;
  suggestion: DevtoSettings;
  /** The account it posts as, on this device; absent = add its key. */
  identity?: DevtoIdentity;
  /** This device's dev.to accounts, to pick from. */
  identities: DevtoIdentity[];
  /** The settings file is invalid: posting is off until it is fixed or turned off. */
  problem?: string;
}
export interface DevtoSettingsInput {
  /** The dev.to username to post as; absent keeps the current one. */
  account?: string;
  /** "" keeps the current address. */
  url: string;
  key?: string;
  collections: Record<string, DevtoCollection>;
}
/** The article an entry would post. */
export interface DevtoPreview {
  title: string;
  /** The body, with links and images made absolute. */
  markdown: string;
  canonicalUrl: string;
  tags?: string[];
  cover?: string;
  /** False: saved as a draft on dev.to. */
  publish: boolean;
  /** What dev.to will probably not render (site shortcodes). */
  warnings?: string[];
}
export interface DevtoPost {
  url: string;
  id: number;
}
