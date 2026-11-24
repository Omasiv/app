import { Button } from "@pressroom/components";
import { useState } from "react";
import type { Bridge, ImageLocation, MediaItem, SaveResult } from "@pressroom/bridge";
import { PickFromMedia } from "./MediaGrid";

export interface FixImageProps {
  bridge: Bridge;
  siteId: string;
  image: ImageLocation;
  items: MediaItem[];
  draft?: string;
  disabled?: boolean;
  onFixed(result: SaveResult): void;
  onCancel(): void;
}

/** Repairs one image reference with a selected library asset. */
export function FixImage({
  bridge,
  siteId,
  image,
  items,
  draft,
  disabled,
  onFixed,
  onCancel,
}: FixImageProps) {
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState("");
  return (
    <section aria-label="Replace image">
      <p>Replace {image.url}</p>
      {error && <p role="alert">{error}</p>}
      <fieldset disabled={busy || disabled}>
        <legend>Choose an image</legend>
        <PickFromMedia
          items={items}
          entryPath={image.ref.path}
          draft={draft}
          onPick={(choice) => {
            setBusy(true);
            setError("");
            void bridge
              .fixImage(siteId, {
                ref: image.ref,
                bodyLine: image.bodyLine,
                col: image.col,
                old: image.url,
                new: choice.url,
              })
              .then(onFixed, (reason: unknown) =>
                setError(reason instanceof Error ? reason.message : String(reason)),
              )
              .finally(() => setBusy(false));
          }}
        />
        <Button onPress={onCancel}>Cancel</Button>
      </fieldset>
    </section>
  );
}
