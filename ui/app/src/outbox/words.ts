import type { OutboxJob, OutboxJobState, OutboxState } from "@pressroom/bridge";

export interface JobWord {
  word: string;
  /** Never colour alone: a mark goes with every state that needs attention. */
  mark: "✓" | "✕" | "!" | "";
  tone: "ok" | "warn" | "off" | "plain";
}

/** One job's state in a word and a mark (ADR 0061). */
export function jobWord(s: OutboxJobState): JobWord {
  switch (s) {
    case "waiting":
      return { word: "Waiting", mark: "", tone: "plain" };
    case "sending":
      return { word: "Sending", mark: "", tone: "plain" };
    case "posted":
      return { word: "Posted", mark: "✓", tone: "ok" };
    case "failed":
      return { word: "Failed", mark: "✕", tone: "warn" };
    case "signedout":
      return { word: "Signed out", mark: "!", tone: "warn" };
    case "ratelimited":
      return { word: "Slowed down", mark: "!", tone: "warn" };
    case "stopped":
      return { word: "Stopped", mark: "", tone: "off" };
    case "leftout":
      return { word: "Left out", mark: "", tone: "off" };
  }
}

/** Jobs that still need the queue to run, or you to act. */
export const needsYou = (j: OutboxJob): boolean => j.state === "failed" || j.state === "signedout";

export function outboxSummary(o: OutboxState): string {
  if (o.total === 0) return "Nothing queued";
  const waiting = o.jobs.filter((j) =>
    ["waiting", "sending", "ratelimited", "stopped"].includes(j.state),
  ).length;
  const bad = o.jobs.filter(needsYou).length;
  const parts: string[] = [];
  if (waiting) parts.push(`${o.done} of ${o.total} done`);
  else parts.push(`${o.done} done`);
  if (bad) parts.push(`${bad} need${bad === 1 ? "s" : ""} you`);
  return parts.join(", ");
}

/** How long a number of seconds is, to say what a send will take. */
export function duration(seconds: number): string {
  if (seconds < 60) return `${Math.max(1, Math.round(seconds))} seconds`;
  const m = Math.round(seconds / 60);
  if (m < 60) return `${m} minute${m === 1 ? "" : "s"}`;
  const h = Math.floor(m / 60);
  const r = m % 60;
  return `${h} hour${h === 1 ? "" : "s"}${r ? ` ${r} min` : ""}`;
}
