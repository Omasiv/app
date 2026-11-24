import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
import { createPortal } from "react-dom";
import {
  errorText,
  type Bridge,
  type ConvertResult,
  type ImageEditOps,
  type ImageFormat,
  type ImagePreview,
  type MediaItem,
  type MediaRef,
} from "@pressroom/bridge";
import { formatSize, mediaName } from "./mediaFacts";
import { useThumb } from "./Thumb";
import { fileToBase64 as toBase64 } from "../content/media";
import { BackgroundControl } from "./BackgroundControl";
import { CANVASES, fillOps, type Fill } from "./fills";
import { Busy, Skeleton, Spinner } from "../loading";

type Frac = { x: number; y: number; w: number; h: number };
const FORMATS: Array<[ImageFormat, string]> = [
  ["jpeg", "JPEG"],
  ["webp", "WebP"],
  ["avif", "AVIF"],
  ["png", "PNG"],
];
const RATIOS: Array<[string, number | null]> = [
  ["Free", null],
  ["1:1", 1],
  ["16:9", 16 / 9],
  ["4:3", 4 / 3],
  ["4:5", 4 / 5],
];

const formatOfItem = (item: MediaItem): ImageFormat => {
  const ext = mediaName(item).split(".").pop()?.toLowerCase();
  return ext === "png" ? "png" : ext === "webp" ? "webp" : ext === "avif" ? "avif" : "jpeg";
};

/** The picture's size once rotated: 90 and 270 swap the sides. */
const rotated = (w: number, h: number, r: number) =>
  r === 90 || r === 270 ? { w: h, h: w } : { w, h };

/** A stand-in for the thumbnail hook while a file that is not stored yet is edited. */
const NO_ITEM = {
  id: "",
  path: "",
  source: "repo",
  targets: [],
  kind: "image",
  exists: false,
  versions: [],
  usage: [],
  metadata: { alt: null, focal: null },
} as unknown as MediaItem;

const fileFormat = (f: File): ImageFormat =>
  f.type === "image/png" || /\.png$/i.test(f.name)
    ? "png"
    : f.type === "image/webp" || /\.webp$/i.test(f.name)
      ? "webp"
      : f.type === "image/avif" || /\.avif$/i.test(f.name)
        ? "avif"
        : "jpeg";

interface EditorProps {
  bridge: Bridge;
  siteId: string;
  online: boolean;
  onClose(): void;
  /** A stored image: the edit is saved next to it. */
  item?: MediaItem;
  onSaved?(ref: MediaRef, result?: ConvertResult): void;
  /** A file about to be uploaded: the edited file replaces it. */
  file?: File;
  onUse?(file: File): void;
}

