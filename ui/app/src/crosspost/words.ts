import type { CrossDest } from "@pressroom/bridge";

/** A collection's rule for a destination, as stored (`off`, `explicit`, `auto`). */
export type Rule = CrossDest["mode"];

/** The rule in plain words (ADR 0060). The stored values do not change. */
export function ruleWord(r: Rule): "Never" | "Ask me" | "Always" {
  return r === "off" ? "Never" : r === "explicit" ? "Ask me" : "Always";
}

/** What a rule does, in a sentence. */
export function ruleSummary(r: Rule, collection?: string): string {
  const of = collection ? ` for ${collection}` : "";
  return r === "off"
    ? `Never sent${of}`
    : r === "explicit"
      ? `Asks each time you publish${of}`
      : `Sent every time you publish${of}`;
}

export type StatusKey = "none" | "will" | "posted" | "out" | "skipped" | "nolink" | "over" | "look";

export interface Status {
  key: StatusKey;
  word: string;
  /** Never colour alone: a mark goes with every state that needs attention. */
  mark: "✓" | "✕" | "!" | "";
  tone: "ok" | "warn" | "off" | "plain";
  reason: string;
  action?: {
    id: "open" | "signin" | "savelink" | "post" | "edit" | "review" | "unskip";
    label: string;
  };
  secondary?: { id: "skip" | "unskip"; label: string };
}

/** Facts the core does not hold in `CrossDest`, worked out where the text is built. */
export interface StatusExtra {
  linkUnsaved?: boolean;
  over?: { count: number; limit: number };
  shortcodes?: number;
  /** The entry has changes that are not published: an automatic post waits for them. */
  draft?: boolean;
}

/** One status for one destination of one entry. */
export function statusOf(d: CrossDest, x: StatusExtra = {}): Status {
  if (x.linkUnsaved)
    return {
      key: "nolink",
      word: "Link not saved",
      mark: "!",
      tone: "warn",
      reason: `The post exists on ${d.name}, but its link wasn't saved to the entry. Retrying only saves the link; it won't post again.`,
      action: { id: "savelink", label: "Save the link" },
    };
  if (d.state === "signedout")
    return {
      key: "out",
      word: "Signed out",
      mark: "!",
      tone: "warn",
      reason: `Your ${d.name} account was signed out. Nothing was posted.`,
      action: { id: "signin", label: "Sign in and retry" },
    };
  if (x.over)
    return {
      key: "over",
      word: "Too long",
      mark: "✕",
      tone: "warn",
      reason: `Not posted. The text is ${x.over.count} of ${x.over.limit} characters. Edit it for this entry, then post.`,
      action: { id: "edit", label: "Edit and post…" },
    };
  if (x.shortcodes)
    return {
      key: "look",
      word: "Needs a look",
      mark: "!",
      tone: "warn",
      reason: `${x.shortcodes} shortcode${x.shortcodes === 1 ? "" : "s"} have no plain version on ${d.name}. They'll be left out unless you edit.`,
      action: { id: "review", label: "Review and post…" },
    };
  if (d.state === "posted")
    return {
      key: "posted",
      word: "Posted",
      mark: "✓",
      tone: "ok",
      reason: "",
      action: { id: "open", label: "Open post" },
    };
  if (d.skipped)
    return {
      key: "skipped",
      word: "Skipped",
      mark: "",
      tone: "off",
      reason: `You skipped ${d.name} for this entry.`,
      action: { id: "post", label: `Post to ${d.name}…` },
      secondary: { id: "unskip", label: "Un-skip" },
    };
  if ((d.mode === "auto" || d.willAuto) && x.draft)
    return {
      key: "will",
      word: "Will post",
      mark: "",
      tone: "plain",
      reason: `${d.name} is set to Always. It posts when you publish.`,
      secondary: { id: "skip", label: "Skip" },
    };
  if (d.liveOnPush)
    return {
      key: "none",
      word: "Not posted",
      mark: "",
      tone: "off",
      reason: "Not live until you push. Post when it is.",
      action: { id: "post", label: `Post to ${d.name}…` },
      secondary: { id: "skip", label: "Skip" },
    };
  return {
    key: "none",
    word: "Not posted",
    mark: "",
    tone: "off",
    reason:
      d.mode === "auto"
        ? `${d.name} is set to Always, but this entry has not been posted. Post it now.`
        : `${d.name} is set to Ask me for this collection.`,
    action: { id: "post", label: `Post to ${d.name}…` },
    secondary: { id: "skip", label: "Skip" },
  };
}

/** The header line over an entry's cards. */
export function summaryOf(list: Status[]): string {
  if (!list.length) return "Nothing to send";
  const posted = list.filter((s) => s.key === "posted").length;
  const needs = list.filter((s) => s.tone === "warn").length;
  const parts: string[] = [];
  if (posted) parts.push(`${posted} posted`);
  if (needs) parts.push(`${needs} needs you`);
  return parts.length ? parts.join(", ") : "Nothing posted yet";
}
