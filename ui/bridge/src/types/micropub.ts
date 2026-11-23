import type { PostImage } from "./atproto";
/** A Micropub endpoint with an access token on this device. The token stays in the keychain. */
export interface MicropubIdentity {
  id: string;
  /** The Micropub endpoint, https. */
  endpoint: string;
  /** The endpoint's host. */
  label: string;
  createdAt: string;
  /** This device has no working token: add one again. */
  signedOut?: boolean;
}
/** How one collection posts. */
export interface MicropubCollection {
  post: "explicit" | "auto" | "off";
  /** Path on the site, with {slug} and optionally {year} {month} {day}. */
  url: string;
  /** The post's content: {title} {url} {summary} {body} {tags} {date} or a field name. */
  template: string;
  /** Also send the entry's title as the post's name. */
  title: boolean;
  /** Also send the entry's tags as categories. */
  tags: boolean;
}
/** A site's committed Micropub settings (.pressroom/micropub.yml). */
export interface MicropubSettings {
  endpoint: string;
  url: string;
  key: string;
  collections: Record<string, MicropubCollection>;
}
export interface MicropubSiteStatus {
  on: boolean;
  settings?: MicropubSettings;
  suggestion: MicropubSettings;
  /** This device's account for settings.endpoint; absent = add its token. */
  identity?: MicropubIdentity;
  /** The settings file is invalid: posting is off until it is fixed or turned off. */
  problem?: string;
}
export interface MicropubSettingsInput {
  /** "" keeps the current account. */
  identityId: string;
  /** "" keeps the current address. */
  url: string;
  key?: string;
  collections: Record<string, MicropubCollection>;
}
export interface MicropubPreview {
  text: string;
  /** The entry's address on the site. */
  link: string;
  title: string;
  /** The title is sent as the post's name. */
  name: boolean;
  /** The tags sent as categories. */
  tags?: string[];
  /** 0: the server sets none. */
  limit: number;
  /** The body's images, sent by address for the server to fetch. */
  images?: PostImage[];
}
export interface MicropubPostInput {
  text: string;
  /** Post the text alone, without the body's images. */
  noImages?: boolean;
}
export interface MicropubPost {
  url: string;
}
