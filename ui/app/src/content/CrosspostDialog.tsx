import { useState } from "react";
import type { Bridge, CrossDest, EntryRef } from "@pressroom/bridge";
import { useOnline } from "../sync";
import { BlueskyDialog } from "./BlueskyDialog";
import { FediversePost } from "./FediversePost";
import { MicropubPost } from "./MicropubPost";
import { DevtoPost } from "./DevtoPost";

/** What each state reads as in the list. */
const stateText: Record<CrossDest["state"], string> = {
  off: "Off",
  ready: "Not posted yet",
  posted: "Posted",
  signedout: "Signed out",
};

/**
 * Cross-post…: every destination the entry has, with where it stands, and a button to post to
 * one by hand (also how a failed automatic post is retried). Writing the text uses the
 * destination's own dialog (ADR 0056).
 */
export function CrosspostDialog({
  bridge,
  siteId,
  entryRef,
  destinations,
  onClose,
  onPosted,
}: {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  destinations: CrossDest[];
  onClose(): void;
  /** A post was made: the screen shows it and refreshes. */
  onPosted(dest: CrossDest, url: string): void;
}) {
  const online = useOnline();
  const [posting, setPosting] = useState<CrossDest | null>(null);
  if (posting?.id === "bluesky")
    return (
      <BlueskyDialog
        bridge={bridge}
        siteId={siteId}
        entryRef={entryRef}
        onCancel={() => setPosting(null)}
        onDone={(p) => onPosted(posting, p.url)}
      />
    );
  if (posting?.id === "fediverse")
    return (
      <FediversePost
        bridge={bridge}
        siteId={siteId}
        entryRef={entryRef}
        onCancel={() => setPosting(null)}
        onDone={(p) => onPosted(posting, p.url)}
      />
    );
  if (posting?.id === "micropub")
    return (
      <MicropubPost
        bridge={bridge}
        siteId={siteId}
        entryRef={entryRef}
        onCancel={() => setPosting(null)}
        onDone={(p) => onPosted(posting, p.url)}
      />
    );
  if (posting?.id === "devto")
    return (
      <DevtoPost
        bridge={bridge}
        siteId={siteId}
        entryRef={entryRef}
        onCancel={() => setPosting(null)}
        onDone={(p) => onPosted(posting, p.url)}
      />
    );
  const listed = destinations.filter((d) => d.state !== "off");
  return (
    <div role="dialog" aria-labelledby="pr-cross-title" className="pr-dialog">
      <h2 id="pr-cross-title">Cross-post</h2>
      <ul className="pr-cross-list">
        {listed.map((d) => (
          <li key={d.id}>
            <strong>{d.name}</strong>{" "}
            <span>
              {stateText[d.state]}
              {d.state === "posted" && d.post && (
                <>
                  {" "}
                  · <a href={d.post.url}>{d.post.url}</a>
                </>
              )}
              {d.state === "signedout" && ". Sign in again in Settings › Services."}
              {d.skipped && d.state === "ready" && " · skipped for automatic posting"}
            </span>
            {d.state === "ready" && (
              <button
                type="button"
                disabled={!online}
                title={online ? undefined : "Posting needs a connection"}
                onClick={() => setPosting(d)}
              >
                Post to {d.name}
              </button>
            )}
          </li>
        ))}
      </ul>
      <div className="pr-dialog-actions">
        <button type="button" onClick={onClose}>
          Close
        </button>
      </div>
    </div>
  );
}
