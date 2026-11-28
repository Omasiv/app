import { fileName } from "./fileName";
import type { ReactNode } from "react";
import type { EntrySummary } from "@pressroom/bridge";
import { Badge, RowButton } from "@pressroom/components";
import { timeAgo } from "../../drafts/Drafts";
import { entryTags, entryWarning } from "./query";

export interface EntryCardProps {
  entry: EntrySummary;
  onOpen(): void;
  selected?: boolean;
  /** Whether the collection has a description field (the warning for a long one). */
  hasDescription?: boolean;
  /** A picture for the top of the card (the entry's image field); the card shows none without one. */
  image?: ReactNode;
}

/** One entry as a card: the same facts as a list row (title, state, slug, date, tags, last saved). */
export function EntryCard({
  entry,
  onOpen,
  selected,
  image,
  hasDescription = false,
}: EntryCardProps) {
  const warning = entryWarning(entry, hasDescription);
  const tags = entryTags(entry);
  return (
    <RowButton pressed={selected} active={selected} onPress={onOpen} appearance="card">
      {image && <span className="pr-card-image">{image}</span>}
      <span className="pr-card-head">
        <span className="pr-entry-title">
          {entry.title}
          {warning && (
            <svg className="pr-warn-icon" viewBox="0 0 24 24" role="img" aria-label={warning}>
              <path d="M12 3l10 18H2z" />
              <path d="M12 10v4M12 17.5v.5" />
            </svg>
          )}
        </span>
      </span>
      <span className="pr-path">{fileName(entry)}</span>
      <span className="pr-card-meta">
        {entry.pending === "delete" ? (
          <Badge state="error">Deleting</Badge>
        ) : entry.pending === "move" ? (
          <Badge state="warn">Moving</Badge>
        ) : entry.draftOnly ? (
          <Badge state="new">New</Badge>
        ) : entry.hasDraft ? (
          <Badge state="draft">Draft</Badge>
        ) : null}
        {entry.date && <span className="pr-entry-date">{entry.date}</span>}
        {entry.editedAt && (
          <span className="pr-entry-date">saved {timeAgo(entry.editedAt, Date.now())}</span>
        )}
      </span>
      {tags.length > 0 && (
        <span className="pr-card-foot">
          {tags.map((t) => (
            <Badge key={t} state="neutral">
              {t}
            </Badge>
          ))}
        </span>
      )}
    </RowButton>
  );
}
