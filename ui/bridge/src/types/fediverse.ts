import type { PostImage } from "./atproto";
/** A fediverse account signed in on this device. Its token stays in the keychain. */
export interface FediverseIdentity {
  id: string;
  /** The server, as https://host. */
  instance: string;
  /** alice@example.social */
  acct: string;
  accountId: string;
  displayName: string;
  avatar: string;
  createdAt: string;
  /** This device has no working session for the account: sign in again. */
  signedOut?: boolean;
}
/** A sign-in waiting in the browser: open authUrl, then waitFediverseSignIn. */
export interface FediverseSignIn {
  id: string;
  authUrl: string;
  /** The server refused the usual redirect: the user pastes the code it shows (submitFediverseCode). */
  needsCode: boolean;
}
/** How one collection posts. */
export interface FediverseCollection {
  /** "explicit": only entries posted by hand; "auto": every published entry not skipped; "off". */
  post: "explicit" | "auto" | "off";
  /** Path on the site, with {slug} and optionally {year} {month} {day}. */
  url: string;
  /** {title} {url} {summary} {tags} */
  template: string;
  visibility: "public" | "unlisted";
}
/** A site's committed fediverse settings (.pressroom/fediverse.yml). */
export interface FediverseSettings {
  acct: string;
  instance: string;
  url: string;
  key: string;
  collections: Record<string, FediverseCollection>;
}
export interface FediverseSiteStatus {
  on: boolean;
  /** Absent when posting is off. */
  settings?: FediverseSettings;
  suggestion: FediverseSettings;
  /** This device's identity for settings.acct; absent = sign in as it. */
  identity?: FediverseIdentity;
  /** The settings file is invalid: posting is off until it is fixed or turned off. */
  problem?: string;
}
export interface FediverseSettingsInput {
  /** "" keeps the current account. */
  identityId: string;
  /** "" keeps the current address. */
  url: string;
  /** "" keeps the current key (fixed once on). */
  key?: string;
  collections: Record<string, FediverseCollection>;
}
export interface FediversePreview {
  text: string;
  visibility: "public" | "unlisted";
  /** The entry's address on the site. */
  link: string;
  limit: number;
  /** Characters the text counts as (every link counts as the server's fixed length). */
  used: number;
  /** The body's images that go with the post. */
  images?: PostImage[];
}
export interface FediversePostInput {
  text: string;
  /** "" = the collection's. */
  visibility: "" | "public" | "unlisted";
  /** Post the text alone, without the body's images. */
  noImages?: boolean;
}
/** A post an entry has on the fediverse. */
export interface FediversePost {
  url: string;
  id: string;
  instance: string;
}
export interface FediverseCounts {
  replies: number;
  favourites: number;
  boosts: number;
}
/** html is the server's markup: sanitize it before showing it. */
export interface FediverseReply {
  id: string;
  url: string;
  authorAcct: string;
  authorName: string;
  avatar: string;
  html: string;
  at: string;
}
/** "off": the site or collection does not post; "ready": not posted yet; "posted"; "signedout": sign in again on this device. */
export type EntryFediverseState = "off" | "ready" | "posted" | "signedout";
export interface EntryFediverse {
  state: EntryFediverseState;
  post?: FediversePost;
  counts: FediverseCounts;
  replies: FediverseReply[];
  /** The server no longer has the post. */
  /** The post was made but its link is not on the entry yet; posting again only saves the link. */
  linkPending?: boolean;
  /** The post is on another server than this site's current account: its replies aren't fetched. */
  elsewhere?: boolean;
  gone?: boolean;
  /** The server could not be reached. */
  error?: string;
}
