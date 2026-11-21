import { useCallback, useEffect, useState } from "react";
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
}: {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  onChanged?(): void;
}) {
  const [fed, setFed] = useState<EntryFediverse | null>(null);
  const [error, setError] = useState("");
  const [loading, setLoading] = useState(false);
  const online = useOnline();

  const load = useCallback(async () => {
    setLoading(true);
    try {
      setFed(await bridge.getEntryFediverse(siteId, entryRef));
      setError("");
    } catch (e) {
      setError(errorText(e));
    } finally {
      setLoading(false);
    }
  }, [bridge, siteId, entryRef]);
  useEffect(() => {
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
    <section className="pr-fediverse" aria-label="Fediverse">
      <h3>Fediverse</h3>
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {fed.post && (
        <p>
          {link(fed.post.url, "View the post")}
          {fed.state === "posted" && !fed.gone && !fed.elsewhere && (
            <>
              {" · "}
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
        <p>
          The post is no longer available on the server: it was deleted, or this account can't see
          it.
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
