/** An atproto account signed in on this device. Its session stays in the keychain. */
export interface AtprotoIdentity {
  id: string;
  handle: string;
  did: string;
  pds: string;
  createdAt: string;
  /** This device's session may write likes. false: sign in again to allow likes and replies. */
  canReact?: boolean;
}
/** How one collection publishes to atproto. */
export interface AtprotoCollection {
  /** "all": every published entry; "explicit": entries opt in. */
  publish: "all" | "explicit";
  /** Path on the site, with {slug} and optionally {year} {month} {day}. */
  url: string;
}
/** A site's committed atproto settings (.pressroom/atproto.yml). */
export interface AtprotoSettings {
  did: string;
  publication: string;
  url: string;
  key: string;
  wellKnown: string;
  collections: Record<string, AtprotoCollection>;
}
export interface AtprotoSiteStatus {
  /** Absent when atproto is off. */
  settings?: AtprotoSettings;
  suggestion: AtprotoSettings;
  /** This device's identity for settings.did; absent = sign in as it. */
  identityId?: string;
  handle?: string;
  /** The publication record's, when it could be read. */
  name?: string;
  description?: string;
  /** The settings file is invalid: atproto is off until it is fixed or turned off. */
  error?: string;
}
export interface AtprotoSettingsInput {
  /** enableAtproto only. */
  identityId: string;
  url: string;
  name: string;
  description?: string;
  key?: string;
  wellKnown?: string;
  collections: Record<string, AtprotoCollection>;
}
/** A sign-in waiting in the browser: open authUrl, then waitAtprotoSignIn. */
export interface AtprotoSignIn {
  id: string;
  authUrl: string;
}
/** "pending": the entry names a record the PDS does not have yet (retry); "signed-out": sign in as the site's account. */
export type AtprotoState = "published" | "pending" | "signed-out" | "deleted";
export interface AtprotoOutcome {
  state: AtprotoState;
  uri?: string;
  detail?: string;
}
/** The suggested Bluesky post for an entry. */
export interface BlueskyPreview {
  /** The collection's template filled in for the entry. */
  text: string;
  /** The entry's address on the site; the post's card links it. */
  link: string;
  title: string;
  description: string;
  /** Repo path of the card thumbnail. */
  image?: string;
  /** Graphemes allowed. */
  limit: number;
  /** The body's images that can go with the post, in place of the card. */
  images?: PostImage[];
}
export interface BlueskyPost {
  uri: string;
  cid: string;
  /** The post on bsky.app. */
  url: string;
}
/** An entry's atproto state, for the editor. */
export interface EntryAtproto {
  /** The site publishes this collection to atproto. */
  enabled: boolean;
  /** The frontmatter key the app owns: hide it from the form. */
  key?: string;
  mode?: "all" | "explicit";
  optedIn: boolean;
  uri?: string;
  /** Absent: never published to atproto. */
  state?: AtprotoState;
  handle?: string;
}

/** One of the body's images a post can carry. */
export interface PostImage {
  /** As the body has it: a URL, or a path in the site. */
  src: string;
  alt?: string;
  /** Why it would be left out (only known for images in the site). */
  problem?: string;
}
