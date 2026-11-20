import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { errorText, type Bridge, type ConvertResult, type ImageEditOps, type ImageFormat, type ImagePreview, type MediaItem, type MediaRef } from "@pressroom/bridge";
import { formatSize, mediaName } from "./mediaFacts";
import { useThumb } from "./Thumb";

type Frac = { x: number; y: number; w: number; h: number };
const FORMATS: Array<[ImageFormat, string]> = [["jpeg", "JPEG"], ["webp", "WebP"], ["avif", "AVIF"], ["png", "PNG"]];
const RATIOS: Array<[string, number | null]> = [["Free", null], ["1:1", 1], ["16:9", 16 / 9], ["4:3", 4 / 3], ["4:5", 4 / 5]];
const SWATCHES = ["#ffffff", "#000000", "#f5f1e8", "#1f2937"];

const formatOfItem = (item: MediaItem): ImageFormat => {
  const ext = mediaName(item).split(".").pop()?.toLowerCase();
  return ext === "png" ? "png" : ext === "webp" ? "webp" : ext === "avif" ? "avif" : "jpeg";
};

/** The picture's size once rotated: 90 and 270 swap the sides. */
const rotated = (w: number, h: number, r: number) => (r === 90 || r === 270 ? { w: h, h: w } : { w, h });

