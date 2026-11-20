import { useEffect, useMemo, useState } from "react";
import { errorText, type Bridge, type StorageIdentity, type Media, type MediaItem, type MediaRef } from "@pressroom/bridge";
import { formatSize } from "./mediaFacts";

export const isImageFile = (f: File) => f.type.startsWith("image/") || /\.(jpe?g|png|gif|webp|avif|svg|heic)$/i.test(f.name);

/** A file's bytes as base64, which is how the core takes them. */
export function toBase64(file: File): Promise<string> {
  return new Promise((resolve, reject) => {
    const r = new FileReader();
    r.onload = () => resolve(String(r.result).split(",")[1] ?? "");
    r.onerror = () => reject(r.error ?? new Error(`could not read ${file.name}`));
    r.readAsDataURL(file);
  });
}

export interface UploadOptions {
  media: string;
  folder: string;
}

/** Choose where a batch of images goes: the media source and, for a repository folder, a subfolder. */
export function AddImagesDialog({ bridge, siteId, files, items, onCancel, onStart }: {
  bridge: Bridge; siteId: string; files: File[]; items: MediaItem[];
  onCancel(): void; onStart(files: File[], options: UploadOptions): void;
}) {
  const [targets, setTargets] = useState<Media[] | null>(null);
  const [error, setError] = useState("");
  const [media, setMedia] = useState("");
  const [folder, setFolder] = useState("");
  const images = files.filter(isImageFile);
  const skipped = files.length - images.length;

  useEffect(() => {
    let live = true;
    bridge.getSchema(siteId).then(
      (s) => { if (!live) return; setTargets(s.media ?? []); setMedia(s.media?.[0]?.name ?? ""); },
      (e) => live && setError(errorText(e)),
    );
    return () => { live = false; };
  }, [bridge, siteId]);
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape") onCancel(); };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onCancel]);

  const target = targets?.find((t) => t.name === media);
  const folders = useMemo(() => {
    if (!target || target.storage !== "repo") return [];
    const out = new Set<string>();
    for (const i of items) {
      if (i.source !== "repo" || !i.path.startsWith(`${target.input}/`)) continue;
      const dir = i.path.slice(target.input.length + 1).split("/").slice(0, -1).join("/");
      if (dir) out.add(dir);
    }
    return [...out].sort();
  }, [items, target]);
  const dir = [target?.input, folder.trim().replace(/^\/|\/$/g, "")].filter(Boolean).join("/");

  return (
    <div className="md-scrim">
      <div className="pr-dialog md-dialog" role="dialog" aria-label="Add images">
        <h3>Add {images.length} {images.length === 1 ? "image" : "images"}</h3>
        {error && <p role="alert" className="pr-error">{error}</p>}
        {targets && targets.length === 0 && <p className="md-note warn">This site has no media source yet. Add one in Settings &gt; Media first.</p>}
        <ul className="md-files" aria-label="Files to add">
          {images.map((f, i) => <li key={`${f.name}${i}`}><span>{f.name}</span><small>{formatSize(f.size)}</small></li>)}
        </ul>
        {skipped > 0 && <p className="md-hint">{skipped} {skipped === 1 ? "file is" : "files are"} not {skipped === 1 ? "an image and was" : "images and were"} left out.</p>}
        {targets && targets.length > 0 && (
          <>
            {(
              <label className="md-field">Save to
                <select value={media} onChange={(e) => setMedia(e.target.value)} aria-label="Media source">
                  {targets.map((t) => <option key={t.name} value={t.name}>{t.name} · {t.storage === "s3" ? "object storage" : t.input}</option>)}
                </select>
                {targets.length === 1 && <small className="md-hint">Only one media source is set up. Add more in Settings &gt; Media.</small>}
              </label>
            )}
            {target?.storage === "repo" ? (
              <label className="md-field">Folder
                <input list="md-folders" value={folder} onChange={(e) => setFolder(e.target.value)} placeholder="Optional, like 2026/travel" spellCheck={false} aria-label="Folder" />
                <datalist id="md-folders">{folders.map((f) => <option key={f} value={f} />)}</datalist>
                {folders.length > 0 && (
                  <span className="md-folders" role="group" aria-label="Existing folders">
                    <button type="button" aria-pressed={folder === ""} onClick={() => setFolder("")}>{target.input}</button>
                    {folders.slice(0, 12).map((f) => <button key={f} type="button" aria-pressed={folder === f} onClick={() => setFolder(f)}>{f}</button>)}
                  </span>
                )}
                <small className="md-hint">Saved in <span className="md-mono">{dir}/</span>. Large images are resized to {target.maxWidth || 2000}px wide and stripped of location data.</small>
              </label>
            ) : (
              <p className="md-hint">Uploaded to the {target?.s3?.bucket} bucket{target?.s3?.prefix ? `, in ${target.s3.prefix}` : ""}.</p>
            )}
            {target?.storage === "repo" && <p className="md-hint">Repository images are saved to {`the publish branch`} straight away; they are not held in a draft.</p>}
          </>
        )}
        <div className="md-dfoot">
          <button type="button" onClick={onCancel}>Cancel</button>
          <button type="button" className="md-primary" disabled={!target || images.length === 0} onClick={() => onStart(images, { media, folder })}>Add {images.length} {images.length === 1 ? "image" : "images"}</button>
        </div>
      </div>
    </div>
  );
}

