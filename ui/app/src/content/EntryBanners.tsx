import { Button, Notice } from "@pressroom/components";
import type { Entry } from "@pressroom/bridge";

export interface EntryBannersProps {
  entry: Entry;
  /** The published file changed since this draft began (core: DraftChanges.behind). */
  behind: boolean;
  offline: boolean;
  /** A newer version of this draft was saved on another device. */
  changedElsewhere: boolean;
  /** A save, publish or other write is running: actions that replace the draft wait. */
  busy: boolean;
  onCompare(): void;
  onKeepMine(): void;
  onStartAgain(): void;
  onKeepEditing(): void;
  onLoadNewer(): void;
  /** Offered on the read-only banner when given. */
  onViewSource?(): void;
}

/** The editor's state banners, top to bottom: conflict, offline, updated elsewhere, read-only. */
export function EntryBanners({
  entry,
  behind,
  offline,
  changedElsewhere,
  busy,
  onCompare,
  onKeepMine,
  onStartAgain,
  onKeepEditing,
  onLoadNewer,
  onViewSource,
}: EntryBannersProps) {
  const readOnly = entry.readOnly && !entry.pending;
  if (!behind && !offline && !changedElsewhere && !readOnly) return null;
  return (
    <>
      {behind && (
        <Notice
          kind="warn"
          title="This entry changed on the published site since your draft began."
          actions={
            <>
              <Button size="small" onPress={onCompare}>
                Compare
              </Button>
              <Button size="small" onPress={onStartAgain} disabled={busy}>
                Start again from published
              </Button>
              <Button size="small" variant="primary" onPress={onKeepMine} disabled={busy}>
                Keep mine
              </Button>
            </>
          }
        >
          Choose which version to keep before publishing.
        </Notice>
      )}
      {offline && (
        <Notice kind="info" title="You're offline.">
          Your saves are kept on this device and sent when you're back online. Publishing waits for
          a connection.
        </Notice>
      )}
      {changedElsewhere && (
        <Notice
          kind="info"
          title="Updated from another device."
          actions={
            <>
              <Button size="small" onPress={onKeepEditing}>
                Keep editing this one
              </Button>
              <Button size="small" variant="primary" onPress={onLoadNewer}>
                {entry.source === "draft" ? "Load newer draft" : "Load newer version"}
              </Button>
            </>
          }
        >
          {entry.source === "draft"
            ? "A newer version of this draft was saved elsewhere."
            : "This entry changed on the published site. Your unsaved text is still here."}
        </Notice>
      )}
      {readOnly && (
        <Notice
          kind="info"
          title="Read-only."
          actions={
            onViewSource && (
              <Button size="small" onPress={onViewSource}>
                View source
              </Button>
            )
          }
        >
          {`This file can be read here but not edited${entry.readOnlyReason ? ` (${entry.readOnlyReason})` : ""}.`}
        </Notice>
      )}
    </>
  );
}
