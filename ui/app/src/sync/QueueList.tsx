import type { EntryRef, QueueStatus } from "@pressroom/bridge";
import { QueueRow } from "./QueueRow";

export interface QueueListProps {
  /** null while loading (or after an error). */
  status: QueueStatus | null;
  error?: string;
  onSyncNow(): void;
  onOpen(ref: EntryRef): void;
  onRetry(id: string): void;
  onDiscard(id: string): void;
  onResolve(draft: string, keep: "mine" | "theirs"): void;
}

/** What has not reached the host yet, and why. */
export function QueueList({
  status,
  error,
  onSyncNow,
  onOpen,
  onRetry,
  onDiscard,
  onResolve,
}: QueueListProps) {
  if (error)
    return (
      <p role="alert" className="pr-error">
        {error}
      </p>
    );
  if (!status)
    return (
      <p role="status" className="pr-status">
        Loading…
      </p>
    );
  const n = status.items.length;
  return (
    <section aria-label="Sync queue">
      {status.offline && (
        <p>
          You're offline. Your work is saved on this device and will sync when you're back online.
        </p>
      )}
      {status.needsSignIn && <p>Sign in again to sync. Your work is saved on this device.</p>}
      {n === 0 ? (
        <p role="status" className="pr-status">
          Everything is synced.
        </p>
      ) : (
        <>
          <p>{n} waiting to sync</p>
          <ul className="pr-entries" aria-label="Waiting to sync">
            {status.items.map((i) => (
              <QueueRow
                key={i.id}
                item={i}
                onOpen={onOpen}
                onRetry={onRetry}
                onDiscard={onDiscard}
                onResolve={onResolve}
              />
            ))}
          </ul>
        </>
      )}
      <button type="button" onClick={onSyncNow}>
        Sync now
      </button>
    </section>
  );
}
