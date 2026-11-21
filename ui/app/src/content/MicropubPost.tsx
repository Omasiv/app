import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type EntryRef,
  type MicropubPost as Post,
  type MicropubPreview,
} from "@pressroom/bridge";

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

  const post = async () => {
    setBusy(true);
    setError("");
    try {
      onDone(await bridge.postEntryToMicropub(siteId, entryRef, { text }));
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };
  return (
    <div role="dialog" aria-labelledby="pr-mp-title" className="pr-dialog">
      <h2 id="pr-mp-title">Post to Micropub</h2>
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
          <p className="pr-muted" aria-live="polite">
            {[...text.trim()].length} characters, no limit.
          </p>
          {(preview.name || (preview.tags?.length ?? 0) > 0) && (
            <p className="pr-muted">
              Also sent:{" "}
              {[
                preview.name && `the title “${preview.title}” as the post's name`,
                preview.tags?.length && `tags ${preview.tags.join(", ")}`,
              ]
                .filter(Boolean)
                .join("; ")}
              .
            </p>
          )}
          <p className="pr-muted">
            The post links to {preview.link}. A post can't be edited from here later.
          </p>
          <button type="button" onClick={onCancel} disabled={busy}>
            Cancel
          </button>{" "}
          <button
            type="button"
            className="pr-primary"
            onClick={() => void post()}
            disabled={busy || text.trim() === ""}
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
