import { useState } from "react";
import type { Bridge } from "@pressroom/bridge";
import { destinationFor } from "../crosspost";
import { BulkReview } from "./BulkReview";

/** A destination's "send it what it missed": queues every published entry it never got. */
export function CatchUp({
  bridge,
  siteId,
  dest,
}: {
  bridge: Bridge;
  siteId: string;
  dest: string;
}) {
  const [open, setOpen] = useState(false);
  const [queued, setQueued] = useState(false);
  const name = destinationFor(dest).name;
  return (
    <div className="pr-catchup">
      <span className="ow-main">
        <b className="ow-name">Catch up</b>
        <span className="ow-fact">
          {queued
            ? "Queued. Open the Outbox on the entries list to follow it."
            : `Send ${name} the entries it never got. You review the list first, and posts go out slowly.`}
        </span>
      </span>
      <button type="button" className="ow-btn" onClick={() => setOpen(true)}>
        Catch up…
      </button>
      {open && (
        <BulkReview
          bridge={bridge}
          siteId={siteId}
          catchUp={dest}
          onClose={() => setOpen(false)}
          onQueued={() => setQueued(true)}
        />
      )}
    </div>
  );
}
