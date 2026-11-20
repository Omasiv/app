import { useState } from "react";
import type { Bridge, EntryRef, ImageLocation, MediaItem, SaveResult } from "@pressroom/bridge";
import { FixImage } from "./FixImage";

interface RepairImagesProps {
 bridge: Bridge;
 siteId: string;
 entry: EntryRef;
 draft?: string;
 disabled?: boolean;
 onFixed(result: SaveResult): void;
}

/** Finds image references and opens the library picker for one reference. */
export function RepairImages({ bridge, siteId, entry, draft, disabled, onFixed }: RepairImagesProps) {
 const [images, setImages] = useState<ImageLocation[] | null>(null);
 const [items, setItems] = useState<MediaItem[]>([]);
 const [selected, setSelected] = useState<ImageLocation | null>(null);
 const [message, setMessage] = useState("");
 const [busy, setBusy] = useState(false);
 const open = async () => {
  setBusy(true); setMessage("");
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
   setImages(references); setItems(assets);
   if (incomplete) setMessage("Some media targets could not be fully listed.");
  } catch (error) { setMessage(error instanceof Error ? error.message : String(error)); }
  finally { setBusy(false); }
 };
 return <section aria-label="Image references">
  <button type="button" disabled={disabled || busy} onClick={() => void open()}>Repair image…</button>
  {message && <p role="status">{message}</p>}
  {images && !selected && <div>
   {images.length === 0 ? <p>No image references found.</p> : <ul>{images.map((image) => <li key={`${image.bodyLine}:${image.col}`}><button type="button" disabled={disabled} onClick={() => setSelected(image)}>{image.url} · line {image.bodyLine}</button></li>)}</ul>}
   <button type="button" onClick={() => setImages(null)}>Close</button>
  </div>}
  {selected && <FixImage bridge={bridge} siteId={siteId} image={selected} items={items} draft={draft} disabled={disabled}
   onFixed={(result) => { setSelected(null); setImages(null); onFixed(result); }} onCancel={() => setSelected(null)} />}
 </section>;
}