/** Edit an image and save the result next to the original: rotate, flip, crop, resize, canvas, background and format. */
export function ImageEditor({ bridge, siteId, item, online, onClose, onSaved }: {
  bridge: Bridge; siteId: string; item: MediaItem; online: boolean; onClose(): void; onSaved(ref: MediaRef, result?: ConvertResult): void;
}) {
  const { box, src: thumb } = useThumb(bridge, siteId, item);
  const target = item.source === "s3" ? item.targets[0] : undefined;
  const key = item.key;
  const [original, setOriginal] = useState<string>();
  const src = original ?? thumb;
  const [nat, setNat] = useState<{ w: number; h: number } | null>(null);
  const [format, setFormat] = useState<ImageFormat>(() => (formatOfItem(item) === "png" ? "webp" : formatOfItem(item) === "jpeg" ? "webp" : "jpeg"));
  const [quality, setQuality] = useState(80);
  const [lossless, setLossless] = useState(false);
  const [rotate, setRotate] = useState<0 | 90 | 180 | 270>(0);
  const [flipH, setFlipH] = useState(false);
  const [flipV, setFlipV] = useState(false);
  const [crop, setCrop] = useState<Frac | null>(null);
  const [ratio, setRatio] = useState<number | null>(null);
  const [width, setWidth] = useState<number | "">("");
  const [canvasRatio, setCanvasRatio] = useState<number | null>(null);
  const [background, setBackground] = useState("");
  const [view, setView] = useState<"edit" | "result">("edit");
  const [preview, setPreview] = useState<ImagePreview | null>(null);
  const [busy, setBusy] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (!target || !online) return;
    let live = true;
    void bridge.previewImageEdit(siteId, { path: "", target, key, original: true, edit: { format: "png" } }).then(
      (p) => { if (live) setOriginal(`data:${p.mime};base64,${p.data}`); },
      () => { /* The edit request reports storage errors. */ },
    );
    return () => { live = false; };
  }, [bridge, siteId, target, key, online]);

  useEffect(() => {
    if (!src) return;
    const im = new Image();
    im.onload = () => setNat({ w: im.naturalWidth, h: im.naturalHeight });
    im.src = src;
  }, [src]);

  const rot = nat ? rotated(nat.w, nat.h, rotate) : null;
  // The size after crop and resize, from which a canvas ratio is worked out.
  const afterCrop = rot && { w: Math.round(rot.w * (crop?.w ?? 1)), h: Math.round(rot.h * (crop?.h ?? 1)) };
  const afterResize = afterCrop && { w: width ? Math.min(Number(width), afterCrop.w) : afterCrop.w, h: width ? Math.max(1, Math.round((afterCrop.h * Math.min(Number(width), afterCrop.w)) / afterCrop.w)) : afterCrop.h };
  const canvas = afterResize && canvasRatio
    ? afterResize.w / afterResize.h >= canvasRatio ? { w: afterResize.w, h: Math.round(afterResize.w / canvasRatio) } : { w: Math.round(afterResize.h * canvasRatio), h: afterResize.h }
    : null;

  const ops = useMemo<ImageEditOps>(() => ({
    format, quality: format === "png" ? undefined : quality, lossless: format === "webp" || format === "avif" ? lossless : undefined,
    rotate: rotate || undefined, flipH: flipH || undefined, flipV: flipV || undefined,
    crop: crop && rot ? { x: Math.round(crop.x * rot.w), y: Math.round(crop.y * rot.h), w: Math.max(1, Math.round(crop.w * rot.w)), h: Math.max(1, Math.round(crop.h * rot.h)) } : undefined,
    width: width ? Number(width) : undefined,
    canvasW: canvas?.w, canvasH: canvas?.h,
    background: background || undefined,
  }), [format, quality, lossless, rotate, flipH, flipV, crop, rot?.w, rot?.h, width, canvas?.w, canvas?.h, background]);

  // The result is worked out by the core, a moment after the last change.
  const tick = useRef(0);
  useEffect(() => {
    const mine = ++tick.current;
    setBusy(true);
    const t = setTimeout(() => {
      bridge.previewImageEdit(siteId, { path: item.path, target, key, edit: ops }).then(
        (p) => { if (mine === tick.current) { setPreview(p); setError(""); setBusy(false); } },
        (e) => { if (mine === tick.current) { setError(errorText(e)); setBusy(false); } },
      );
    }, 280);
    return () => clearTimeout(t);
  }, [bridge, siteId, item.path, target, key, ops]);

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => { if (e.key === "Escape" && !saving) onClose(); };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [onClose, saving]);

  // Entries that use the original on the publish branch: converting can point them at the copy.
  const users = new Set(item.usage.filter((u) => !u.version.draft).map((u) => u.entry.path)).size;
  const save = async (andUpdate = false) => {
    setSaving(true);
    setError("");
    try {
      if (andUpdate) {
        const r = await bridge.convertImage(siteId, { path: item.path, target, key, edit: ops });
        onSaved(r.media, r);
      } else onSaved(await bridge.saveImageEdit(siteId, { path: item.path, target, key, edit: ops }));
    } catch (e) {
      setError(errorText(e));
      setSaving(false);
    }
  };

  const pickRatio = (r: number | null) => {
    setRatio(r);
    if (r && rot) {
      // The biggest box of that shape, centred.
      const imgR = rot.w / rot.h;
      const w = r >= imgR ? 1 : (r / imgR);
      const h = r >= imgR ? imgR / r : 1;
      setCrop({ x: (1 - w) / 2, y: (1 - h) / 2, w, h });
    } else if (r === null && crop === null) setCrop(null);
  };
  const turn = (d: 90 | -90) => { setCrop(null); setRatio(null); setRotate((((rotate + d + 360) % 360) as 0 | 90 | 180 | 270)); };
  const reset = () => { setRotate(0); setFlipH(false); setFlipV(false); setCrop(null); setRatio(null); setWidth(""); setCanvasRatio(null); setBackground(""); setLossless(false); setQuality(80); };

  const delta = preview ? Math.round((1 - preview.size / Math.max(1, preview.originalSize)) * 100) : null;

  return (
    <div className="md-scrim">
      <div className="md-ed" role="dialog" aria-label={`Edit ${mediaName(item)}`}>
        <div className="md-ed-head">
          <b>Edit {mediaName(item)}</b>
          <span className="md-seg" role="tablist" aria-label="Show">
            <button type="button" role="tab" aria-selected={view === "edit"} onClick={() => setView("edit")}>Original</button>
            <button type="button" role="tab" aria-selected={view === "result"} onClick={() => setView("result")}>Result</button>
          </span>
          <button type="button" className="md-x" aria-label="Close" onClick={onClose} disabled={saving}>✕</button>
        </div>
        <div className="md-ed-body">
          <Stage boxRef={box as React.RefObject<HTMLElement>} src={src} preview={view === "result" ? preview : null} rot={rot} rotate={rotate} flipH={flipH} flipV={flipV} crop={view === "edit" ? crop : null} ratio={ratio} onCrop={setCrop} busy={busy} />
          <div className="md-ed-side">
            <section aria-label="Format">
              <h4>Format</h4>
              <div className="ss-seg" role="radiogroup" aria-label="Format">
                {FORMATS.map(([f, label]) => <button key={f} type="button" role="radio" aria-checked={format === f} className={format === f ? "on" : ""} onClick={() => setFormat(f)}>{label}</button>)}
              </div>
              {format !== "png" && !lossless && (
                <label className="md-slide">Quality <b>{quality}</b>
                  <input type="range" min={10} max={100} step={1} value={quality} aria-label="Quality" onChange={(e) => setQuality(Number(e.target.value))} />
                </label>
              )}
              {(format === "webp" || format === "avif") && <label className="md-check"><input type="checkbox" checked={lossless} onChange={(e) => setLossless(e.target.checked)} />Lossless (bigger, no quality loss)</label>}
            </section>
            <section aria-label="Size">
              <h4>Size</h4>
              <label className="md-field">Width (px)
                <input type="number" min={1} max={nat?.w ?? undefined} value={width} placeholder={afterCrop ? String(afterCrop.w) : ""} aria-label="Width" onChange={(e) => setWidth(e.target.value ? Number(e.target.value) : "")} />
              </label>
              <p className="md-hint">{nat ? `Original ${nat.w}×${nat.h}. Never made larger.` : "Loading…"}</p>
            </section>
            <section aria-label="Rotate and flip">
              <h4>Rotate and flip</h4>
              <div className="md-tools">
                <button type="button" onClick={() => turn(-90)} aria-label="Rotate left">⟲ Left</button>
                <button type="button" onClick={() => turn(90)} aria-label="Rotate right">⟳ Right</button>
                <button type="button" aria-pressed={flipH} onClick={() => setFlipH(!flipH)} aria-label="Flip horizontally">⇋ Flip</button>
                <button type="button" aria-pressed={flipV} onClick={() => setFlipV(!flipV)} aria-label="Flip vertically">⇅ Flip</button>
              </div>
            </section>
            <section aria-label="Crop">
              <h4>Crop {crop && <button type="button" className="md-link" onClick={() => { setCrop(null); setRatio(null); }}>Clear</button>}</h4>
              <div className="md-folders" role="group" aria-label="Crop shape">
                {RATIOS.map(([label, r]) => <button key={label} type="button" aria-pressed={ratio === r && (r !== null || crop !== null)} onClick={() => pickRatio(r)}>{label}</button>)}
              </div>
              <p className="md-hint">Drag the box on the picture to move it, and its corner to resize.</p>
            </section>
            <section aria-label="Canvas and background">
              <h4>Canvas and background</h4>
              <div className="md-folders" role="group" aria-label="Pad to">
                {[["None", null], ["1:1", 1], ["16:9", 16 / 9], ["4:3", 4 / 3], ["4:5", 4 / 5]].map(([label, r]) => (
                  <button key={String(label)} type="button" aria-pressed={canvasRatio === r} onClick={() => setCanvasRatio(r as number | null)}>{label as string}</button>
                ))}
              </div>
              <div className="md-bg">
                <button type="button" aria-pressed={background === ""} onClick={() => setBackground("")}>Transparent</button>
                {SWATCHES.map((c) => <button key={c} type="button" className="sw" aria-label={`Background ${c}`} aria-pressed={background === c} style={{ background: c }} onClick={() => setBackground(c)} />)}
                <input type="color" aria-label="Background colour" value={background || "#ffffff"} onChange={(e) => setBackground(e.target.value)} />
              </div>
              <p className="md-hint">{canvas ? `Padded to ${canvas.w}×${canvas.h}. ` : ""}A background fills transparent areas{canvasRatio ? " and the padding" : ""}. JPEG has no transparency, so it goes on white.</p>
            </section>
          </div>
        </div>
        {error && <p role="alert" className="pr-error">{error}</p>}
        <div className="md-ed-foot">
          <span className="md-sizes" role="status">
            {preview ? <><b>{formatSize(preview.originalSize)}</b> → <b>{formatSize(preview.size)}</b> <span className={delta !== null && delta > 0 ? "good" : "bad"}>{delta !== null && delta > 0 ? `${delta}% smaller` : delta !== null ? `${-delta}% bigger` : ""}</span> · {preview.width}×{preview.height}</> : busy ? "Working it out…" : ""}
          </span>
          <span style={{ flex: 1 }} />
          <button type="button" onClick={reset} disabled={saving}>Reset</button>
          <button type="button" onClick={onClose} disabled={saving}>Cancel</button>
          {!target && users > 0 && <button type="button" disabled={!preview || busy || saving || !online || !!error} title="Saves the copy, and starts a draft for each entry that uses this image, pointing it at the copy. The original stays until you remove it." onClick={() => void save(true)}>Save and update {users} {users === 1 ? "entry" : "entries"}</button>}
          <button type="button" className="md-primary" disabled={!preview || busy || saving || !online || !!error} title={online ? "The original is kept" : "You're offline. This comes back when you reconnect."} onClick={() => void save()}>{saving ? "Saving…" : "Save as a copy"}</button>
        </div>
      </div>
    </div>
  );
}

