import { Button, Dialog, Notice, TextArea, toast } from "@pressroom/components";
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
  const copy = (text: string) =>
    void navigator.clipboard.writeText(text).then(
      () => toast({ title: "Article copied.", kind: "success" }),
      () => toast({ title: "Couldn't copy the article.", kind: "error" }),
    );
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
      {error && <Notice kind="error">{error}</Notice>}
      {preview ? (
        <>
          <p>
            <strong>{preview.title}</strong>
          </p>
          <TextArea
            label="Article (Markdown)"
            value={preview.markdown}
            onChange={() => {}}
            readOnly
            mono
            rows={14}
            help="This is what dev.to receives. Edit the entry to change it."
            footer={
              <Button size="small" onPress={() => copy(preview.markdown)}>
                Copy
              </Button>
            }
          />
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
            {preview.cover && ` Cover: ${preview.cover}.`}
          </p>
          <footer className="pp-foot">
            <span className="pp-hint">A post can&apos;t be edited from here later.</span>
            <Button disabled={busy} onPress={onCancel}>
              Cancel
            </Button>
            <Button variant="primary" onPress={() => void post()} disabled={!!busy}>
              <Busy busy={!!busy} busyLabel="Posting…" label="Post" />
            </Button>
          </footer>
        </>
      ) : !error ? (
        <SkelForm n={2} />
      ) : (
        <footer className="pp-foot">
          <Button onPress={onCancel}>Close</Button>
        </footer>
      )}
    </Dialog>
  );
}
