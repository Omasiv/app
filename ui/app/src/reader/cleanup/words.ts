import type { CleanupEntry, CleanupEvidence, Subscription } from "@pressroom/bridge";

export const NO_EVIDENCE = "No evidence from the checks — proposed by your assistant.";
export const NO_CARRY_OVER = "Read marks for this feed do not carry over.";

const MONTHS = ["Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec"];
/** "5 Jan 2025" from an RFC 3339 time; "" for "". */
export function dayOf(iso: string): string {
  const d = new Date(iso);
  if (!iso || Number.isNaN(d.getTime())) return "";
  return `${d.getUTCDate()} ${MONTHS[d.getUTCMonth()]} ${d.getUTCFullYear()}`;
}

const plural = (n: number, one: string, many = `${one}s`) => `${n} ${n === 1 ? one : many}`;

const describe = (s: Subscription | undefined) => {
  if (!s) return "another feed";
  const bits = [
    plural(s.unread, "unread post"),
    s.lastPost ? `newest post ${dayOf(s.lastPost)}` : "",
  ].filter(Boolean);
  return `${s.title} (${bits.join(", ")})`;
};

/** The duplicate group of an entry: the feed that stays and the one being removed. "" if none. */
export function keepLine(e: CleanupEntry, find: (id: string) => Subscription | undefined): string {
  if (!e.keep) return "";
  const kept = describe(find(e.keep));
  return e.action === "remove" ? `Keeping ${kept}; removing ${e.title}.` : `Keeping ${kept}.`;
}

/** One plain line for a finding. `find` turns a source id into the feed the reader knows. */
export function evidenceLine(
  e: CleanupEvidence,
  find: (id: string) => Subscription | undefined,
): string {
  switch (e.kind) {
    case "failing": {
      const since = e.failingSince ? `Failing since ${dayOf(e.failingSince)}` : "Failing";
      const bits = [
        e.failures ? plural(e.failures, "failed check") : "",
        e.status ? `HTTP ${e.status}` : "",
        e.error,
      ].filter(Boolean);
      return bits.length ? `${since} (${bits.join(", ")})` : `${since}.`;
    }
    case "moved":
      return `Now answers at ${e.movedTo}`;
    case "duplicate": {
      return `Duplicate of ${e.duplicateOf.map((id) => describe(find(id))).join(", ")}`;
    }
    case "stale":
      return e.newestPost ? `No new posts since ${dayOf(e.newestPost)}` : "No posts yet";
  }
}

/** Starts checked only when a failing, moved or duplicate finding backs it (never from `review`). */
export function startsChecked(e: CleanupEntry): boolean {
  return (
    !e.problem &&
    e.evidence.some((x) => x.kind === "failing" || x.kind === "moved" || x.kind === "duplicate")
  );
}
