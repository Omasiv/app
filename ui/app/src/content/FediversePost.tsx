import { Button, Checkbox, Dialog, Notice, Select, TextArea } from "@pressroom/components";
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
    <Dialog
      open
      onOpenChange={(o) => !o && !busy && onCancel()}
      title="Post to the fediverse"
      description="Made from the collection's post text. Links count as a fixed length; the post links to the entry."
      width={520}
    >
      {error && <Notice kind="error">{error}</Notice>}
      {preview ? (
        <>
          <div className="pp-field">
            <TextArea
              label="Post text"
              rows={5}
              maxRows={14}
              value={text}
              onChange={setText}
              footer={
                <span className="pp-count">
                  <span className={n > limit ? "over" : ""} aria-live="polite">
                    {n} / {limit}
                  </span>
                </span>
              }
            />
          </div>
          <div className="pp-field">
            <label htmlFor="pr-fed-vis" className="pp-label">
              Visibility
            </label>
            <div className="pp-visibility-control">
              <Select
                bare
                label=""
                id="pr-fed-vis"
                value={visibility}
                onChange={(picked) => setVisibility(picked as "public" | "unlisted")}
              >
                <option value="public">Public</option>
                <option value="unlisted">Unlisted (not on public timelines)</option>
              </Select>
            </div>
          </div>
          {images.length > 0 && (
            <fieldset className="pp-field pp-attach">
              <legend>Images</legend>
              <div className="pp-check">
                <Checkbox
                  label={`Attach ${usable === 1 ? "the image" : `${usable} images`} from the entry`}
                  checked={withImages && usable > 0}
                  disabled={usable === 0}
                  onChange={setWithImages}
                />
              </div>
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
            <Button disabled={busy} onPress={onCancel}>
              Cancel
            </Button>
            <Button
              variant="primary"
              onPress={() => void post()}
              disabled={!!busy || n === 0 || n > limit}
            >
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