/** Edit an image: rotate, flip, crop, resize, canvas, background and format. A stored image is saved as a copy; a file about to be uploaded is replaced by the edited one. */
export function ImageEditor({
  bridge,
  siteId,
  item: stored,
  online,
  onClose,
  onSaved,
  file,
  onUse,
}: EditorProps) {
  const item = stored ?? NO_ITEM;
  const { box, src: thumb } = useThumb(bridge, siteId, item);
  const target = item.source === "s3" ? item.targets[0] : undefined;
  const key = item.key;
  const [original, setOriginal] = useState<string>();
  const [fileData, setFileData] = useState<string>();
  const [fileUrl, setFileUrl] = useState<string>();
  const name = file ? file.name : mediaName(item);
  useEffect(() => {
    if (!file) return;
    let live = true;
    toBase64(file).then(
      (b64) => {
        if (!live) return;
        setFileData(b64);
        setFileUrl(`data:${file.type || "image/jpeg"};base64,${b64}`);
      },
      (e) => live && setError(errorText(e)),
    );
    return () => {
      live = false;
    };
  }, [file]);
  const src = file ? fileUrl : (original ?? thumb);
  const [nat, setNat] = useState<{ w: number; h: number } | null>(null);
  const [format, setFormat] = useState<ImageFormat>(() => {
    const f = file ? fileFormat(file) : formatOfItem(item);
    return f === "png" || f === "jpeg" ? "webp" : "jpeg";
  });
  const startFormat = useRef(format);
  const [quality, setQuality] = useState(80);
  const [lossless, setLossless] = useState(false);
  const [rotate, setRotate] = useState<0 | 90 | 180 | 270>(0);
  const [flipH, setFlipH] = useState(false);
  const [flipV, setFlipV] = useState(false);
  const [crop, setCrop] = useState<Frac | null>(null);
  const [ratio, setRatio] = useState<number | null>(null);
  const [width, setWidth] = useState<number | "">("");
  const [canvasSize, setCanvasSize] = useState<{ w: number; h: number } | null>(null);
  const [fill, setFill] = useState<Fill>({ mode: "none" });
  const [view, setView] = useState<"edit" | "result">("result");
  const [preview, setPreview] = useState<ImagePreview | null>(null);
  const [busy, setBusy] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");

  useEffect(() => {
    if (file || !target || !online) return;
    let live = true;
    void bridge
      .previewImageEdit(siteId, { path: "", target, key, original: true, edit: { format: "png" } })
      .then(
        (p) => {
          if (live) setOriginal(`data:${p.mime};base64,${p.data}`);
        },
        () => {
          /* The edit request reports storage errors. */
        },
      );
    return () => {
      live = false;
    };
  }, [bridge, siteId, target, key, online, file]);

  useEffect(() => {
    if (!src) return;
    const im = new Image();
    im.onload = () => setNat({ w: im.naturalWidth, h: im.naturalHeight });
    im.src = src;
  }, [src]);

  const rot = nat ? rotated(nat.w, nat.h, rotate) : null;
  // The size after cropping, shown as the width box's placeholder.
  const afterCrop = rot && {
    w: Math.round(rot.w * (crop?.w ?? 1)),
    h: Math.round(rot.h * (crop?.h ?? 1)),
  };
  const canvas = canvasSize;

  const ops = useMemo<ImageEditOps>(
    () => ({
      format,
      quality: format === "png" ? undefined : quality,
      lossless: format === "webp" || format === "avif" ? lossless : undefined,
      rotate: rotate || undefined,
      flipH: flipH || undefined,
      flipV: flipV || undefined,
      crop:
        crop && rot
          ? {
              x: Math.round(crop.x * rot.w),
              y: Math.round(crop.y * rot.h),
              w: Math.max(1, Math.round(crop.w * rot.w)),
              h: Math.max(1, Math.round(crop.h * rot.h)),
            }
          : undefined,
      width: width ? Number(width) : undefined,
      canvasW: canvas?.w,
      canvasH: canvas?.h,
      ...fillOps(fill),
    }),
    [
      format,
      quality,
      lossless,
      rotate,
      flipH,
      flipV,
      crop,
      rot?.w,
      rot?.h,
      width,
      canvas?.w,
      canvas?.h,
      fill,
    ],
  );

  // The result is worked out by the core, a moment after the last change.
  const tick = useRef(0);
  useEffect(() => {
    const mine = ++tick.current;
    setBusy(true);
    if (file && fileData === undefined) return;
    const t = setTimeout(() => {
      (file
        ? bridge.previewImageData(fileData!, ops)
        : bridge.previewImageEdit(siteId, { path: item.path, target, key, edit: ops })
      ).then(
        (p) => {
          if (mine === tick.current) {
            setPreview(p);
            setError("");
            setBusy(false);
          }
        },
        (e) => {
          if (mine === tick.current) {
            setError(errorText(e));
            setBusy(false);
          }
        },
      );
    }, 280);
    return () => clearTimeout(t);
  }, [bridge, siteId, item.path, target, key, ops, file, fileData]);

  // Entries that use the original on the publish branch: converting can point them at the copy.
  const users = new Set(item.usage.filter((u) => !u.version.draft).map((u) => u.entry.path)).size;
  const use = () => {
    if (!file || !preview || !onUse) return;
    const bin = atob(preview.data);
    const bytes = new Uint8Array(bin.length);
    for (let i = 0; i < bin.length; i++) bytes[i] = bin.charCodeAt(i);
    const stem = file.name.replace(/\.[^.]*$/, "");
    onUse(
      new File([bytes], `${stem}${preview.ext || ""}`, {
        type: preview.mime,
        lastModified: Date.now(),
      }),
    );
  };
  const save = async (andUpdate = false) => {
    setSaving(true);
    setError("");
    try {
      if (andUpdate) {
        const r = await bridge.convertImage(siteId, { path: item.path, target, key, edit: ops });
        onSaved?.(r.media, r);
      } else
        onSaved?.(await bridge.saveImageEdit(siteId, { path: item.path, target, key, edit: ops }));
    } catch (e) {
      setError(errorText(e));
      setSaving(false);
    }
  };

  const pickRatio = (r: number | null) => {
    setRatio(r);
    if (r) setView("edit");
    if (r && rot) {
      // The biggest box of that shape, centred.
      const imgR = rot.w / rot.h;
      const w = r >= imgR ? 1 : r / imgR;
      const h = r >= imgR ? imgR / r : 1;
      setCrop({ x: (1 - w) / 2, y: (1 - h) / 2, w, h });
    } else if (r === null && crop === null) setCrop(null);
  };
  const turn = (d: 90 | -90) => {
    setCrop(null);
    setRatio(null);
    setRotate(((rotate + d + 360) % 360) as 0 | 90 | 180 | 270);
  };
  const reset = () => {
    setRotate(0);
    setFlipH(false);
    setFlipV(false);
    setCrop(null);
    setRatio(null);
    setWidth("");
    setCanvasSize(null);
    setFill({ mode: "none" });
    setLossless(false);
    setQuality(80);
  };

  const dirty =
    rotate !== 0 ||
    flipH ||
    flipV ||
    !!crop ||
    width !== "" ||
    !!canvasSize ||
    fill.mode !== "none" ||
    lossless ||
    quality !== 80 ||
    format !== startFormat.current;
  const [guard, setGuard] = useState(false);
  const [show, setShow] = useState<"edited" | "original" | "split">("edited");
  // Side by side only makes sense when the edit keeps the picture's shape (compression, format).
  const sameShape =
    !!preview &&
    !!nat &&
    preview.width === nat.w &&
    preview.height === nat.h &&
    rotate === 0 &&
    !flipH &&
    !flipV &&
    !crop;
  const mode = show === "split" && !sameShape ? "edited" : show;
  const [sheet, setSheet] = useState(false);
  const [update, setUpdate] = useState(false);
  const close = () => {
    if (dirty && !saving) setGuard(true);
    else onClose();
  };
  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === "Escape" && !saving) {
        if (guard) setGuard(false);
        else close();
      }
    };
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  });
  const delta = preview
    ? Math.round((1 - preview.size / Math.max(1, preview.originalSize)) * 100)
    : null;

  // At the top of the page, so a dialog it was opened from does not trap and shrink it.
  return createPortal(
    <div className="md-scrim md-ed-scrim">
      <div className="md-ed" role="dialog" aria-label={`Edit ${name}`}>
        <div className="md-ed-head">
          <span className="md-seg" role="radiogroup" aria-label="Show">
            {(["edited", "original", "split"] as const).map((m) => (
              <button
                key={m}
                type="button"
                role="radio"
                aria-checked={mode === m}
                disabled={m === "split" && !sameShape}
                title={
                  m === "split" && !sameShape
                    ? "Compare works when the edit keeps the picture's shape, like compression or a format change"
                    : undefined
                }
                onClick={() => {
                  setShow(m);
                  setView("result");
                }}
              >
                {m === "edited" ? "Edited" : m === "original" ? "Original" : "Compare"}
              </button>
            ))}
          </span>
          <span className="md-ed-title">
            <b>Edit {name}</b>
            <small>
              {nat ? `${nat.w}×${nat.h}` : ""}
              {file ? ` · ${formatSize(file.size)}` : ""}
            </small>
          </span>
          <span className="md-sizes md-sizes-head" role="status">
            {preview ? (
              <>
                <b>{formatSize(preview.originalSize)}</b> → <b>{formatSize(preview.size)}</b>{" "}
                <span className={delta !== null && delta > 0 ? "good" : "bad"}>
                  {delta !== null && delta > 0
                    ? `${delta}% smaller`
                    : delta !== null
                      ? `${-delta}% bigger`
                      : ""}
                </span>{" "}
                · {preview.width}×{preview.height}
              </>
            ) : busy ? (
              "Working it out…"
            ) : (
              ""
            )}
          </span>
          <button
            type="button"
            className="md-x"
            aria-label="Close"
            onClick={close}
            disabled={saving}
          >
            ✕
          </button>
        </div>
        <div className="md-ed-body">
          <Stage
            boxRef={box as React.RefObject<HTMLElement>}
            src={src}
            preview={view === "result" && mode !== "original" ? preview : null}
            compare={mode === "split"}
            rot={
              view === "result" && preview && mode !== "original"
                ? { w: preview.width, h: preview.height }
                : rot
            }
            rotate={rotate}
            flipH={flipH}
            flipV={flipV}
            crop={view === "edit" ? crop : null}
            ratio={ratio}
            onCrop={setCrop}
            busy={busy}
          />
          <div className="md-ed-side">
            <section aria-label="Format">
              <h4>Format</h4>
              <div className="ss-seg" role="radiogroup" aria-label="Format">
                {FORMATS.map(([f, label]) => (
                  <button
                    key={f}
                    type="button"
                    role="radio"
                    aria-checked={format === f}
                    className={format === f ? "on" : ""}
                    onClick={() => setFormat(f)}
                  >
                    {label}
                  </button>
                ))}
              </div>
              {format !== "png" && !lossless && (
                <label className="md-slide">
                  Quality <b>{quality}</b>
                  <input
                    type="range"
                    min={10}
                    max={100}
                    step={1}
                    value={quality}
                    aria-label="Quality"
                    onChange={(e) => setQuality(Number(e.target.value))}
                  />
                </label>
              )}
              {(format === "webp" || format === "avif") && (
                <label className="md-check">
                  <input
                    type="checkbox"
                    checked={lossless}
                    onChange={(e) => setLossless(e.target.checked)}
                  />
                  Lossless (bigger, no quality loss)
                </label>
              )}
            </section>
            <section aria-label="Size">
              <h4>Size</h4>
              <label className="md-field">
                Width (px)
                <input
                  type="number"
                  min={1}
                  max={nat?.w ?? undefined}
                  value={width}
                  placeholder={afterCrop ? String(afterCrop.w) : ""}
                  aria-label="Width"
                  onChange={(e) => setWidth(e.target.value ? Number(e.target.value) : "")}
                />
              </label>
              <p className="md-hint">
                {nat ? (
                  `Original ${nat.w}×${nat.h}. Never made larger.`
                ) : (
                  <Skeleton w={160} h={9} />
                )}
              </p>
            </section>
            <section aria-label="Rotate and flip">
              <h4>Rotate and flip</h4>
              <div className="md-tools">
                <button type="button" onClick={() => turn(-90)} aria-label="Rotate left">
                  ⟲ Left
                </button>
                <button type="button" onClick={() => turn(90)} aria-label="Rotate right">
                  ⟳ Right
                </button>
                <button
                  type="button"
                  aria-pressed={flipH}
                  onClick={() => setFlipH(!flipH)}
                  aria-label="Flip horizontally"
                >
                  ⇋ Flip
                </button>
                <button
                  type="button"
                  aria-pressed={flipV}
                  onClick={() => setFlipV(!flipV)}
                  aria-label="Flip vertically"
                >
                  ⇅ Flip
                </button>
              </div>
            </section>
            <section aria-label="Crop">
              <h4>
                Crop{" "}
                {crop && (
                  <button
                    type="button"
                    className="md-link"
                    onClick={() => {
                      setCrop(null);
                      setRatio(null);
                    }}
                  >
                    Clear
                  </button>
                )}
              </h4>
              <div className="md-folders" role="group" aria-label="Crop shape">
                {RATIOS.map(([label, r]) => (
                  <button
                    key={label}
                    type="button"
                    aria-pressed={ratio === r && (r !== null || crop !== null)}
                    onClick={() => pickRatio(r)}
                  >
                    {label}
                  </button>
                ))}
              </div>
              <button
                type="button"
                className="ctl-btn sm md-cropbtn"
                aria-pressed={view === "edit"}
                onClick={() => {
                  if (view === "edit") setView("result");
                  else {
                    setView("edit");
                    if (!crop && rot) setCrop({ x: 0.1, y: 0.1, w: 0.8, h: 0.8 });
                  }
                }}
              >
                {view === "edit" ? "Done cropping" : "Crop on the picture"}
              </button>
              <p className="md-hint">
                {view === "edit"
                  ? "Drag the box on the picture to move it, and its corner to resize."
                  : "Switch to Original or Compare (when available) at the top."}
              </p>
            </section>
            <section aria-label="Canvas">
              <h4>
                Canvas{" "}
                <span className="md-muted">
                  {canvas ? `${canvas.w} × ${canvas.h}` : "original size"}
                </span>
              </h4>
              <div className="md-pres" role="radiogroup" aria-label="Canvas presets">
                {CANVASES.map((c) => {
                  const on = c.size
                    ? canvas?.w === c.size.w && canvas?.h === c.size.h
                    : canvas === null;
                  return (
                    <button
                      key={c.name}
                      type="button"
                      role="radio"
                      aria-checked={on}
                      className={on ? "on" : ""}
                      aria-label={c.name}
                      onClick={() => setCanvasSize(c.size)}
                    >
                      <b>{c.name}</b>
                      <span>{c.hint}</span>
                    </button>
                  );
                })}
              </div>
              <div className="md-angle">
                <input
                  type="number"
                  min={1}
                  max={8000}
                  aria-label="Canvas width"
                  value={canvas?.w ?? ""}
                  placeholder={nat ? String(nat.w) : ""}
                  onChange={(e) =>
                    setCanvasSize(
                      e.target.value || canvas
                        ? {
                            w: Math.min(8000, Number(e.target.value) || 1),
                            h: canvas?.h ?? nat?.h ?? 1000,
                          }
                        : null,
                    )
                  }
                />
                <span className="md-muted">×</span>
                <input
                  type="number"
                  min={1}
                  max={8000}
                  aria-label="Canvas height"
                  value={canvas?.h ?? ""}
                  placeholder={nat ? String(nat.h) : ""}
                  onChange={(e) =>
                    setCanvasSize(
                      e.target.value || canvas
                        ? {
                            w: canvas?.w ?? nat?.w ?? 1000,
                            h: Math.min(8000, Number(e.target.value) || 1),
                          }
                        : null,
                    )
                  }
                />
                <span className="md-muted">px, up to 8000</span>
              </div>
              <p className="md-hint">
                Centres the image on a canvas this size. Never scaled up; typing a size switches to
                custom.
              </p>
            </section>
            <BackgroundControl fill={fill} onChange={setFill} />
          </div>
        </div>
        {error && (
          <p role="alert" className="pr-error">
            {error}
          </p>
        )}
        {!error && delta !== null && delta < 0 && (
          <p className="md-note warn md-ed-note">
            <b>Larger.</b> This version is larger than the original. Try a lower quality, or WebP.
          </p>
        )}
        <div className="md-ed-foot">
          <span className="md-foot-note">
            {file
              ? "The edited image is what gets uploaded."
              : "The original stays. Saving makes a copy."}
          </span>
          <span style={{ flex: 1 }} />
          <button type="button" onClick={reset} disabled={saving}>
            Reset
          </button>
          <button type="button" onClick={close} disabled={saving}>
            Cancel
          </button>
          {file ? (
            <button
              type="button"
              className="md-primary"
              disabled={!preview || busy || !!error}
              title="The edited image replaces this file in the upload"
              onClick={use}
            >
              Use edited image
            </button>
          ) : (
            <>
              <button
                type="button"
                className="md-primary"
                disabled={!preview || busy || saving || !online || !!error}
                title={
                  online
                    ? "The original is kept"
                    : "You're offline. This comes back when you reconnect."
                }
                onClick={() => {
                  setUpdate(false);
                  setSheet(true);
                }}
              >
                Save…
              </button>
            </>
          )}
        </div>
        {sheet && (
          <div className="md-ed-guard" role="dialog" aria-label="Save the edited image">
            <div>
              <h3>Save the edited image</h3>
              <p>
                Saves a copy
                {preview ? (
                  <>
                    {" "}
                    as{" "}
                    <span className="md-mono">
                      {name.replace(/\.[^.]*$/, "")}
                      {preview.ext}
                    </span>{" "}
                    (or with “-edited” added)
                  </>
                ) : null}{" "}
                next to the original
                {target
                  ? " in the same storage"
                  : ", committed to the publish branch like an upload"}
                . The name is chosen for you; a number is added if it's taken.
              </p>
              <label className="md-opt">
                <input
                  type="radio"
                  name="save-how"
                  checked={!update}
                  onChange={() => setUpdate(false)}
                />
                <span>
                  <b>Save a copy only</b>
                  <small>Entries keep using the original.</small>
                </span>
              </label>
              {!target && users > 0 && (
                <label className="md-opt">
                  <input
                    type="radio"
                    name="save-how"
                    checked={update}
                    onChange={() => setUpdate(true)}
                  />
                  <span>
                    <b>
                      Save a copy and update {users} {users === 1 ? "entry" : "entries"} that{" "}
                      {users === 1 ? "uses" : "use"} it
                    </b>
                    <small>
                      Each entry gets a draft pointing at the copy. Nothing is published, and the
                      original is kept.
                    </small>
                  </span>
                </label>
              )}
              <div className="md-dfoot">
                <button type="button" onClick={() => setSheet(false)} disabled={saving}>
                  Cancel
                </button>
                <button
                  type="button"
                  className="md-primary"
                  disabled={saving}
                  onClick={() => void save(update)}
                >
                  <Busy busy={!!saving} busyLabel="Saving…" label="Save" />
                </button>
              </div>
            </div>
          </div>
        )}
        {guard && (
          <div className="md-ed-guard" role="alertdialog" aria-label="Discard this edit?">
            <div>
              <h3>Discard this edit?</h3>
              <p>
                You've changed this image. If you close now, the edit is lost.{" "}
                {file
                  ? "The file you chose isn't affected either way."
                  : "The original isn't affected either way."}
              </p>
              <div className="md-dfoot">
                <button type="button" onClick={() => setGuard(false)}>
                  Keep editing
                </button>
                <button type="button" className="pr-danger" onClick={onClose}>
                  Discard
                </button>
              </div>
            </div>
          </div>
        )}
      </div>
    </div>,
    document.body,
  );
}

