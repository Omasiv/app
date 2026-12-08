import type { CopyState, SavedItemSummary } from "@omasiv/bridge";
import { MessageSquare } from "lucide-react";

/** Every badge carries a word: colour is never the only signal. */
export function CopyBadge({ copy }: { copy: CopyState }) {
  // A fetched copy is the normal state: only the exceptions are worth a word.
  if (copy === "fetched") return null;
  const [cls, text] = copy === "pasted" ? ["pasted", "Pasted copy"] : ["none", "No copy"];
  return <span className={`lib-badge lib-b-${cls}`}>{text}</span>;
}

/** Marks an item that came from Hacker News; an Ask HN post has no article of its own. */
export function HnMarker({ item }: { item: Pick<SavedItemSummary, "url" | "discussion"> }) {
  if (!item.discussion) return null;
  const ask = item.url === item.discussion;
  return (
    <span className="lib-hn">
      <MessageSquare size={14} aria-hidden="true" />
      {ask ? "Ask HN" : "HN"}
    </span>
  );
}

/** "just now", "2h", "yesterday", "Mon", else "14 Nov". */
export function whenText(iso: string, now = new Date()): string {
  const t = new Date(iso);
  if (Number.isNaN(t.getTime())) return "";
  const mins = Math.floor((now.getTime() - t.getTime()) / 60000);
  if (mins < 1) return "just now";
  if (mins < 60) return `${mins}m`;
  if (mins < 60 * 24 && now.getDate() === t.getDate()) return `${Math.floor(mins / 60)}h`;
  const days = Math.floor(mins / (60 * 24));
  if (days <= 1) return "yesterday";
  if (days < 7) return t.toLocaleDateString(undefined, { weekday: "short" });
  return t.toLocaleDateString(undefined, { day: "numeric", month: "short" });
}
