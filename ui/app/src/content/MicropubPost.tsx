import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type EntryRef,
  type MicropubPost as Post,
  type MicropubPreview,
} from "@pressroom/bridge";
import { PostImages } from "./PostImages";
import { Busy, SkelForm } from "../loading";

/** Write and send the one Micropub post for a published entry. */
export function MicropubPost({
  bridge,
  siteId,
  entryRef,
  onDone,
  onCancel,
}: {
  bridge: Bridge;
  siteId: string;
  entryRef: EntryRef;
  onDone(post: Post): void;
  onCancel(): void;
}) {
  const [preview, setPreview] = useState<MicropubPreview | null>(null);
  const [text, setText] = useState("");
  const [withImages, setWithImages] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    void bridge.previewMicropubPost(siteId, entryRef).then(
      (p) => {
        setPreview(p);
        setText(p.text);
      },
      (e) => setError(errorText(e)),
    );
  }, [bridge, siteId, entryRef]);

  const images = preview?.images ?? [];
  const usable = images.filter((i) => !i.problem).length;
  const post = async () => {
    setBusy(true);
    setError("");
    try {
      onDone(
        await bridge.postEntryToMicropub(siteId, entryRef, {
          text,
          ...(withImages ? {} : { noImages: true }),
        }),
      );
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };
  const also = preview
    ? [
        preview.name && `the title “${preview.title}” as the post's name`,
        preview.tags?.length && `tags ${preview.tags.join(", ")}`,
      ].filter(Boolean)
    : [];
  return (
    <div role="dialog" aria-labelledby="pr-mp-title" className="pr-dialog pp-dialog">
      <header className="pp-head">
        <h2 id="pr-mp-title">Post to Micropub</h2>
        <p>Made from the collection&apos;s post text. The post links to the entry.</p>
      </header>
      {error && (
        <p role="alert" className="pr-error pp-error">
          {error}
        </p>
      )}
      {preview ? (
        <>
          <div className="pp-field">
            <label htmlFor="pr-mp-text">Post text</label>
            <textarea
              id="pr-mp-text"
              rows={5}
              value={text}
              onChange={(ev) => setText(ev.target.value)}
            />
            <div className="pp-count">
              <span aria-live="polite">{[...text.trim()].length} characters, no limit</span>
            </div>
          </div>
          {also.length > 0 && <p className="pp-hint">Also sent: {also.join("; ")}.</p>}
          {images.length > 0 && (
            <fieldset className="pp-field pp-attach">
              <legend>Images</legend>
              <label className="pp-check">
                <input
                  type="checkbox"
                  checked={withImages && usable > 0}
                  disabled={usable === 0}
                  onChange={(ev) => setWithImages(ev.target.checked)}
                />
                Attach {usable === 1 ? "the image" : `${usable} images`} from the entry
              </label>
              {withImages && usable > 0 ? (
                <>
                  <PostImages bridge={bridge} siteId={siteId} entryRef={entryRef} images={images} />
                  <p className="pp-hint">
                    Sent by address: the server fetches each image from your site or media store.
                  </p>
                </>
              ) : (
                <p className="pp-hint">The post is the text alone.</p>
              )}
            </fieldset>
          )}
          <footer className="pp-foot">
            <span className="pp-hint">A post can&apos;t be edited from here later.</span>
            <button type="button" onClick={onCancel} disabled={busy}>
              Cancel
            </button>
            <button
              type="button"
              className="pr-primary"
              onClick={() => void post()}
              disabled={busy || text.trim() === ""}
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
