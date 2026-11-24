import { useCallback, useEffect, useRef, useState } from "react";
import { errorText, type Bridge, type EntryFediverse, type EntryRef } from "@pressroom/bridge";
import { useOnline } from "../sync";
import { htmlToText, isWebUrl } from "./fediverseText";

const count = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/** An entry's post on the fediverse: post it, or see its replies and counts. Shows nothing when the entry's collection does not post. */
export function FediversePanel({
  bridge,
  siteId,
  entryRef,
  onChanged,
  compact,
}: {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  onChanged?(): void;
  /** Inside the post's card: no heading or link of its own (the card has them). */
  compact?: boolean;
}) {
  const [fed, setFed] = useState<EntryFediverse | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const online = useOnline();
  const onChangedRef = useRef(onChanged);
  onChangedRef.current = onChanged;

  // What the last load found; when a refresh finds the post in another state (deleted, moved to
  // another server), the entry's cross-post status is stale, so the screen is told.
  const seen = useRef<string | null>(null);
  const load = useCallback(async () => {
    setLoading(true);
    try {
      const next = await bridge.getEntryFediverse(siteId, entryRef);
      setFed(next);
      setError("");
      const key = `${next.state}:${!!next.gone}:${!!next.elsewhere}`;
      if (seen.current !== null && seen.current !== key) onChangedRef.current?.();
      seen.current = key;
    } catch (e) {
      setError(errorText(e));
    } finally {
      setLoading(false);
    }
  }, [bridge, siteId, entryRef]);
  useEffect(() => {
    seen.current = null; // another entry: its first load is not a change
    void load();
  }, [load]);

  const open = (ev: React.MouseEvent, url: string) => {
    ev.preventDefault();
    void bridge.openUrl(url).catch(() => {});
  };
  const link = (url: string, text: string) =>
    isWebUrl(url) ? (
      <a href={url} rel="noreferrer noopener" onClick={(ev) => open(ev, url)}>
        {text}
      </a>
    ) : (
      <span>{text}</span>
    );

  // Where to post, sign in or save the link is the Cross-posts panel's job; this one is the replies.
  if (!fed || fed.state !== "posted")
    return error ? (
      <p role="alert" className="pr-error">
        {error}
      </p>
    ) : null;
  return (
    <section className={`pr-fediverse${compact ? " compact" : ""}`} aria-label="Fediverse">
      {!compact && <h3>Fediverse</h3>}
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {fed.post && !(compact && (fed.gone || fed.elsewhere)) && (
        <p className="pr-fediverse-stats">
          {!compact && link(fed.post.url, "View the post")}
          {fed.state === "posted" && !fed.gone && !fed.elsewhere && (
            <>
              {compact ? "" : " · "}
              {count(fed.counts.replies, "reply", "replies")} ·{" "}
              {count(fed.counts.favourites, "favourite", "favourites")} ·{" "}
              {count(fed.counts.boosts, "boost", "boosts")}{" "}
              <button type="button" disabled={loading || !online} onClick={() => void load()}>
                Refresh
              </button>
            </>
          )}
        </p>
      )}
      {fed.elsewhere && (
        <p>
          This post is on another server than this site's account now, so its replies and counts
          aren't shown here. Open it on its own server.
        </p>
      )}
      {fed.gone && (
        <p className="pr-fediverse-gone" role="status">
          <span aria-hidden="true">! </span>
          This post is no longer on the server: it was deleted, or this account can&apos;t see it.
          {compact && " Remove the link to post the entry again."}
        </p>
      )}
      {fed.error && <p className="pr-error">Couldn't reach the server: {fed.error}</p>}
      {fed.replies.length > 0 && (
        <ul className="pr-fediverse-replies">
          {fed.replies.map((r) => (
            <li key={r.id}>
              <strong>{r.authorName || r.authorAcct}</strong>{" "}
              <span className="pr-muted">{r.authorAcct}</span>
              <p style={{ whiteSpace: "pre-wrap" }}>{htmlToText(r.html)}</p>
              <span className="pr-muted">{r.at ? new Date(r.at).toLocaleString() : ""}</span>{" "}
              {link(r.url, "Open")}
            </li>
          ))}
        </ul>
      )}
      {fed.state === "posted" && !fed.gone && !fed.elsewhere && (
        <p className="pr-muted">
          Replies from other servers may be missing: this shows what your server has received.
        </p>
      )}
    </section>
  );
}
