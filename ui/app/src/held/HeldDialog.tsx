import { useState } from "react";
import { Button, Dialog, Notice } from "@pressroom/components";
import type { HeldChange } from "@pressroom/bridge";
import { OfflineNote, useOnline } from "../sync";
import type { UseHeld } from "./useHeld";

export interface HeldDialogProps {
  held: UseHeld;
  onClose(): void;
}

function what(h: HeldChange): string {
  return h.labels.length ? h.labels.join(", ") : h.message;
}

function Row({ h, held }: { h: HeldChange; held: UseHeld }) {
  return (
    <li className={`pr-held-row${h.blocked?.length ? " pr-held-blocked" : ""}`}>
      <span className="pr-held-what">{what(h)}</span>
      <span className="pr-held-msg pr-muted">{h.message}</span>
      {h.blocked?.length ? (
        <span className="pr-held-actions">
          <span className="pr-held-state">Changed elsewhere</span>
          <button type="button" onClick={() => void held.resolve(h.rev, "mine")}>
            Keep mine
          </button>
          <button type="button" onClick={() => void held.resolve(h.rev, "theirs")}>
            Use theirs
          </button>
        </span>
      ) : (
        <span className="pr-held-actions">
          <button
            type="button"
            aria-label={`Discard ${what(h)}`}
            onClick={() => void held.discard(h.rev)}
          >
            Discard
          </button>
        </span>
      )}
    </li>
  );
}

/** What waits to be pushed, with Push (one build), Discard and clash resolution. */
export function HeldDialog({ held, onClose }: HeldDialogProps) {
  const online = useOnline();
  const [asking, setAsking] = useState(false);
  const loud = held.held.filter((h) => !h.quiet);
  const quiet = held.held.filter((h) => h.quiet);
  const total = held.held.length;
  return (
    <Dialog
      open
      width={600}
      title="Waiting to push"
      description="Saved on this device, not on your site yet. Pushing sends them all at once."
      onOpenChange={(open) => !open && onClose()}
      actions={
        <>
          <Button onPress={onClose}>Close</Button>
          <Button
            variant="primary"
            disabled={!online || total === 0 || held.pushing}
            onPress={() => void held.push().then((ok) => ok && onClose())}
          >
            Push
          </Button>
        </>
      }
    >
      <p className="pr-muted">Starts one build</p>
      <OfflineNote online={online} needs="Pushing changes" />
      {held.error && (
        <Notice kind="error" title="Couldn't push.">
          {held.error}
        </Notice>
      )}
      {loud.length > 0 && (
        <ul className="pr-held-list" aria-label="Waiting changes">
          {loud.map((h) => (
            <Row key={h.rev} h={h} held={held} />
          ))}
        </ul>
      )}
      {quiet.length > 0 && (
        <>
          <h3 className="pr-held-quiet">Also waiting (links to your posts)</h3>
          <ul className="pr-held-list" aria-label="Links to your posts">
            {quiet.map((h) => (
              <Row key={h.rev} h={h} held={held} />
            ))}
          </ul>
        </>
      )}
      {total > 0 &&
        (asking ? (
          <div role="alertdialog" aria-label="Discard all">
            <Notice
              kind="warn"
              title={`Throw away ${total} ${total === 1 ? "change" : "changes"}?`}
              actions={
                <>
                  <Button size="small" onPress={() => setAsking(false)}>
                    Cancel
                  </Button>
                  <Button
                    size="small"
                    variant="danger"
                    onPress={() => void held.discard("all").then(() => setAsking(false))}
                  >
                    Discard all
                  </Button>
                </>
              }
            >
              They haven&apos;t reached your site.
            </Notice>
          </div>
        ) : (
          <button type="button" className="pr-held-discard-all" onClick={() => setAsking(true)}>
            Discard all
          </button>
        ))}
    </Dialog>
  );
}
