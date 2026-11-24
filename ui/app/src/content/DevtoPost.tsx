import { Dialog } from "@pressroom/components";
import { useEffect, useState } from "react";
import {
  errorText,
  type Bridge,
  type DevtoPost as Post,
  type DevtoPreview,
  type EntryRef,
} from "@pressroom/bridge";
import { Busy, SkelForm } from "../loading";

/** Review and send the one dev.to article for a published entry. */
export function DevtoPost({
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
  const [preview, setPreview] = useState<DevtoPreview | null>(null);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  useEffect(() => {
    void bridge
      .previewDevtoArticle(siteId, entryRef)
      .then(setPreview, (e) => setError(errorText(e)));
  }, [bridge, siteId, entryRef]);

  const post = async () => {
    setBusy(true);
    setError("");
    try {
      onDone(await bridge.postEntryToDevto(siteId, entryRef));
    } catch (e) {
      setError(errorText(e));
      setBusy(false);
    }
  };
  return (
    <Dialog open onOpenChange={(o) => !o && !busy && onCancel()} title="Post to dev.to" width={520}>
      {error && (
        <p role="alert" className="pr-error">
          {error}
        </p>
      )}
      {preview ? (
        <>
          <p>
            <strong>{preview.title}</strong>
          </p>
          <label>
            Article (Markdown){" "}
            <textarea rows={8} readOnly value={preview.markdown} aria-label="Article text" />
          </label>
          {preview.warnings && preview.warnings.length > 0 && (
            <ul role="group" aria-label="Warnings" className="pr-error">
              {preview.warnings.map((w) => (
                <li key={w}>{w}</li>
              ))}
            </ul>
          )}
          <p className="pr-muted">
            Canonical link: {preview.canonicalUrl}.{" "}
            {preview.publish
              ? "It is published on dev.to at once."
              : "It is saved as a draft on dev.to; check it there, then publish it yourself."}
            {preview.tags && preview.tags.length > 0 && ` Tags: ${preview.tags.join(", ")}.`}
            {preview.cover && ` Cover: ${preview.cover}.`} A post can't be edited from here later.
          </p>
          <button type="button" onClick={onCancel} disabled={busy}>
            Cancel
          </button>{" "}
          <button type="button" className="pr-primary" onClick={() => void post()} disabled={busy}>
            <Busy busy={!!busy} busyLabel="Posting…" label="Post" />
          </button>
        </>
      ) : !error ? (
        <SkelForm n={2} />
      ) : (
        <button type="button" onClick={onCancel}>
          Close
        </button>
      )}
    </Dialog>
  );
}
