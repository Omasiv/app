import { useState } from "react";
import type { EntryRef, QueueItem } from "@pressroom/bridge";

export interface QueueRowProps {
  item: QueueItem;
  onOpen(ref: EntryRef): void;
  onRetry(id: string): void;
  /** Drops the item; a save's local work is thrown away (this row asks first). */
  onDiscard(id: string): void;
  /** Settles a save blocked by another device. */
  onResolve(draft: string, keep: "mine" | "theirs"): void;
}

const WHAT: Record<QueueItem["kind"], string> = {
  save: "Saved on this device, not synced yet",
  publish: "Will publish when you're back online",
  held: "Not on your site yet: push changes when you're ready",
};

/** One thing waiting for the host. */
export function QueueRow({ item, onOpen, onRetry, onDiscard, onResolve }: QueueRowProps) {
  const [asking, setAsking] = useState(false);
  const stuck = item.state !== "waiting";
  const conflicted = item.kind === "save" && item.state === "blocked";
  return (
    <li className="pr-draft-row" data-state={item.state}>
      <button
        type="button"
        className="pr-entry-title"
        aria-label={`Open ${item.title}`}
        onClick={() => onOpen(item.entry)}
      >
        {item.title}
      </button>
      <span className="pr-entry-date">{WHAT[item.kind]}</span>
      {item.reason && (
        <span className={item.state === "waiting" ? "pr-muted" : "pr-badge pr-badge-danger"}>
          {item.reason}
        </span>
      )}
      <span className="pr-row-actions">
        {stuck && (
          <button type="button" aria-label={`Retry ${item.title}`} onClick={() => onRetry(item.id)}>
            Retry
          </button>
        )}
        {conflicted && (
          <>
            <button
              type="button"
              aria-label={`Keep my version of ${item.title}`}
              onClick={() => onResolve(item.draft, "mine")}
            >
              Keep mine
            </button>
            <button
              type="button"
              aria-label={`Use the other device's version of ${item.title}`}
              onClick={() => onResolve(item.draft, "theirs")}
            >
              Use theirs
            </button>
          </>
        )}
        {!asking && (
          <button
            type="button"
            aria-label={`Discard ${item.title}`}
            onClick={() => (item.kind === "save" ? setAsking(true) : onDiscard(item.id))}
          >
            Discard
          </button>
        )}
      </span>
      {asking && (
        <div role="group" aria-label={`Discard ${item.title}?`}>
          <p>
            Throw away the saves on this device? They have not reached the host, so they cannot be
            brought back.
          </p>
          <button
            type="button"
            className="pr-danger"
            onClick={() => {
              setAsking(false);
              onDiscard(item.id);
            }}
          >
            Throw away
          </button>
          <button type="button" onClick={() => setAsking(false)}>
            Cancel
          </button>
        </div>
      )}
    </li>
  );
}
