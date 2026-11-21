import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type EntryRef,
  type FediversePost as Post,
  type FediversePreview,
} from "@pressroom/bridge";
import { countChars } from "./fediverseText";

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
      onDone(await bridge.postEntryToFediverse(siteId, entryRef, { text, visibility }));
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };
  return (
    <div role="dialog" aria-labelledby="pr-fed-title" className="pr-dialog">
      <h2 id="pr-fed-title">Post to the fediverse</h2>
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
          <label>
            Visibility
            <select
              value={visibility}
              onChange={(ev) => setVisibility(ev.target.value as "public" | "unlisted")}
            >
              <option value="public">Public</option>
              <option value="unlisted">Unlisted (not on public timelines)</option>
            </select>
          </label>
          <p className="pr-muted">
            Links count as a fixed length. The post links to {preview.link}. A post can't be edited
            from here later.
          </p>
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
