import type { AtprotoIdentity, BlueskyPost } from "./atproto";

/** How one collection posts to Bluesky. */
export interface BlueskyCollection {
  /** "explicit": only entries posted by hand; "auto": every published entry not skipped; "off". */
  post: "explicit" | "auto" | "off";
  /** Path on the site, with {slug} and optionally {year} {month} {day}. */
  url: string;
  /** {title} {url} {summary} {tags} */
  template: string;
  /** Attach a card linking the entry. */
  linkCard: boolean;
}
/** A site's committed Bluesky settings (.pressroom/bluesky.yml). Independent of Standard.site. */
export interface BlueskySettings {
  did: string;
  url: string;
  key: string;
  collections: Record<string, BlueskyCollection>;
}
export interface BlueskySiteStatus {
  on: boolean;
  /** Absent when posting is off. */
  settings?: BlueskySettings;
  suggestion: BlueskySettings;
  /** This device's account for settings.did; absent = sign in as it. */
  identity?: AtprotoIdentity;
  /** The settings file is invalid: posting is off until it is fixed or turned off. */
  problem?: string;
}
export interface BlueskySettingsInput {
  /** "" keeps the current account. */
  identityId: string;
  /** "" keeps the current address. */
  url: string;
  /** "" keeps the current key (fixed once on). */
  key?: string;
  collections: Record<string, BlueskyCollection>;
}
/** An entry's Bluesky state. */
export interface EntryBluesky {
  /** "off": the site or collection does not post; "ready": not posted yet; "signedout": this device lacks the account. */
  state: "off" | "ready" | "posted" | "signedout";
  post?: BlueskyPost;
  /** The frontmatter key the app owns for the link: hide it from the form. */
  key?: string;
}
