import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type EntryRef,
  type FediversePost as Post,
  type FediversePreview,
} from "@pressroom/bridge";
import { countChars } from "./fediverseText";
import { PostImages } from "./PostImages";
import { Busy, SkelForm } from "../loading";

/** Write and send the one fediverse post for a published entry. */
export function FediversePost({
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
  const [preview, setPreview] = useState<FediversePreview | null>(null);
  const [text, setText] = useState("");
  const [visibility, setVisibility] = useState<"public" | "unlisted">("public");
  const [withImages, setWithImages] = useState(true);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    void bridge.previewFediversePost(siteId, entryRef).then(
      (p) => {
        setPreview(p);
        setText(p.text);
        setVisibility(p.visibility);
      },
      (e) => setError(errorText(e)),
    );
  }, [bridge, siteId, entryRef]);

  const n = countChars(text.trim());
  const limit = preview?.limit ?? 500;
  const post = async () => {
    setBusy(true);
    setError("");
    try {
      onDone(
        await bridge.postEntryToFediverse(siteId, entryRef, {
          text,
          visibility,
          ...(withImages ? {} : { noImages: true }),
        }),
      );
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };
  const images = preview?.images ?? [];
  const usable = images.filter((i) => !i.problem).length;
  return (
    <div role="dialog" aria-labelledby="pr-fed-title" className="pr-dialog pp-dialog">
      <header className="pp-head">
        <h2 id="pr-fed-title">Post to the fediverse</h2>
        <p>
          Made from the collection&apos;s post text. Links count as a fixed length; the post links
          to the entry.
        </p>
      </header>
      {error && (
        <p role="alert" className="pr-error pp-error">
          {error}
        </p>
      )}
      {preview ? (
        <>
          <div className="pp-field">
            <label htmlFor="pr-fed-text">Post text</label>
            <textarea
              id="pr-fed-text"
              rows={5}
              value={text}
              onChange={(ev) => setText(ev.target.value)}
            />
            <div className="pp-count">
              <span className={n > limit ? "over" : ""} aria-live="polite">
                {n} / {limit}
              </span>
            </div>
          </div>
          <div className="pp-field">
            <label htmlFor="pr-fed-vis">Visibility</label>
            <select
              id="pr-fed-vis"
              value={visibility}
              onChange={(ev) => setVisibility(ev.target.value as "public" | "unlisted")}
            >
              <option value="public">Public</option>
              <option value="unlisted">Unlisted (not on public timelines)</option>
            </select>
          </div>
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
                <PostImages bridge={bridge} siteId={siteId} entryRef={entryRef} images={images} />
              ) : (
                <p className="pp-hint">
                  The server shows a preview of the entry&apos;s link instead.
                </p>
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
