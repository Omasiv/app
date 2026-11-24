import { Dialog } from "@pressroom/components";
import { useEffect, useState } from "react";
import type { Bridge, EntryRef, ImageLocation, MediaItem, SaveResult } from "@pressroom/bridge";
import { FixImage } from "./FixImage";

interface RepairImagesProps {
  bridge: Bridge;
  siteId: string;
  entry: EntryRef;
  draft?: string;
  disabled?: boolean;
  onFixed(result: SaveResult): void;
  /** Changes when the user asks to repair (kebab menu or the footer button). */
  request?: number;
  /** Re-check for broken images when this changes (the body was saved). */
  checkKey?: unknown;
  /** How many image references do not resolve. */
  onBroken?(count: number): void;
}

/** Finds image references and opens the library picker for one reference. */
export function RepairImages({
  bridge,
  siteId,
  entry,
  draft,
  disabled,
  onFixed,
  request = 0,
  checkKey,
  onBroken,
}: RepairImagesProps) {
  const [images, setImages] = useState<ImageLocation[] | null>(null);
  const [items, setItems] = useState<MediaItem[]>([]);
  const [selected, setSelected] = useState<ImageLocation | null>(null);
  const [message, setMessage] = useState("");
  const [, setBusy] = useState(false);
  // Which references no longer resolve: the footer offers repair only when there are some.
  useEffect(() => {
    let live = true;
    (async () => {
      try {
        const refs = (await bridge.entryImages(siteId, entry))
          .filter((r) => !/^[a-z]+:\/\//i.test(r.url))
          .slice(0, 30);
        let broken = 0;
        for (const r of refs) {
          try {
            await bridge.getMedia(siteId, entry, r.url);
          } catch {
            broken++;
          }
        }
        if (live) onBroken?.(broken);
      } catch {
        if (live) onBroken?.(0);
      }
    })();
    return () => {
      live = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [bridge, siteId, entry.path, checkKey]);
  useEffect(() => {
    if (request > 0) void open();
  }, [request]); // eslint-disable-line react-hooks/exhaustive-deps
  async function open() {
    setBusy(true);
    setMessage("");
    try {
      const references = await bridge.entryImages(siteId, entry);
      const assets: MediaItem[] = [];
      let cursor: string | undefined;
      let incomplete = false;
      do {
        const page = await bridge.listMedia(siteId, { kind: "image", limit: 100, cursor });
        assets.push(...page.items);
        incomplete ||= page.targetStatuses.some((target) => !target.complete);
        cursor = page.nextCursor;
      } while (cursor);
      setImages(references);
      setItems(assets);
      if (incomplete) setMessage("Some media targets could not be fully listed.");
    } catch (error) {
      setMessage(error instanceof Error ? error.message : String(error));
    } finally {
      setBusy(false);
    }
  }
  const shown = images !== null || selected !== null;
  // A dialog over the page: this component sits in the editor's footer bar, where inline content squeezes the editor out.
  return (
    <section aria-label="Image references">
      {message && !shown && <p role="status">{message}</p>}
      {shown && (
        <Dialog
          open
          width={560}
          onOpenChange={(o) => {
            if (o) return;
            if (selected) setSelected(null);
            else {
              setImages(null);
              setMessage("");
            }
          }}
          title={selected ? "Fix this image" : "Image references"}
        >
          {selected ? (
            <FixImage
              bridge={bridge}
              siteId={siteId}
              image={selected}
              items={items}
              draft={draft}
              disabled={disabled}
              onFixed={(result) => {
                setSelected(null);
                setImages(null);
                setMessage("");
                onFixed(result);
              }}
              onCancel={() => setSelected(null)}
            />
          ) : (
            <>
              {images && images.length > 0 && message && (
                <p role="status" className="md-hint">
                  {message}
                </p>
              )}
              {images && images.length === 0 ? (
                <p>No image references found.</p>
              ) : (
                <ul className="md-files">
                  {(images ?? []).map((image) => (
                    <li key={`${image.bodyLine}:${image.col}`}>
                      <button type="button" disabled={disabled} onClick={() => setSelected(image)}>
                        {image.url} · line {image.bodyLine}
                      </button>
                    </li>
                  ))}
                </ul>
              )}
              <div className="md-dfoot">
                <button
                  type="button"
                  onClick={() => {
                    setImages(null);
                    setMessage("");
                  }}
                >
                  Close
                </button>
              </div>
            </>
          )}
        </Dialog>
      )}
    </section>
  );
}
