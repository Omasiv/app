import type { Bridge, Entry } from "@omasiv/bridge";
import { CrossPostCards, type CrossPostCardsProps } from "../crosspost";
import { FediversePanel } from "./FediversePanel";

/** The entry's cross-post skips: `crosspost: {bluesky: false}` (ADR 0056). */
export const skipsOf = (fields: Record<string, unknown>): Record<string, unknown> =>
  typeof fields.crosspost === "object" && fields.crosspost !== null
    ? (fields.crosspost as Record<string, unknown>)
    : {};

export interface CrossPostPanelProps {
  bridge: Bridge;
  siteId: string;
  entry: Entry;
  /** The entry has unsaved changes. */
  dirty: boolean;
  /** Changes when the entry's file or revision does; keys the card refresh. */
  entryKey: string;
  onSkip(id: string, skipped: boolean): void;
  onOpenServices?: CrossPostCardsProps["onOpenServices"];
  /** The entry changed (a post went out or a link was removed). */
  onChanged?(): void;
  /** Reloads the entry and its Bluesky state after a cross-post changed. */
  onReload(): void;
}

/** Where the entry has been cross-posted, and where it can still go; in the editor's right pane. */
export function CrossPostPanel({
  bridge,
  siteId,
  entry,
  dirty,
  entryKey,
  onSkip,
  onOpenServices,
  onChanged,
  onReload,
}: CrossPostPanelProps) {
  return (
    <div className="pr-crosspost">
      <h3>Cross-posts</h3>
      <p className="pr-muted">Where this entry has been announced, and where it can go.</p>
      <CrossPostCards
        bridge={bridge}
        siteId={siteId}
        entryRef={entry.ref}
        draftInProgress={entry.source === "draft" || dirty}
        refreshKey={`${entryKey}:${JSON.stringify(skipsOf(entry.fields))}`}
        onSkip={onSkip}
        onOpenServices={onOpenServices}
        onChanged={() => {
          onChanged?.();
          onReload();
        }}
        untitled
        detail={(d) =>
          d.id === "fediverse" && entry.source === "main" ? (
            <FediversePanel
              compact
              bridge={bridge}
              siteId={siteId}
              entryRef={entry.ref}
              onChanged={onChanged}
            />
          ) : null
        }
      />
    </div>
  );
}
