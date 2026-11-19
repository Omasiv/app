export type PreviewState = "stopped" | "unavailable" | "missing" | "starting" | "ready" | "failed";

/** Something the generator needs before it can run. The app never runs the command; the user does. */
export interface PreviewNeed {
  /** "Hugo", "Packages". */
  name: string;
  /** A program that must be on the PATH. */
  program?: string;
  /** A file or folder that must exist in the preview workspace. */
  path?: string;
  /** What to run to get it, ready to copy. */
  command: string;
  /** The install page. */
  url: string;
}

/** Something the preview lacks, in plain words. */
export interface PreviewLimit {
  kind: "large" | "submodule" | "network";
  text: string;
  count?: number;
  /** The first few paths. */
  paths?: string[];
  /** getCompleteSite can fix it. */
  fetchable: boolean;
}

export interface PreviewStatus {
  state: PreviewState;
  generator?: string;
  /** ready: where the generator answers. */
  url?: string;
  /** unavailable and failed: why. */
  message?: string;
  /** failed: the end of the generator's output. */
  log?: string;
  /** missing: what to get. */
  needs: PreviewNeed[];
  limits: PreviewLimit[];
}

/** Where to point the preview frame for an entry. */
export interface PreviewPage {
  url: string;
  /** Why it is the front page, not the entry's own page. */
  note?: string;
}