export interface UploadRow {
  id: number;
  file: File;
  state: "waiting" | "working" | "done" | "failed";
  message?: string;
  /** The media source that has no storage chosen on this device. */
  unbound?: string;
  ref?: MediaRef;
}

/** One line per file: waiting, adding, added (with what became of it) or failed (with a retry). */
export function UploadProgress({ rows, identities, onRetry, onBind, onDismiss }: { rows: UploadRow[]; identities: StorageIdentity[]; onRetry(row: UploadRow): void; onBind(row: UploadRow, storageId: string): void; onDismiss(): void }) {
  const [pick, setPick] = useState("");
  const left = rows.filter((r) => r.state === "waiting" || r.state === "working").length;
  const failed = rows.filter((r) => r.state === "failed").length;
  return (
    <div className="md-upr" role="status" aria-label="Adding images">
      <div className="md-uph">
        <b>{left > 0 ? `Adding ${rows.length} ${rows.length === 1 ? "image" : "images"}…` : failed > 0 ? `${rows.length - failed} added, ${failed} failed` : `Added ${rows.length} ${rows.length === 1 ? "image" : "images"}`}</b>
        {left === 0 && <button type="button" onClick={onDismiss}>Dismiss</button>}
      </div>
      {rows.map((r) => (
        <div key={r.id} className={`md-upl ${r.state}`}>
          <span className="n">{r.file.name}</span>
          <span className="bar" aria-hidden="true"><i /></span>
          <span className="s">
            {r.state === "waiting" ? "Waiting" : r.state === "working" ? "Adding…" : r.state === "done" ? `Added · ${r.ref?.width}×${r.ref?.height}` : r.message}
            {r.state === "failed" && !r.unbound && <button type="button" className="md-link" onClick={() => onRetry(r)}>Retry</button>}
          </span>
          {r.state === "failed" && r.unbound && (
            <span className="md-bindrow">
              <select aria-label={`Storage for ${r.unbound}`} value={pick} onChange={(e) => setPick(e.target.value)}>
                <option value="">{identities.length === 0 ? "No saved storage. Add one in Settings > Object storage" : "Choose the storage to use"}</option>
                {identities.map((x) => <option key={x.id} value={x.id}>{x.label} · {x.endpoint}</option>)}
              </select>
              <button type="button" disabled={!pick} onClick={() => onBind(r, pick)}>Use it and retry</button>
            </span>
          )}
          {r.state === "done" && r.ref?.warnings?.map((w) => <small key={w} className="md-hint w">{w}</small>)}
        </div>
      ))}
    </div>
  );
}
