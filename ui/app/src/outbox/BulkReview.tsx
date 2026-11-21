import { useEffect, useState } from "react";
import { Button, Dialog } from "@pressroom/components";
import { errorText, type Bridge, type BulkPlan, type EntryRef } from "@pressroom/bridge";
import { destinationFor } from "../crosspost";
import { duration } from "./words";

/** Sending this many or more asks for a tick first. */
export const CONFIRM_AT = 50;

export interface BulkReviewProps {
  bridge: Bridge;
  siteId: string;
  /** The entries to cross-post, or a destination to catch up. */
  refs?: EntryRef[];
  catchUp?: string;
  onClose(): void;
  /** The posts were queued. */
  onQueued(): void;
}

/** Shows what a bulk send would do, and what it leaves out, before anything is queued. */
export function BulkReview({ bridge, siteId, refs, catchUp, onClose, onQueued }: BulkReviewProps) {
  const [plan, setPlan] = useState<BulkPlan | null>(null);
  const [error, setError] = useState("");
  const [sure, setSure] = useState(false);
  const [busy, setBusy] = useState(false);
  useEffect(() => {
    let live = true;
    const p = catchUp
      ? bridge.planCatchUp(siteId, catchUp)
      : bridge.planCrosspost(siteId, refs ?? []);
    p.then(
      (r) => live && setPlan(r),
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [bridge, siteId, refs, catchUp]);

  const n = plan?.send.length ?? 0;
  const big = n >= CONFIRM_AT;
  const send = async () => {
    if (!plan) return;
    setBusy(true);
    try {
      await bridge.enqueueCrosspost(
        siteId,
        plan.send.map((p) => ({ ref: p.ref, dest: p.dest, title: p.title })),
      );
      onQueued();
      onClose();
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };
  const left: string[] = [];
  if (plan) {
    if (plan.posted) left.push(`${plan.posted} already posted`);
    if (plan.skipped) left.push(`${plan.skipped} skipped for the entry`);
    if (plan.drafts) left.push(`${plan.drafts} with unpublished changes`);
    if (plan.signedOut) left.push(`${plan.signedOut} to a signed-out account`);
  }
  const dests = [...new Set(plan?.send.map((p) => p.dest) ?? [])];
  return (
    <Dialog
      open
      width={600}
      title={catchUp ? `Catch up ${destinationFor(catchUp).name}` : "Cross-post"}
      description="Nothing is sent until you confirm."
      onOpenChange={(o) => !o && onClose()}
      actions={
        <>
          <Button onPress={onClose}>Cancel</Button>
          <Button
            variant="primary"
            disabled={!plan || n === 0 || busy || (big && !sure)}
            onPress={() => void send()}
          >
            {n > 0 ? `Queue ${n} post${n === 1 ? "" : "s"}` : "Nothing to send"}
          </Button>
        </>
      }
    >
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {!plan && !error && <p className="pr-status">Working out what to send…</p>}
      {plan && (
        <>
          <p>
            {n === 0
              ? "Nothing needs sending."
              : `${n} post${n === 1 ? "" : "s"} to ${dests.map((d) => destinationFor(d).name).join(" and ")}, about ${duration(plan.seconds)} at the Outbox's pace.`}
          </p>
          {left.length > 0 && <p className="pr-status">Left out: {left.join(", ")}.</p>}
          {plan.needEdit > 0 && (
            <p role="status" className="pr-status">
              {plan.needEdit} post{plan.needEdit === 1 ? " has" : "s have"} a warning. They go out
              as written; open the entry to edit one first.
            </p>
          )}
          {n > 0 && (
            <ul className="pr-bulk-posts" aria-label="Posts to send">
              {plan.send.slice(0, 100).map((p) => (
                <li key={`${p.ref.path}:${p.dest}`}>
                  <strong>{p.title}</strong> <span>{p.name}</span>
                  {p.retry && <span> (tried before)</span>}
                  <span className="pr-path"> {p.text}</span>
                </li>
              ))}
              {n > 100 && <li className="pr-status">…and {n - 100} more.</li>}
            </ul>
          )}
          {big && (
            <label className="pr-check">
              <input type="checkbox" checked={sure} onChange={(e) => setSure(e.target.checked)} />
              Send {n} posts
            </label>
          )}
        </>
      )}
    </Dialog>
  );
}
