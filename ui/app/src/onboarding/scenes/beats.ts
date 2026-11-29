export type BeatId = "signin" | "repository" | "setup" | "adding" | "found" | "local";

export interface Beat {
  id: BeatId;
  caption: string;
  seconds: number;
}

export const BEATS: Record<BeatId, Beat> = {
  signin: {
    id: "signin",
    caption: "Your sign-in stays in the system keychain.",
    seconds: 6,
  },
  repository: {
    id: "repository",
    caption: "Pick the repository your site lives in.",
    seconds: 6,
  },
  setup: {
    id: "setup",
    caption: "We recognise your site generator from its files.",
    seconds: 6,
  },
  adding: {
    id: "adding",
    caption: "Files come down to this computer. Nothing is copied to a service.",
    seconds: 6,
  },
  found: {
    id: "found",
    caption: "Your collections are ready. Drafts sync privately, and it works offline.",
    seconds: 6,
  },
  local: {
    id: "local",
    caption: "Your folder is read in place. No account needed.",
    seconds: 6,
  },
};

// The found beat on a local site: a folder has no sync (ADR 0063), so the sync caption would be false.
export const FOUND_LOCAL_CAPTION = "Your folder stays where it is. Nothing syncs.";

export const WELCOME: { caption: string; seconds: number } = {
  caption:
    "You write a post, it goes into your repository, and your host builds the page. No server in between.",
  seconds: 10,
};

const BEAT_IDS: readonly BeatId[] = ["signin", "repository", "setup", "adding", "found", "local"];

// Maps an add-site flow step to its scene beat. "welcome" and unknown ids have none.
export function beatForStep(step: string): BeatId | null {
  return (BEAT_IDS as readonly string[]).includes(step) ? (step as BeatId) : null;
}
