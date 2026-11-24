import { useEffect, useState } from "react";
import {
  errorText,
  type BlueskyPost,
  type BlueskyPreview,
  type Bridge,
  type EntryRef,
} from "@pressroom/bridge";
import { LinkCardPreview, PostImages } from "./PostImages";
import { Busy, SkelForm } from "../loading";

// Intl.Segmenter is in every runtime we ship on, but not in the TS lib we target.
type Segmenter = { segment(s: string): Iterable<unknown> };
const SegmenterCtor = (
  Intl as unknown as { Segmenter?: new (l: undefined, o: { granularity: "grapheme" }) => Segmenter }
).Segmenter;
const segmenter = SegmenterCtor ? new SegmenterCtor(undefined, { granularity: "grapheme" }) : null;
/** Characters as Bluesky counts them (graphemes). */
export const graphemes = (s: string) =>
  segmenter ? [...segmenter.segment(s)].length : [...s].length;

type Attach = "images" | "card" | "none";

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
  const [attach, setAttach] = useState<Attach>("card");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    void bridge.previewBlueskyPost(siteId, entryRef).then(
      (p) => {
        setPreview(p);
        setText(p.text);
        // An entry with images starts with them; the link then goes in the text.
        if (p.images?.some((i) => !i.problem)) setAttach("images");
      },
      (e) => setError(errorText(e)),
    );
  }, [bridge, siteId, entryRef]);

  const images = preview?.images ?? [];
  const usable = images.filter((i) => !i.problem).length;
  // With images, the link the card would carry is added to the end of the text.
  const tail = attach === "images" && preview && !text.includes(preview.link) ? preview.link : "";
  const n = graphemes(text.trim()) + (tail ? graphemes(tail) + 2 : 0);
  const limit = preview?.limit ?? 300;
  const post = async () => {
    setBusy(true);
    setError("");
    try {
      onDone(
        await bridge.postToBluesky(siteId, entryRef, {
          text,
          linkCard: attach !== "none",
          images: attach === "images",
        }),
      );
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };
  return (
    <div role="dialog" aria-labelledby="pr-bsky-title" className="pr-dialog pp-dialog">
      <header className="pp-head">
        <h2 id="pr-bsky-title">Post to Bluesky</h2>
        <p>Made from the collection&apos;s post text. Edit it here for this post only.</p>
      </header>
      {error && (
        <p role="alert" className="pr-error pp-error">
          {error}
        </p>
      )}
      {preview ? (
        <>
          <div className="pp-field">
            <label htmlFor="pr-bsky-text">Post text</label>
            <textarea
              id="pr-bsky-text"
              rows={5}
              value={text}
              onChange={(ev) => setText(ev.target.value)}
            />
            <div className="pp-count">
              {tail && <span className="pp-tail">+ link at the end</span>}
              <span className={n > limit ? "over" : ""} aria-live="polite">
                {n} / {limit}
              </span>
            </div>
          </div>
          <fieldset className="pp-field pp-attach">
            <legend>Attach</legend>
            <div className="pr-seg pp-seg" role="radiogroup" aria-label="Attach">
              {(
                [
                  ["images", usable ? `Images (${usable})` : "Images"],
                  ["card", "Link card"],
                  ["none", "Nothing"],
                ] as const
              ).map(([v, label]) => (
                <button
                  key={v}
                  type="button"
                  role="radio"
                  aria-checked={attach === v}
                  aria-pressed={attach === v}
                  disabled={v === "images" && usable === 0}
                  title={v === "images" && usable === 0 ? "The entry has no images to attach" : ""}
                  onClick={() => setAttach(v)}
                >
                  {label}
                </button>
              ))}
            </div>
            {attach === "images" && (
              <>
                <PostImages bridge={bridge} siteId={siteId} entryRef={entryRef} images={images} />
                <p className="pp-hint">
                  Bluesky shows one attachment, so the link to the entry goes at the end of the
                  text.
                </p>
              </>
            )}
            {attach === "card" && (
              <LinkCardPreview
                bridge={bridge}
                siteId={siteId}
                entryRef={entryRef}
                link={preview.link}
                title={preview.title}
                description={preview.description}
                image={preview.image}
              />
            )}
            {attach === "none" && (
              <p className="pp-hint">Just the text. The post won&apos;t link to the entry.</p>
            )}
          </fieldset>
          <footer className="pp-foot">
            <span className="pp-hint">A post can&apos;t be edited later.</span>
            <button type="button" onClick={onCancel} disabled={busy}>
              Cancel
            </button>
            <button
              type="button"
              className="pr-primary"
              onClick={() => void post()}
              disabled={busy || n === 0 || n > limit}
            >
              <Busy busy={!!busy} busyLabel="Posting…" label="Post" />
            </button>
          </footer>
        </>
      ) : !error ? (
        <SkelForm n={2} />
      ) : (
        <footer className="pp-foot">
          <button type="button" onClick={onCancel}>
            Close
          </button>
        </footer>
      )}
    </div>
  );
}
