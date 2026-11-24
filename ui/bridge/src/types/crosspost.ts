/** Where an entry's post is. */
export interface CrossPost {
  url: string;
}
/** One cross-post destination as it applies to one entry (ADR 0056). */
export interface CrossDest {
  /** "bluesky", "fediverse" or "micropub"; the key a skip uses. */
  id: string;
  name: string;
  /** The collection's mode: "off", "explicit" (when asked) or "auto" (on publish). */
  mode: "off" | "explicit" | "auto";
  /** "off"; "ready": not posted yet; "posted"; "signedout": this device lacks the account. */
  state: "off" | "ready" | "posted" | "signedout";
  /** The entry opts out of automatic posting (`crosspost: {id: false}`). */
  skipped: boolean;
  /** The next publish posts it. */
  willAuto: boolean;
  /** The rule says Always, but this is a local site: it posts only when asked. */
  liveOnPush?: boolean;
  post?: CrossPost;
  /** The post exists on the service, but the entry has no link to it yet (ADR 0060). */
  linkUnsaved?: boolean;
  /** The Outbox's word on this post when it is not done: waiting, sending, ratelimited, stopped, failed or signedout. */
  queued?: string;
  queuedReason?: string;
}
/** What publishing a draft would send to one destination (ADR 0060). */
export interface CrossPreview {
  dest: string;
  name: string;
  /** The collection's rule: Ask me ("explicit") or Always ("auto"). */
  mode: "explicit" | "auto";
  /** The text; for a whole article, its title. */
  text: string;
  count: number;
  /** 0 when the service sets no limit. */
  limit: number;
  warnings: string[];
  /** "signedout" when this device has no working account. */
  blocked?: "signedout";
  /** The entry opts out; listed so it can be undone. */
  skipped: boolean;
  /** The whole entry is sent (an article). */
  whole?: boolean;
  /** How many of the body's images go with the post as attachments. */
  images?: number;
}
/** A text counted the way a destination counts it. */
export interface CrossCount {
  count: number;
  limit: number;
  over: number;
}
/** The destinations that apply to an entry. */
export interface EntryCrosspost {
  /** The frontmatter key the app owns for skips: hide it from the form. */
  key: string;
  destinations: CrossDest[];
}
/** What an automatic post did; a failure never fails the publish. */
export interface CrossOutcome {
  dest: string;
  state: "posted" | "failed" | "signedout";
  url?: string;
  detail?: string;
}

/** A post template to try on a collection's latest entry, as the settings form has it (not saved). */
export interface PostTemplateInput {
  kind: "bluesky" | "fediverse" | "micropub";
  collection: string;
  template: string;
  siteUrl: string;
  urlPattern: string;
}
/** The post a template makes. */
export interface PostTemplatePreview {
  text: string;
  /** As the service counts it. */
  count: number;
  /** 0: the destination sets none. */
  limit: number;
  /** False when the collection has no published entry: the text uses a placeholder. */
  hasEntry: boolean;
  /** The title of the entry used. */
  entry: string;
}
