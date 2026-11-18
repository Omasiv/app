import type { Collection, EntrySummary } from "@pressroom/bridge";
import { entryState } from "./query";

const WORDS_PER_MINUTE = 200;
const show = (v: unknown) => (Array.isArray(v) ? v.join(", ") : String(v));

export interface DetailPanelProps {
  entry: EntrySummary;
  collection: Collection;
  onOpen(): void;
  onReview(): void;
  onClose(): void;
}

/** The focused entry's values, size and file, with Open and, for a draft, Review & publish. */
export function DetailPanel({ entry, collection, onOpen, onReview, onClose }: DetailPanelProps) {
  const state = entryState(entry);
  const minutes = Math.max(1, Math.ceil(entry.words / WORDS_PER_MINUTE));
  const label = (name: string) => collection.fields.find((f) => f.name === name)?.label || name;
  return (
    <aside className="pr-detail" aria-label="Entry details">
      <h2>{entry.title}</h2>
      <p className="pr-entry-date">{entry.words.toLocaleString("en-US")} {entry.words === 1 ? "word" : "words"} · {minutes} min read</p>
      <dl>
        {Object.entries(entry.fields).filter(([k]) => k !== "title").map(([k, v]) => (
          <div key={k}><dt>{label(k)}</dt><dd>{show(v)}</dd></div>
        ))}
        <div><dt>File</dt><dd className="pr-path">{entry.ref.path}</dd></div>
      </dl>
      <div className="pr-row-actions">
        <button type="button" className="pr-primary" onClick={onOpen}>Open</button>
        {state !== "published" && !entry.pending && <button type="button" onClick={onReview}>Review &amp; publish</button>}
        <button type="button" onClick={onClose}>Close</button>
      </div>
    </aside>
  );
}
