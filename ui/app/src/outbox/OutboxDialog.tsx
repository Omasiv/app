import { Button, Dialog } from "@pressroom/components";
import type { OutboxJob, OutboxState } from "@pressroom/bridge";
import { jobWord, outboxSummary } from "./words";
import type { UseOutbox } from "./useOutbox";
import { destinationFor } from "../crosspost";

export interface OutboxDialogProps {
  outbox: UseOutbox;
  onClose(): void;
  onOpenServices?(): void;
}

function Row({
  job,
  outbox,
  onOpenServices,
}: {
  job: OutboxJob;
  outbox: UseOutbox;
  onOpenServices?: () => void;
}) {
  const w = jobWord(job.state);
  return (
    <li className={`pr-outbox-job pr-outbox-${w.tone}`}>
      <span className="pr-outbox-title">{job.title || job.path}</span>
      <span className="pr-outbox-dest">{destinationFor(job.dest).name}</span>
      <span className="pr-outbox-state">
        {w.mark && <span aria-hidden="true">{w.mark} </span>}
        {w.word}
      </span>
      {job.reason && <span className="pr-outbox-reason">{job.reason}</span>}
      <span className="pr-outbox-actions">
        {job.state === "posted" && job.url && (
          <a href={job.url} target="_blank" rel="noreferrer">
            Open post
          </a>
        )}
        {job.state === "failed" && (
          <button
            type="button"
            onClick={() => void outbox.act((b, s) => b.retryOutbox(s, [job.id]))}
          >
            Retry
          </button>
        )}
        {job.state === "signedout" && (
          <>
            {onOpenServices && (
              <button type="button" onClick={onOpenServices}>
                Sign in
              </button>
            )}
            <button
              type="button"
              onClick={() => void outbox.act((b, s) => b.retryOutbox(s, [job.id]))}
            >
              Retry
            </button>
          </>
        )}
        {job.state !== "sending" && job.state !== "posted" && (
          <button
            type="button"
            aria-label={`Remove ${job.title || job.path} from the Outbox`}
            onClick={() => void outbox.act((b, s) => b.discardOutboxJob(s, job.id))}
          >
            Remove
          </button>
        )}
      </span>
    </li>
  );
}

/** The site's queue of cross-posts: what is waiting, what went out, what needs you. */
export function OutboxDialog({ outbox, onClose, onOpenServices }: OutboxDialogProps) {
  const o: OutboxState | null = outbox.state;
  const failed = o?.jobs.filter((j) => j.state === "failed").length ?? 0;
  const finished = o?.jobs.some((j) => j.state === "posted" || j.state === "leftout") ?? false;
  return (
    <Dialog
      open
      width={640}
      title="Outbox"
      description={
        o
          ? `${outboxSummary(o)}. One post to each place every ${o.paceSeconds} seconds, while the app is open.`
          : "Cross-posts waiting to go out."
      }
      onOpenChange={(open) => !open && onClose()}
      actions={<Button onPress={onClose}>Close</Button>}
    >
      {outbox.error && (
        <p role="alert" className="pr-error">
          {outbox.error}
        </p>
      )}
      {o && o.offline && (
        <p role="status" className="pr-status">
          Offline. Posts wait and go out when you are back online.
        </p>
      )}
      {o && o.total === 0 && <p className="pr-status">Nothing queued.</p>}
      {o && o.total > 0 && (
        <>
          <div role="toolbar" aria-label="Outbox actions" className="pr-outbox-bar">
            {o.running && !o.stopped && (
              <button type="button" onClick={() => void outbox.act((b, s) => b.stopOutbox(s))}>
                Stop
              </button>
            )}
            {o.stopped && (
              <button
                type="button"
                className="pr-primary"
                onClick={() => void outbox.act((b, s) => b.resumeOutbox(s))}
              >
                Resume
              </button>
            )}
            {failed > 0 && (
              <button type="button" onClick={() => void outbox.act((b, s) => b.retryOutbox(s))}>
                Retry {failed} failed
              </button>
            )}
            {finished && (
              <button type="button" onClick={() => void outbox.act((b, s) => b.clearOutbox(s))}>
                Clear finished
              </button>
            )}
          </div>
          <ul className="pr-outbox-list" aria-label="Queued posts">
            {o.jobs.map((j) => (
              <Row key={j.id} job={j} outbox={outbox} onOpenServices={onOpenServices} />
            ))}
          </ul>
        </>
      )}
    </Dialog>
  );
}