/** The picture, turned and flipped as asked, with a crop box over it; or the result the core made. */
function Stage({
  compare,
  boxRef,
  src,
  preview,
  rot,
  rotate,
  flipH,
  flipV,
  crop,
  ratio,
  onCrop,
  busy,
}: {
  compare: boolean;
  boxRef: React.RefObject<HTMLElement>;
  src: string | null | undefined;
  preview: ImagePreview | null;
  rot: { w: number; h: number } | null;
  rotate: number;
  flipH: boolean;
  flipV: boolean;
  crop: Frac | null;
  ratio: number | null;
  onCrop(c: Frac): void;
  busy: boolean;
}) {
  const area = useRef<HTMLDivElement>(null);
  const [split, setSplit] = useState(50);
  const cmp = useRef(false);
  const [fit, setFit] = useState({ w: 0, h: 0 });
  useLayoutEffect(() => {
    const el = area.current;
    if (!el || !rot) return;
    const measure = () => {
      const scale = Math.min((el.clientWidth - 8) / rot.w, (el.clientHeight - 8) / rot.h, 1.5);
      setFit({
        w: Math.max(1, Math.floor(rot.w * scale)),
        h: Math.max(1, Math.floor(rot.h * scale)),
      });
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
    const dx = (e.clientX - d.sx) / fit.w,
      dy = (e.clientY - d.sy) / fit.h;
    if (d.mode === "move") {
      onCrop({
        ...d.start,
        x: Math.min(1 - d.start.w, Math.max(0, d.start.x + dx)),
        y: Math.min(1 - d.start.h, Math.max(0, d.start.y + dy)),
      });
    } else {
      let w = Math.min(1 - d.start.x, Math.max(0.05, d.start.w + dx));
      let h = Math.min(1 - d.start.y, Math.max(0.05, d.start.h + dy));
      if (ratio && rot) {
        h = (w * rot.w) / (ratio * rot.h);
        if (d.start.y + h > 1) {
          h = 1 - d.start.y;
          w = (h * ratio * rot.h) / rot.w;
        }
      }
      onCrop({ ...d.start, w, h });
    }
  };
  const onUp = () => {
    drag.current = null;
  };
  const startCrop = () => {
    if (!crop && rot) onCrop({ x: 0.1, y: 0.1, w: 0.8, h: 0.8 });
  };

  const sideways = rotate === 90 || rotate === 270;
  return (
    <div className="md-stage-area" ref={area}>
      <span
        ref={boxRef}
        className="md-stage"
        style={{ width: fit.w, height: fit.h }}
        onPointerMove={onMove}
        onPointerUp={onUp}
        onPointerLeave={onUp}
      >
        {preview ? (
          <>
            <img
              className="md-stage-img"
              src={`data:${preview.mime};base64,${preview.data}`}
              alt="The result"
              style={{ width: "100%", height: "100%", objectFit: "contain" }}
            />
            {compare && src && (
              <img
                className="md-stage-img md-cmp-a"
                src={src}
                alt="The original"
                style={{
                  position: "absolute",
                  inset: 0,
                  width: "100%",
                  height: "100%",
                  objectFit: "contain",
                  clipPath: `inset(0 ${100 - split}% 0 0)`,
                }}
              />
            )}
            {compare && src && (
              <>
                <span className="md-cmp-lab" style={{ left: 8 }}>
                  Original
                </span>
                <span className="md-cmp-lab" style={{ right: 8 }}>
                  Edited
                </span>
                <span
                  className="md-cmp-bar"
                  role="slider"
                  tabIndex={0}
                  aria-label="Compare the original and the edited image"
                  aria-valuemin={0}
                  aria-valuemax={100}
                  aria-valuenow={Math.round(split)}
                  style={{ left: `${split}%` }}
                  onPointerDown={(e) => {
                    e.preventDefault();
                    (e.target as HTMLElement).setPointerCapture?.(e.pointerId);
                    cmp.current = true;
                  }}
                  onPointerMove={(e) => {
                    if (!cmp.current) return;
                    const r = (
                      e.currentTarget.parentElement as HTMLElement
                    ).getBoundingClientRect();
                    setSplit(Math.min(100, Math.max(0, ((e.clientX - r.left) / r.width) * 100)));
                  }}
                  onPointerUp={() => {
                    cmp.current = false;
                  }}
                  onKeyDown={(e) => {
                    if (e.key === "ArrowLeft") {
                      e.preventDefault();
                      setSplit((v) => Math.max(0, v - (e.shiftKey ? 10 : 2)));
                    } else if (e.key === "ArrowRight") {
                      e.preventDefault();
                      setSplit((v) => Math.min(100, v + (e.shiftKey ? 10 : 2)));
                    }
                  }}
                >
                  <span aria-hidden="true">⇔</span>
                </span>
              </>
            )}
          </>
        ) : src ? (
          <>
            <img
              className="md-stage-img"
              src={src}
              alt="The original"
              style={{
                position: "absolute",
                left: "50%",
                top: "50%",
                width: sideways ? fit.h : fit.w,
                height: sideways ? fit.w : fit.h,
                transform: `translate(-50%, -50%) scale(${flipH ? -1 : 1}, ${flipV ? -1 : 1}) rotate(${rotate}deg)`,
              }}
            />
            {crop && (
              <span
                className="md-crop-box"
                style={{
                  left: `${crop.x * 100}%`,
                  top: `${crop.y * 100}%`,
                  width: `${crop.w * 100}%`,
                  height: `${crop.h * 100}%`,
                }}
                onPointerDown={onDown("move")}
                aria-label="Crop box"
              >
                <span
                  className="md-crop-grip"
                  onPointerDown={onDown("size")}
                  aria-label="Resize the crop"
                />
              </span>
            )}
            {!crop && (
              <button type="button" className="md-crop-start" onClick={startCrop}>
                Crop
              </button>
            )}
          </>
        ) : (
          <span className="md-hint">
            <Spinner label="Loading" />
          </span>
        )}
        {busy && <span className="md-busy" aria-hidden="true" />}
      </span>
    </div>
  );
}
