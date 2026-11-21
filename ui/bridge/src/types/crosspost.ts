/** Where an entry's post is. */
export interface CrossPost {
  url: string;
}
/** One cross-post destination as it applies to one entry (ADR 0056). */
export interface CrossDest {
  /** "bluesky" or "fediverse"; the key a skip uses. */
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
  post?: CrossPost;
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