/** The picture, turned and flipped as asked, with a crop box over it; or the result the core made. */
function Stage({ boxRef, src, preview, rot, rotate, flipH, flipV, crop, ratio, onCrop, busy }: {
  boxRef: React.RefObject<HTMLElement>; src: string | null | undefined; preview: ImagePreview | null; rot: { w: number; h: number } | null;
  rotate: number; flipH: boolean; flipV: boolean; crop: Frac | null; ratio: number | null; onCrop(c: Frac): void; busy: boolean;
}) {
  const area = useRef<HTMLDivElement>(null);
  const [fit, setFit] = useState({ w: 0, h: 0 });
  useLayoutEffect(() => {
    const el = area.current;
    if (!el || !rot) return;
    const measure = () => {
      const scale = Math.min((el.clientWidth - 8) / rot.w, (el.clientHeight - 8) / rot.h, 1.5);
      setFit({ w: Math.max(1, Math.floor(rot.w * scale)), h: Math.max(1, Math.floor(rot.h * scale)) });
    };
    measure();
    const ro = typeof ResizeObserver !== "undefined" ? new ResizeObserver(measure) : null;
    ro?.observe(el);
    return () => ro?.disconnect();
  }, [rot?.w, rot?.h]);

  const drag = useRef<{ mode: "move" | "size"; sx: number; sy: number; start: Frac } | null>(null);
  const onDown = (mode: "move" | "size") => (e: React.PointerEvent) => {
    if (!crop) return;
    e.preventDefault();
    e.stopPropagation();
    (e.target as HTMLElement).setPointerCapture?.(e.pointerId);
    drag.current = { mode, sx: e.clientX, sy: e.clientY, start: crop };
  };
  const onMove = (e: React.PointerEvent) => {
    const d = drag.current;
    if (!d || !fit.w) return;
    const dx = (e.clientX - d.sx) / fit.w, dy = (e.clientY - d.sy) / fit.h;
    if (d.mode === "move") {
      onCrop({ ...d.start, x: Math.min(1 - d.start.w, Math.max(0, d.start.x + dx)), y: Math.min(1 - d.start.h, Math.max(0, d.start.y + dy)) });
    } else {
      let w = Math.min(1 - d.start.x, Math.max(0.05, d.start.w + dx));
      let h = Math.min(1 - d.start.y, Math.max(0.05, d.start.h + dy));
      if (ratio && rot) {
        h = (w * rot.w) / (ratio * rot.h);
        if (d.start.y + h > 1) { h = 1 - d.start.y; w = (h * ratio * rot.h) / rot.w; }
      }
      onCrop({ ...d.start, w, h });
    }
  };
  const onUp = () => { drag.current = null; };
  const startCrop = () => { if (!crop && rot) onCrop({ x: 0.1, y: 0.1, w: 0.8, h: 0.8 }); };

  const sideways = rotate === 90 || rotate === 270;
  return (
    <div className="md-stage-area" ref={area}>
      <span ref={boxRef} className="md-stage" style={{ width: fit.w, height: fit.h }} onPointerMove={onMove} onPointerUp={onUp} onPointerLeave={onUp}>
        {preview ? (
          <img className="md-stage-img" src={`data:${preview.mime};base64,${preview.data}`} alt="The result" style={{ width: "100%", height: "100%", objectFit: "contain", background: "repeating-conic-gradient(var(--sunk) 0% 25%, var(--panel) 0% 50%) 0 0 / 14px 14px" }} />
        ) : src ? (
          <>
            <img className="md-stage-img" src={src} alt="The original" style={{ position: "absolute", left: "50%", top: "50%", width: sideways ? fit.h : fit.w, height: sideways ? fit.w : fit.h, transform: `translate(-50%, -50%) scale(${flipH ? -1 : 1}, ${flipV ? -1 : 1}) rotate(${rotate}deg)` }} />
            {crop && (
              <span className="md-crop-box" style={{ left: `${crop.x * 100}%`, top: `${crop.y * 100}%`, width: `${crop.w * 100}%`, height: `${crop.h * 100}%` }} onPointerDown={onDown("move")} aria-label="Crop box">
                <span className="md-crop-grip" onPointerDown={onDown("size")} aria-label="Resize the crop" />
              </span>
            )}
            {!crop && <button type="button" className="md-crop-start" onClick={startCrop}>Crop</button>}
          </>
        ) : <span className="md-hint">Loading…</span>}
        {busy && <span className="md-busy" aria-hidden="true" />}
      </span>
    </div>
  );
}
