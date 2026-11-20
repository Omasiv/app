import type { ReactNode } from "react";

export interface SyncFabProps {
  syncing: boolean;
  /** What the last sync did, e.g. "Synced just now". */
  status?: ReactNode;
  onSync(): void;
}

/** Sync, bottom right of the window: a round button, with the last result beside it. */
export function SyncFab({ syncing, status, onSync }: SyncFabProps) {
  return (
    <div className="pr-fab">
      {status && <span role="status" className="pr-fab-status">{status}</span>}
      <button type="button" className={`pr-fab-button${syncing ? " pr-fab-spin" : ""}`} aria-label="Sync" title={syncing ? "Syncing…" : "Sync now"} disabled={syncing} onClick={onSync}>
        <svg viewBox="0 0 16 16" aria-hidden="true"><path d="M13.5 8a5.5 5.5 0 0 1-9.6 3.7M2.5 8a5.5 5.5 0 0 1 9.6-3.7M12.2 1.8v2.6h-2.6M3.8 14.2v-2.6h2.6" fill="none" stroke="currentColor" strokeWidth="1.5" strokeLinecap="round" strokeLinejoin="round" /></svg>
      </button>
    </div>
  );
}
