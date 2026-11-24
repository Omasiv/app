import { useEffect, useState } from "react";
import {
  errorText,
  isOffline,
  type Bridge,
  type HNComment,
  type HNThread,
} from "@pressroom/bridge";
import { Preview } from "@pressroom/editor";
import { Icon } from "./icons";
import { whenText } from "../library/badges";
import { Spinner } from "../loading";

/**
 * A Hacker News discussion in the Reader's own style: threaded, each thread can fold away. Read
 * from Algolia's API; voting and replying stay on HN (the Open on HN link).
 */
export function HNDiscussion({
  bridge,
  id,
  onLink,
}: {
  bridge: Bridge;
  id: number;
  onLink(url: string): void;
}) {
  const [thread, setThread] = useState<HNThread | null>(null);
  const [error, setError] = useState("");
  useEffect(() => {
    let live = true;
    setThread(null);
    setError("");
    bridge.getHNThread(id).then(
      (t) => live && setThread(t),
      (e) =>
        live &&
        setError(
          isOffline(e)
            ? "The discussion needs a connection."
            : `Couldn't load the discussion: ${errorText(e)}`,
        ),
    );
    return () => {
      live = false;
    };
  }, [bridge, id]);

  if (error)
    return (
      <p role="alert" className="ctl-msg err">
        <Icon name="warn" />
        {error}
      </p>
    );
  if (!thread)
    return (
      <p role="status" className="ctl-msg info">
        <Spinner /> Loading the discussion…
      </p>
    );
  return (
    <section className="rd-hnd" aria-label="Discussion">
      <header className="rd-hnd-head">
        <span>
          <b>{thread.comments}</b> {thread.comments === 1 ? "comment" : "comments"} ·{" "}
          <b>{thread.points}</b> {thread.points === 1 ? "point" : "points"}
        </span>
        <button type="button" className="rd-linkbtn" onClick={() => onLink(thread.link)}>
          Open on HN to vote or reply
        </button>
      </header>
      {thread.text && (
        <div className="rd-hnd-op">
          <Preview source={thread.text} onLink={onLink} />
        </div>
      )}
      {thread.replies.length === 0 ? (
        <p className="rd-hnd-none">No comments yet.</p>
      ) : (
        <ol className="rd-hnd-list">
          {thread.replies.map((c) => (
            <Comment key={c.id} c={c} op={thread.author} onLink={onLink} />
          ))}
        </ol>
      )}
      {thread.trimmed && (
        <p className="rd-hnd-none">
          This discussion is longer than the app shows.{" "}
          <button type="button" className="rd-linkbtn" onClick={() => onLink(thread.link)}>
            Read the rest on HN
          </button>
        </p>
      )}
    </section>
  );
}

const count = (c: HNComment): number => c.replies.reduce((n, r) => n + 1 + count(r), 0);

function Comment({ c, op, onLink }: { c: HNComment; op: string; onLink(url: string): void }) {
  const [folded, setFolded] = useState(false);
  const under = count(c);
  return (
    <li className={`rd-hnc${folded ? " folded" : ""}`}>
      <div className="rd-hnc-meta">
        <button
          type="button"
          className="rd-hnc-fold"
          aria-expanded={!folded}
          aria-label={
            folded
              ? `Show ${c.author || "comment"}'s thread`
              : `Fold ${c.author || "comment"}'s thread`
          }
          onClick={() => setFolded((f) => !f)}
        >
          {folded ? "+" : "−"}
        </button>
        {c.removed ? (
          <span className="rd-hnc-gone">Removed</span>
        ) : (
          <b className={c.author === op ? "rd-hnc-op" : undefined}>{c.author}</b>
        )}
        {c.at && <time dateTime={c.at}>{whenText(c.at)}</time>}
        {folded && under > 0 && <span>· {under} more</span>}
      </div>
      {!folded && (
        <>
          {!c.removed && (
            <div className="rd-hnc-text">
              <Preview source={c.text} onLink={onLink} />
            </div>
          )}
          {c.replies.length > 0 && (
            <ol className="rd-hnd-list">
              {c.replies.map((r) => (
                <Comment key={r.id} c={r} op={op} onLink={onLink} />
              ))}
            </ol>
          )}
        </>
      )}
    </li>
  );
}
