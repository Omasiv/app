import { useEffect, useState } from "react";
import {
  errorText,
  type BlueskyPost,
  type BlueskyPreview,
  type Bridge,
  type EntryRef,
} from "@pressroom/bridge";

// Intl.Segmenter is in every runtime we ship on, but not in the TS lib we target.
type Segmenter = { segment(s: string): Iterable<unknown> };
const SegmenterCtor = (
  Intl as unknown as { Segmenter?: new (l: undefined, o: { granularity: "grapheme" }) => Segmenter }
).Segmenter;
const segmenter = SegmenterCtor ? new SegmenterCtor(undefined, { granularity: "grapheme" }) : null;
/** Characters as Bluesky counts them (graphemes). */
export const graphemes = (s: string) =>
  segmenter ? [...segmenter.segment(s)].length : [...s].length;

/** Write and send the one Bluesky post for a published entry. */
export function BlueskyDialog({
  bridge,
  siteId,
  entryRef,
  onDone,
  onCancel,
}: {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  onDone(post: BlueskyPost): void;
  onCancel(): void;
}) {
  const [preview, setPreview] = useState<BlueskyPreview | null>(null);
  const [text, setText] = useState("");
  const [linkCard, setLinkCard] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    void bridge.previewBlueskyPost(siteId, entryRef).then(
      (p) => {
        setPreview(p);
        setText(p.text);
      },
      (e) => setError(errorText(e)),
    );
  }, [bridge, siteId, entryRef]);

  const n = graphemes(text.trim());
  const limit = preview?.limit ?? 300;
  const post = async () => {
    setBusy(true);
    setError("");
    try {
      onDone(await bridge.postToBluesky(siteId, entryRef, { text, linkCard }));
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };
  return (
    <div role="dialog" aria-labelledby="pr-bsky-title" className="pr-dialog">
      <h2 id="pr-bsky-title">Post to Bluesky</h2>
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {preview ? (
        <>
          <label>
            Post text <textarea rows={6} value={text} onChange={(ev) => setText(ev.target.value)} />
          </label>
          <p className={n > limit ? "pr-error" : "pr-muted"} aria-live="polite">
            {n} / {limit}
          </p>
          <p className="pr-muted">
            {preview.whole
              ? "The whole entry fits in one post."
              : "The entry is too long for one post, so this is its title and description."}
          </p>
          <label>
            <input
              type="checkbox"
              checked={linkCard}
              onChange={(ev) => setLinkCard(ev.target.checked)}
            />{" "}
            Attach a link card to <a href={preview.link}>{preview.link}</a>
            {preview.image ? " (with its image)" : ""}
          </label>
          <p className="pr-muted">A post can't be edited later.</p>
          <button type="button" onClick={onCancel} disabled={busy}>
            Cancel
          </button>{" "}
          <button
            type="button"
            className="pr-primary"
            onClick={() => void post()}
            disabled={busy || n === 0 || n > limit}
          >
            {busy ? "Posting…" : "Post"}
          </button>
        </>
      ) : !error ? (
        <p>Loading…</p>
      ) : (
        <button type="button" onClick={onCancel}>
          Close
        </button>
      )}
    </div>
  );
}
