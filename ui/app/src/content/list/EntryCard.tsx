import type { ReactNode } from "react";
import type { EntrySummary } from "@pressroom/bridge";
import { entryTags } from "./query";

const WORDS_PER_MINUTE = 200;
const DESCRIPTION_FIELDS = ["description", "summary", "excerpt"];

const describe = (e: EntrySummary): string => {
  for (const k of DESCRIPTION_FIELDS) {
    const v = e.fields[k];
    if (typeof v === "string" && v.trim()) return v.trim();
  }
  return "";
};

export interface EntryCardProps {
  entry: EntrySummary;
  onOpen(): void;
  selected?: boolean;
  /** A picture for the top of the card (the entry's image field); the card shows none without one. */
  image?: ReactNode;
}

/** One entry as a card: picture slot, title, state, description, tags and size. */
export function EntryCard({ entry, onOpen, selected, image }: EntryCardProps) {
  const description = describe(entry);
  const minutes = Math.max(1, Math.ceil(entry.words / WORDS_PER_MINUTE));
  return (
    <button type="button" className="pr-card" aria-pressed={selected} onClick={onOpen}>
      {image && <span className="pr-card-image">{image}</span>}
      <span className="pr-card-head">
        <span className="pr-entry-title">{entry.title}</span>
        {entry.pending === "delete" ? <span className="pr-badge pr-badge-danger">Deleting</span>
          : entry.pending === "move" ? <span className="pr-badge">Moving</span>
          : entry.draftOnly ? <span className="pr-badge">New</span>
          : entry.hasDraft ? <span className="pr-badge">Draft</span> : null}
      </span>
      {entry.date && <span className="pr-entry-date">{entry.date}</span>}
      {description && <span className="pr-card-desc">{description}</span>}
      <span className="pr-card-foot">
        {entryTags(entry).map((t) => <span key={t} className="pr-badge">{t}</span>)}
        <span className="pr-entry-date">{entry.words.toLocaleString("en-US")} {entry.words === 1 ? "word" : "words"} · {minutes} min read</span>
      </span>
    </button>
  );
}
