import { useState } from "react";
import { Button, Dialog, IconButton, Notice, Tooltip, TrashIcon } from "@omasiv/components";
import type { HeldChange } from "@omasiv/bridge";
import { OfflineNote, useOnline } from "../sync";
import type { UseHeld } from "./useHeld";

export interface HeldDialogProps {
  held: UseHeld;
  onClose(): void;
}

// A label that is a raw path shows its file name; the folder is noise here.
function short(label: string): string {
  return label.includes("/") ? label.slice(label.lastIndexOf("/") + 1) : label;
}

function what(h: HeldChange): string {
  return h.labels.length ? h.labels.map(short).join(", ") : h.message;
}

function Row({ h, held }: { h: HeldChange; held: UseHeld }) {
  return (
    <li className={`pr-held-row${h.blocked?.length ? " pr-held-blocked" : ""}`}>
      <span className="pr-held-what">
        {h.labels.length ? h.labels.map((l) => <span key={l}>{short(l)}</span>) : h.message}
      </span>
      <span className="pr-held-msg pr-muted">{h.message}</span>
      {h.blocked?.length ? (
        <span className="pr-held-actions">
          <span className="pr-held-state">Also changed on your site</span>
          <Button onPress={() => void held.resolve(h.rev, "mine")}>Keep my version</Button>
          <Button onPress={() => void held.resolve(h.rev, "theirs")}>Use site version</Button>
        </span>
      ) : (
        <span className="pr-held-actions">
          <Tooltip content="Discard">
            <IconButton
              label={`Discard ${what(h)}`}
              title=""
              danger
              onPress={() => void held.discard(h.rev)}
            >
              <TrashIcon />
            </IconButton>
          </Tooltip>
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
    <>
      <Dialog
        open
        width={600}
        title="Changes to push"
        description="Saved on this device. Push to sync."
        onOpenChange={(open) => !open && onClose()}
        actions={
          <>
            {total > 0 && (
              <Button variant="dangerQuiet" size="small" onPress={() => setAsking(true)}>
                Discard all
              </Button>
            )}
            <span className="pr-held-spacer" />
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
        <OfflineNote online={online} needs="Pushing changes" />
        {held.error && (
          <Notice kind="error" title="Push failed">
            {held.error}
          </Notice>
        )}
        {loud.length > 0 && (
          <ul className="pr-held-list" aria-label="Changes to push">
            {loud.map((h) => (
              <Row key={h.rev} h={h} held={held} />
            ))}
          </ul>
        )}
        {quiet.length > 0 && (
          <>
            <h3 className="pr-held-quiet">Links to your posts</h3>
            <ul className="pr-held-list" aria-label="Links to your posts">
              {quiet.map((h) => (
                <Row key={h.rev} h={h} held={held} />
              ))}
            </ul>
          </>
        )}
      </Dialog>
      <Dialog
        open={asking && total > 0}
        alert
        title={`Discard ${total} ${total === 1 ? "change" : "changes"}?`}
        description="They're only saved on this device."
        onOpenChange={(open) => !open && setAsking(false)}
        actions={
          <>
            <Button onPress={() => setAsking(false)}>Cancel</Button>
            <Button
              variant="danger"
              onPress={() => void held.discard("all").then(() => setAsking(false))}
            >
              Discard all
            </Button>
          </>
        }
      />
    </>
  );
}
