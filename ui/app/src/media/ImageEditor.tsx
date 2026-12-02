import {
  Button,
  Checkbox,
  ComparisonHandle,
  CropBox,
  cropBetween,
  type CropFrac,
  Dialog,
  Notice,
  RowButton,
  RadioGroup,
  Segmented,
  Slider,
  TextField,
} from "@omasiv/components";
import { useEffect, useLayoutEffect, useMemo, useRef, useState, type ReactNode } from "react";
import {
  errorText,
  type Bridge,
  type ConvertResult,
  type ImageEditOps,
  type ImageFormat,
  type ImagePreview,
  type MediaItem,
  type MediaRef,
} from "@omasiv/bridge";
import { LARGE_BYTES, formatSize, mediaName } from "./mediaFacts";
import { useThumb } from "./Thumb";
import { fileToBase64 as toBase64 } from "../content/media";
import { BackgroundControl } from "./BackgroundControl";
import { fillOps, MODE_LABEL, type Fill } from "./fills";
import { Busy, Spinner } from "../loading";
import { LiveCanvas, geometry, type Geometry, type LiveEdit } from "./LiveCanvas";
import { EditorToolbar, ToolCard, toolLabel, type ToolId } from "./editor";
import { useCommands } from "@omasiv/commands";

type Show = "edited" | "original" | "split";

const FORMATS: Array<[ImageFormat, string]> = [
  ["jpeg", "JPEG"],
  ["webp", "WebP"],
  ["avif", "AVIF"],
  ["png", "PNG"],
];
const EXT: Record<ImageFormat, string> = {
  jpeg: ".jpg",
  webp: ".webp",
  avif: ".avif",
  png: ".png",
};
const LINK_CARD = 1200 / 630;
/** A crop shape: "original" keeps the picture's own shape; null is free. */
const SHAPES: Array<[string, "original" | number | null]> = [
  ["Free", null],
  ["Original", "original"],
  ["Square", 1],
  ["4:3", 4 / 3],
  ["3:2", 3 / 2],
  ["16:9", 16 / 9],
  ["4:5", 4 / 5],
  ["9:16", 9 / 16],
  ["Link card", LINK_CARD],
];

/** The preview box for a shape: its ratio drawn at 24px, or a dashed box for a free crop. */
function shapeBox(ratio: number | null): React.CSSProperties {
  if (ratio === null) return { width: 20, height: 20, borderStyle: "dashed" };
  const side = 20;
  return ratio >= 1 ? { width: side, height: side / ratio } : { width: side * ratio, height: side };
}

/** What a shape means, in words, on the right of its row. */
function shapeHint(label: string, rot: { w: number; h: number } | null): string {
  if (label === "Free") return "Any";
  if (label === "Original") return rot ? `${rot.w} × ${rot.h}` : "Picture";
  if (label === "Square") return "1:1";
  if (label === "Link card") return "1200 × 630";
  return label;
}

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

export function canKeepOriginalFormat(name: string, mime: string): boolean {
  const ext = name.split(".").pop()?.toLowerCase();
  if (ext) return ["jpg", "jpeg", "png", "webp", "avif"].includes(ext);
  return ["image/jpeg", "image/png", "image/webp", "image/avif"].includes(mime.toLowerCase());
}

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
  /** Told when the edit gains or loses unsaved changes (the image editor window uses it to ask before quitting). */
  onDirtyChange?(dirty: boolean): void;
  /** In the editor window: the whole window is the editor (no dialog around it). */
  inWindow?: boolean;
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
  onDirtyChange,
  inWindow,
}: EditorProps) {
  const item = stored ?? NO_ITEM;
  const { box, src: thumb } = useThumb(bridge, siteId, item);
  const target = item.source === "s3" ? item.targets[0] : undefined;
  const key = item.key;
  const [original, setOriginal] = useState<string>();
  const [fileData, setFileData] = useState<string>();
  const [fileUrl, setFileUrl] = useState<string>();
  const name = file ? file.name : mediaName(item);
  const keepable = file
    ? canKeepOriginalFormat(file.name, file.type)
    : canKeepOriginalFormat(name, "");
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
  const [srcImg, setSrcImg] = useState<HTMLImageElement | null>(null);
  const sourceFormat = file ? fileFormat(file) : formatOfItem(item);
  // By default the picture keeps its own format and quality: only the edits change it.
  const [keep, setKeep] = useState(keepable);
  const [pick, setFormat] = useState<ImageFormat>(() =>
    sourceFormat === "png" || sourceFormat === "jpeg" ? "webp" : "jpeg",
  );
  const format: ImageFormat = keep ? sourceFormat : pick;
  // The open tool's card, or null for none. Crop is open when the editor opens.
  const [tool, setTool] = useState<ToolId | null>("crop");
  const [quality, setQuality] = useState(80);
  const [lossless, setLossless] = useState(false);
  const [rotate, setRotate] = useState<0 | 90 | 180 | 270>(0);
  const [flipH, setFlipH] = useState(false);
  const [flipV, setFlipV] = useState(false);
  const [crop, setCrop] = useState<CropFrac | null>(null);
  const [ratio, setRatio] = useState<number | null>(null);
  const [width, setWidth] = useState<number | "">("");
  // The exact height, when the width and height are not locked together; "" keeps the picture's shape.
  const [height, setHeight] = useState<number | "">("");
  const [lockSize, setLockSize] = useState(true);
  const [canvasSize, setCanvasSize] = useState<{ w: number; h: number } | null>(null);
  const [fill, setFill] = useState<Fill>({ mode: "none" });
  // The frame's spacing: the inset, and the corner radii of the canvas and of the picture (percents).
  const [inset, setInset] = useState(0);
  const [outerR, setOuterR] = useState(0);
  const [innerR, setInnerR] = useState(0);
  // With the lock on, changing one side of the canvas changes the other to keep its shape.
  const [lockAspect, setLockAspect] = useState(false);
  // The width over height the canvas keeps while locked: taken once when the lock turns on, so
  // typing a number does not change the ratio it is measured against.
  const [lockedRatio, setLockedRatio] = useState(1);
  const [preview, setPreview] = useState<ImagePreview | null>(null);
  const [busy, setBusy] = useState(false);
  const [saving, setSaving] = useState(false);
  const [error, setError] = useState("");
  const [saveError, setSaveError] = useState("");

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
    im.onload = () => {
      setNat({ w: im.naturalWidth, h: im.naturalHeight });
      setSrcImg(im);
    };
    im.src = src;
  }, [src]);

  const rot = nat ? rotated(nat.w, nat.h, rotate) : null;
  // The size after cropping: the picture the size step works on.
  const afterCrop = rot && {
    w: Math.round(rot.w * (crop?.w ?? 1)),
    h: Math.round(rot.h * (crop?.h ?? 1)),
  };
  const baseW = afterCrop?.w ?? 0;
  const baseH = afterCrop?.h ?? 0;
  const curW = width ? Math.min(Number(width), baseW) : baseW;
  const curH = baseW
    ? height
      ? Math.min(Number(height), baseH)
      : Math.max(1, Math.round((baseH * curW) / baseW))
    : 0;
  const pct = baseW ? Math.max(5, Math.min(100, Math.round((curW / baseW) * 100))) : 100;
  // The canvas the edit works on. It is there from the start, the size of the output, so every
  // change (spacing, radius, padding) lands on it. Only a canvas the person sets is sent to the core.
  const canvas = canvasSize ?? (curW && curH ? { w: curW, h: curH } : null);
  const setScale = (p: number) => {
    setWidth(p >= 100 ? "" : Math.max(1, Math.round((baseW * p) / 100)));
    setHeight("");
  };
  const clampTo = (n: number, max: number) => Math.min(max, Math.max(1, Math.round(n)));
  // Sets one side of the size. Locked, the other follows the shape; unlocked, the other side stays.
  const setSizeSide = (side: "w" | "h", v: number) => {
    if (!baseW || !baseH) return;
    if (lockSize) {
      const w = clampTo(side === "w" ? v : (v * baseW) / baseH, baseW);
      setWidth(w >= baseW ? "" : w);
      setHeight("");
      return;
    }
    setWidth(side === "w" ? clampTo(v, baseW) : curW);
    setHeight(side === "h" ? clampTo(v, baseH) : curH);
  };
  // The size the saved picture will have: the canvas when there is one, else the picture as sized.
  const outDims = canvas ?? (baseW ? { w: curW, h: curH } : null);
  // What is on screen is drawn here, in the page; the core only makes the saved file.
  const liveEdit: LiveEdit = {
    rotate,
    flipH,
    flipV,
    crop,
    width,
    height,
    canvas,
    inset,
    outer: outerR,
    inner: innerR,
    fill,
  };
  const geo = nat ? geometry(nat, liveEdit) : null;

  const ops = useMemo<ImageEditOps>(
    () => ({
      format,
      // Kept: the same format, saved at a high quality. Lossless would only swell a lossy original.
      quality: format === "png" ? undefined : keep ? 92 : quality,
      lossless: format === "webp" || format === "avif" ? !keep && lossless : undefined,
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
      height: height ? Number(height) : undefined,
      // The default canvas is the output's own size, so only a set canvas, or a spacing that needs
      // one, is sent: a big picture's default canvas would otherwise trip the core's size limit.
      canvasW: canvasSize || inset || outerR || innerR ? canvas?.w : undefined,
      canvasH: canvasSize || inset || outerR || innerR ? canvas?.h : undefined,
      inset: inset || undefined,
      outerRadius: outerR || undefined,
      innerRadius: innerR || undefined,
      ...fillOps(fill),
    }),
    [
      format,
      quality,
      lossless,
      keep,
      rotate,
      flipH,
      flipV,
      crop,
      rot?.w,
      rot?.h,
      width,
      height,
      canvas?.w,
      canvas?.h,
      inset,
      outerR,
      innerR,
      fill,
    ],
  );

  // The core makes the real file only when asked (Check size, Save, Use): it is slow on big
  // pictures, and what is on screen is drawn in the page.
  const opsKey = JSON.stringify(ops);
  const [previewKey, setPreviewKey] = useState("");
  const fresh = !!preview && previewKey === opsKey;
  const runPreview = async (): Promise<ImagePreview | null> => {
    if (file && fileData === undefined) return null;
    setBusy(true);
    try {
      const p = await (file
        ? bridge.previewImageData(fileData!, ops)
        : bridge.previewImageEdit(siteId, { path: item.path, target, key, edit: ops }));
      setPreview(p);
      setPreviewKey(opsKey);
      setError("");
      return p;
    } catch (e) {
      setError(errorText(e));
      return null;
    } finally {
      setBusy(false);
    }
  };

  // Entries that use the original on the publish branch: converting can point them at the copy.
  const users = new Set(item.usage.filter((u) => !u.version.draft).map((u) => u.entry.path)).size;
  const use = async () => {
    if (!file || !onUse) return;
    const preview = fresh ? previewNow() : await runPreview();
    if (!preview) return;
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
  const previewNow = () => preview;
  const save = async (andUpdate = false) => {
    setSaving(true);
    setSaveError("");
    try {
      if (andUpdate) {
        const r = await bridge.convertImage(siteId, { path: item.path, target, key, edit: ops });
        onSaved?.(r.media, r);
      } else
        onSaved?.(await bridge.saveImageEdit(siteId, { path: item.path, target, key, edit: ops }));
    } catch (e) {
      setSaveError(errorText(e));
      setSaving(false);
    }
  };

  /** Crop to a shape: the biggest box of that shape, centred on the picture. */
  const pickShape = (choice: "original" | number | null) => {
    const r = choice === "original" ? (rot ? rot.w / rot.h : null) : choice;
    setRatio(r);
    if (r && rot) {
      const imgR = rot.w / rot.h;
      const w = r >= imgR ? 1 : r / imgR;
      const h = r >= imgR ? imgR / r : 1;
      setCrop({ x: (1 - w) / 2, y: (1 - h) / 2, w, h });
    }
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
    setHeight("");
    setCanvasSize(null);
    setFill({ mode: "none" });
    setInset(0);
    setOuterR(0);
    setInnerR(0);
    setLossless(false);
    setQuality(80);
    setKeep(true);
  };

  const dirty =
    rotate !== 0 ||
    flipH ||
    flipV ||
    !!crop ||
    width !== "" ||
    height !== "" ||
    !!canvasSize ||
    fill.mode !== "none" ||
    inset > 0 ||
    outerR > 0 ||
    innerR > 0 ||
    !keep;
  useEffect(() => onDirtyChange?.(dirty), [dirty, onDirtyChange]);
  const [guard, setGuard] = useState(false);
  const [show, setShow] = useState<Show>("edited");
  // Side by side only makes sense when the edit keeps the picture's shape (compression, format).
  const shapeSame =
    rotate === 0 &&
    !flipH &&
    !flipV &&
    !crop &&
    width === "" &&
    height === "" &&
    !canvasSize &&
    fill.mode === "none" &&
    !inset &&
    !outerR &&
    !innerR;
  const mode: Show = show === "split" && !shapeSame ? "edited" : show;
  // Crop works on the edited picture, drawn in full with its box; the live canvas shows the result.
  const cropping = tool === "crop" && mode === "edited";
  const live = mode === "edited" && !cropping;
  const [sheet, setSheet] = useState(false);
  const [update, setUpdate] = useState(false);
  const openSave = () => {
    setUpdate(false);
    setSaveError("");
    setSheet(true);
  };
  // ⌘S opens the same save sheet as Save…, and only when there is something to save.
  useCommands([
    {
      id: "image-editor.save",
      title: "Save edited image",
      keys: "$mod+s",
      allowInInputs: true,
      preventDefault: true,
      run: () => {
        if (!dirty || busy || saving || !online || error) return;
        openSave();
      },
    },
    // In the window there is no dialog to close, so Escape closes the editor here (same order: the
    // discard question first, then the editor, through the unsaved check).
    {
      id: "image-editor.escape",
      title: "Close the image editor",
      keys: "Escape",
      allowInInputs: true,
      enabled: !!inWindow,
      run: () => escape(),
    },
  ]);
  const close = () => {
    if (dirty && !saving) setGuard(true);
    else onClose();
  };
  // Escape (from the Dialog): back out of the discard prompt first, and never mid-save.
  const escape = () => {
    if (saving) return;
    if (guard) setGuard(false);
    else if (tool) setTool(null);
    else close();
  };
  // What the picture weighs now, as it is stored: nothing is encoded to find it out.
  const curSize = file ? file.size : item.size;
  const tooBig = curSize !== null && curSize > LARGE_BYTES;
  // The checked size of the edit, in bytes (base64 is four characters for three bytes).
  const checkedBytes = fresh && preview ? Math.round((preview.data.length * 3) / 4) : null;
  const changed = new Set<ToolId>(
    [
      crop && "crop",
      (width !== "" || height !== "") && "size",
      (canvasSize || fill.mode !== "none" || inset > 0 || outerR > 0 || innerR > 0) && "frame",
      !keep && "output",
    ].filter(Boolean) as ToolId[],
  );
  const cardOpen = tool !== null;

  const cropPx =
    crop && rot ? { w: Math.round(crop.w * rot.w), h: Math.round(crop.h * rot.h) } : null;
  // Without a canvas there is nothing to inset or round: removing the canvas clears those too.
  const setCanvasOrNone = (size: { w: number; h: number } | null) => {
    setCanvasSize(size);
    if (!size) {
      setInset(0);
      setOuterR(0);
      setInnerR(0);
    }
  };
  // Sets one side of the canvas (starting from the picture's size when there is none yet). With the
  // lock on, the other side follows the shape of the canvas, or of the picture.
  const setCanvasSide = (side: "w" | "h", v: number) => {
    const base = canvas ?? { w: nat?.w ?? 1000, h: nat?.h ?? 1000 };
    const n = Math.min(8000, Math.max(1, Math.round(v)));
    if (!lockAspect) {
      setCanvasSize({ ...base, [side]: n });
      return;
    }
    if (side === "w") {
      setCanvasSize({ w: n, h: Math.min(8000, Math.max(1, Math.round(n / lockedRatio))) });
    } else {
      setCanvasSize({ w: Math.min(8000, Math.max(1, Math.round(n * lockedRatio))), h: n });
    }
  };
  // Turning the lock on keeps the canvas's current shape.
  const setCanvasLock = (on: boolean) => {
    if (on) {
      const base = canvas ?? { w: nat?.w ?? 1000, h: nat?.h ?? 1000 };
      setLockedRatio(base.w / base.h);
    }
    setLockAspect(on);
  };
  const resetFrame = () => {
    setCanvasOrNone(null);
    setFill({ mode: "none" });
  };
  const cardFor = (id: ToolId): ReactNode => {
    if (id === "crop")
      return (
        <ToolCard
          title={toolLabel("crop")}
          onClose={() => setTool(null)}
          onReset={
            crop
              ? () => {
                  setCrop(null);
                  setRatio(null);
                }
              : undefined
          }
          resetLabel="Clear"
        >
          <section aria-label="Crop">
            <div className="ie-group">
              <span className="ie-glabel">Shape</span>
              <div className="ie-rows" role="group" aria-label="Crop shape">
                {SHAPES.map(([label, choice]) => {
                  const r = choice === "original" ? (rot ? rot.w / rot.h : null) : choice;
                  const on = ratio === r && (r !== null || crop !== null);
                  return (
                    <RowButton
                      key={label}
                      selected={on}
                      aria-label={label}
                      onPress={() => pickShape(choice)}
                    >
                      <span className="ie-shape-icon" aria-hidden="true">
                        <i style={shapeBox(r)} />
                      </span>
                      <span>{label}</span>
                      <span className="ie-end">{shapeHint(label, rot)}</span>
                    </RowButton>
                  );
                })}
              </div>
            </div>
            {cropPx && rot && (
              <p className="ie-result">
                <span className="md-muted">Keeps</span>{" "}
                <b>
                  {cropPx.w} × {cropPx.h}
                </b>{" "}
                <span className="md-muted">
                  of {rot.w} × {rot.h}
                </span>
              </p>
            )}
            {ratio === LINK_CARD && (
              <Notice kind="info">
                A link card is 1200 × 630. The crop sets the shape; Size sets the pixels.{" "}
                <Button variant="link" onPress={() => setWidth(1200)}>
                  Set width to 1200 px
                </Button>
              </Notice>
            )}
            {!cropping && (
              <p className="md-hint">Crop works on the Edited picture. Switch to it at the top.</p>
            )}
          </section>
        </ToolCard>
      );
    if (id === "size")
      return (
        <ToolCard
          title={toolLabel("size")}
          onClose={() => setTool(null)}
          onReset={
            width !== "" || height !== ""
              ? () => {
                  setWidth("");
                  setHeight("");
                }
              : undefined
          }
        >
          <section aria-label="Size">
            <div className="ie-group">
              <span className="ie-glabel">
                Scale <b>{pct}%</b>
              </span>
              <Slider
                label="Scale"
                min={5}
                max={100}
                step={1}
                value={pct}
                disabled={!baseW}
                onChange={setScale}
              />
              <div className="ie-chips" role="group" aria-label="Size presets">
                {[100, 75, 50, 25].map((p) => (
                  <Button key={p} size="small" aria-pressed={pct === p} onPress={() => setScale(p)}>
                    {p === 100 ? "Original" : `${p}%`}
                  </Button>
                ))}
              </div>
            </div>
            <div className="ie-group">
              <span className="ie-glabel">Width and height</span>
              {(["w", "h"] as const).map((side) => {
                const name = side === "w" ? "Width" : "Height";
                const max = side === "w" ? baseW : baseH;
                const current = side === "w" ? curW : curH;
                return (
                  <div key={side} className="ie-dimrow">
                    <span className="md-muted">{name}</span>
                    <Slider
                      label={`Output ${name.toLowerCase()}`}
                      min={1}
                      max={Math.max(1, max)}
                      step={1}
                      value={current}
                      disabled={!baseW}
                      onChange={(v) => setSizeSide(side, v)}
                    />
                    <span className="ie-num">
                      <TextField
                        label={`Output ${name.toLowerCase()}`}
                        hideLabel
                        type="number"
                        input={{ min: 1, max: max || undefined }}
                        value={baseW ? String(current) : ""}
                        onChange={(t) => {
                          // An empty field waits for a number rather than setting one.
                          if (t !== "") setSizeSide(side, Number(t));
                        }}
                      />
                    </span>
                    <span className="md-muted">px</span>
                  </div>
                );
              })}
              <Checkbox
                label="Lock aspect ratio"
                checked={lockSize}
                onChange={(on) => {
                  setLockSize(on);
                  // Locked, the height follows the width again.
                  if (on) setHeight("");
                }}
              />
              <div className="ie-chips" role="group" aria-label="Width presets">
                {[1600, 1200, 800]
                  .filter((w) => baseW && w < baseW)
                  .map((w) => (
                    <Button
                      key={w}
                      size="small"
                      aria-pressed={curW === w}
                      onPress={() => {
                        setWidth(w);
                        setHeight("");
                      }}
                    >
                      {w} px
                    </Button>
                  ))}
              </div>
            </div>
            {baseW > 0 && (
              <p className="ie-result">
                <span className="md-muted">
                  {baseW} × {baseH}
                </span>{" "}
                <span className="md-faint">→</span>{" "}
                <b>
                  {curW} × {curH}
                </b>
              </p>
            )}
          </section>
        </ToolCard>
      );
    if (id === "frame")
      return (
        <ToolCard
          title={toolLabel("frame")}
          onClose={() => setTool(null)}
          onReset={canvasSize || fill.mode !== "none" ? resetFrame : undefined}
        >
          <section aria-label="Frame">
            <div className="ie-group">
              <span className="ie-glabel">Canvas</span>
              {(["w", "h"] as const).map((side) => {
                const name = side === "w" ? "Width" : "Height";
                const current = canvas?.[side] ?? nat?.[side] ?? 1000;
                return (
                  <div key={side} className="ie-dimrow">
                    <span className="md-muted">{name}</span>
                    <Slider
                      label={`Canvas ${name.toLowerCase()}`}
                      min={1}
                      max={8000}
                      step={1}
                      value={current}
                      onChange={(v) => setCanvasSide(side, v)}
                    />
                    <span className="ie-num">
                      <TextField
                        label={`Canvas ${name.toLowerCase()}`}
                        hideLabel
                        type="number"
                        input={{ min: 1, max: 8000 }}
                        value={canvas ? String(canvas[side]) : ""}
                        placeholder={nat ? String(nat[side]) : ""}
                        onChange={(t) => {
                          // An empty field waits for a number rather than setting one.
                          if (t !== "") setCanvasSide(side, Number(t));
                        }}
                      />
                    </span>
                    <span className="md-muted">px</span>
                  </div>
                );
              })}
              <Checkbox label="Lock aspect ratio" checked={lockAspect} onChange={setCanvasLock} />
            </div>
            {/* Moving a spacing slider adds the canvas it needs, the size of the picture. */}
            <div className="ie-group">
              <span className="ie-glabel">Spacing</span>
              <div className="ie-grid2">
                <div className="ie-gcell">
                  <span className="ie-glabel">
                    Inset <b>{inset}%</b>
                  </span>
                  <Slider
                    label="Inset"
                    min={0}
                    max={40}
                    step={1}
                    value={inset}
                    onChange={setInset}
                  />
                </div>
                <div className="ie-gcell">
                  <span className="ie-glabel">
                    Outer radius <b>{outerR}%</b>
                  </span>
                  <Slider
                    label="Outer radius"
                    min={0}
                    max={50}
                    step={1}
                    value={outerR}
                    onChange={setOuterR}
                  />
                </div>
                <div className="ie-gcell">
                  <span className="ie-glabel">
                    Inner radius <b>{innerR}%</b>
                  </span>
                  <Slider
                    label="Inner radius"
                    min={0}
                    max={50}
                    step={1}
                    value={innerR}
                    onChange={setInnerR}
                  />
                </div>
              </div>
            </div>
          </section>
          <div className="ie-group ie-section">
            <BackgroundControl
              fill={fill}
              onChange={(next) => {
                // A first background needs room to show: with no inset yet, add a 10% one, so the
                // picture sits inside the canvas with the background round it. A value the person
                // already set is kept.
                if (fill.mode === "none" && next.mode !== "none" && inset === 0) setInset(10);
                setFill(next);
              }}
            />
          </div>
        </ToolCard>
      );
    // What the other tabs changed, one line each.
    const edits: [string, string][] = [];
    if (crop && cropPx) edits.push(["Crop", `${cropPx.w} × ${cropPx.h}`]);
    const turn = [rotate ? `${rotate}°` : null, flipH && "flipped", flipV && "flipped vertically"]
      .filter(Boolean)
      .join(", ");
    if (turn) edits.push(["Turn", turn]);
    if (width || height) edits.push(["Size", `${curW} × ${curH}`]);
    if (canvasSize) edits.push(["Canvas", `${canvasSize.w} × ${canvasSize.h}`]);
    if (fill.mode !== "none") edits.push(["Background", MODE_LABEL[fill.mode]]);
    if (inset) edits.push(["Inset", `${inset}%`]);
    if (outerR || innerR) edits.push(["Corners", `${outerR}% · ${innerR}%`]);
    return (
      <ToolCard
        title={toolLabel("output")}
        onClose={() => setTool(null)}
        onReset={!keep ? () => setKeep(true) : undefined}
      >
        <section aria-label="Your edits" className="ie-group">
          <span className="ie-glabel">Your edits</span>
          {edits.length ? (
            <dl className="ie-facts">
              {edits.flatMap(([k, v]) => [<dt key={k}>{k}</dt>, <dd key={`${k}-v`}>{v}</dd>])}
            </dl>
          ) : (
            <span className="md-muted">Nothing changed yet</span>
          )}
        </section>
        <section aria-label="Format">
          <div className="md-check">
            <Checkbox
              label="Keep the original format and quality"
              checked={keep}
              onChange={setKeep}
            />
          </div>
          <p className="md-hint">
            {keep
              ? `Kept as ${FORMATS.find(([f]) => f === sourceFormat)?.[1] ?? sourceFormat}, high quality`
              : "Choose a format and how much to compress."}
          </p>
          {!keep && (
            <>
              <Segmented<ImageFormat>
                compact
                label="Format"
                value={pick}
                onChange={setFormat}
                options={FORMATS.map(([f, label]) => ({ value: f, label }))}
              />
              {format !== "png" && !lossless && (
                <label className="ie-group">
                  <span className="ie-glabel">
                    Quality <b>{quality}</b>
                  </span>
                  <Slider
                    label="Quality"
                    min={10}
                    max={100}
                    step={1}
                    value={quality}
                    onChange={setQuality}
                  />
                </label>
              )}
              {(format === "webp" || format === "avif") && (
                <div className="md-check">
                  <Checkbox
                    label="Lossless (bigger, no quality loss)"
                    checked={lossless}
                    onChange={setLossless}
                  />
                </div>
              )}
            </>
          )}
          <div className="ie-group ie-filesize">
            <span className="ie-glabel">File size</span>
            {checkedBytes !== null && curSize !== null ? (
              <p className="ie-result">
                <b>{formatSize(checkedBytes)}</b>{" "}
                <span className="md-muted">
                  from {formatSize(curSize)},{" "}
                  {checkedBytes <= curSize
                    ? `${Math.round((1 - checkedBytes / curSize) * 100)}% smaller`
                    : `${Math.round((checkedBytes / curSize - 1) * 100)}% bigger`}
                </span>
              </p>
            ) : (
              <div className="ie-row">
                <Button size="small" disabled={busy} onPress={() => void runPreview()}>
                  Check size
                </Button>
                <span className="md-hint">
                  {preview
                    ? "Changed since the last check."
                    : "Not checked yet."}
                </span>
              </div>
            )}
          </div>
        </section>
      </ToolCard>
    );
  };

  const saveTitle = !online
    ? "You're offline. Saving comes back when you reconnect."
    : dirty
      ? "Save… (⌘S)"
      : "Nothing to save yet";

  return (
    <EditorShell inWindow={!!inWindow} name={name} onEscape={escape}>
      <div className="ie-top">
        <div className="ie-name">
          <b>{name}</b>
          <span>
            {file
              ? "The edited file goes into the upload"
              : "Saving makes a copy; the original stays"}
          </span>
        </div>
        <Segmented<Show>
          compact
          label="Show"
          value={mode}
          onChange={(m) => {
            setShow(m);
            if (m === "split" && !fresh) void runPreview();
          }}
          options={[
            { value: "edited", label: "Edited" },
            { value: "original", label: "Original" },
            {
              value: "split",
              label: "Split",
              disabled: !shapeSame,
              title: shapeSame
                ? "Compare the original and the edit"
                : "Split compares the same shape: use it when only the format or quality changes",
            },
          ]}
        />
        <span className="ie-readout" role="status" aria-live="polite">
          <span className={tooBig ? "ie-bad" : undefined}>
            {curSize !== null ? formatSize(curSize) : ""}
          </span>
          {nat && (
            <span className="ie-dims">
              {" "}
              · {nat.w} × {nat.h}
            </span>
          )}
          {dirty && (
            <>
              {" "}
              <span className="md-faint" aria-hidden="true">
                →
              </span>{" "}
              {fresh && preview ? (
                <b>
                  {checkedBytes !== null ? formatSize(checkedBytes) : ""} · {preview.width} ×{" "}
                  {preview.height}
                </b>
              ) : busy ? (
                <>
                  <Spinner label="Checking" /> Checking…
                </>
              ) : (
                <>
                  {outDims ? `${outDims.w} × ${outDims.h}` : ""}{" "}
                  <Button variant="link" onPress={() => void runPreview()}>
                    Check size
                  </Button>
                </>
              )}
            </>
          )}
        </span>
        <div className="ie-actions">
          <Button disabled={saving || !dirty} onPress={reset}>
            Reset
          </Button>
          <Button disabled={saving} onPress={close}>
            Cancel
          </Button>
          {file ? (
            <Button
              variant="primary"
              disabled={!!busy || !!error}
              title="The edited image replaces this file in the upload"
              onPress={use}
            >
              Use edited image
            </Button>
          ) : (
            <Button
              variant="primary"
              disabled={!dirty || !!busy || !!saving || !online || !!error}
              title={saveTitle}
              onPress={openSave}
            >
              Save…
            </Button>
          )}
        </div>
      </div>

      {(tooBig || (!online && !file) || error) && (
        <div className="ie-banners">
          {tooBig && curSize !== null && (
            <Notice kind="warn">
              <b>{formatSize(curSize)}.</b> Over {formatSize(LARGE_BYTES)} is slow to load on a
              page. Making it smaller resizes it to 1600 px wide and saves it as WebP at 80; you can
              change both after.{" "}
              <Button
                variant="link"
                onPress={() => {
                  if (baseW > 1600) setWidth(1600);
                  setHeight("");
                  setKeep(false);
                  setFormat("webp");
                  setLossless(false);
                  setQuality(80);
                  setTool("size");
                }}
              >
                Make it smaller
              </Button>{" "}
              <Button variant="link" onPress={() => setTool("size")}>
                Resize myself
              </Button>
            </Notice>
          )}
          {!online && !file && (
            <Notice kind="warn">
              <b>You're offline.</b> Saving to the library needs a connection, so Save is off until
              you reconnect. Keep editing; nothing here is lost.
            </Notice>
          )}
          {error && <Notice kind="error">{error}</Notice>}
        </div>
      )}

      <div className={`ie-picture${cardOpen ? " has-card" : ""}`}>
        <div className="ie-fit">
          <Stage
            boxRef={box as React.RefObject<HTMLElement>}
            src={src}
            mode={mode}
            cropping={cropping}
            preview={mode === "split" && fresh ? preview : null}
            live={live && srcImg && geo ? { img: srcImg, edit: liveEdit, geo } : null}
            rot={
              live && geo
                ? geo.out
                : mode === "split" && fresh && preview
                  ? { w: preview.width, h: preview.height }
                  : rot
            }
            rotate={rotate}
            flipH={flipH}
            flipV={flipV}
            crop={cropping ? crop : null}
            ratio={ratio}
            onCrop={setCrop}
            busy={busy && !live}
          />
        </div>
        {tool && <div className="ie-card-slot">{cardFor(tool)}</div>}
        <div className="ie-float">
          <EditorToolbar
            value={tool}
            onChange={setTool}
            changed={changed}
            flipH={flipH}
            flipV={flipV}
            onRotate={turn}
            onFlipH={() => setFlipH(!flipH)}
            onFlipV={() => setFlipV(!flipV)}
          />
        </div>
      </div>

      <Dialog
        open={sheet}
        title="Save the edited image"
        onOpenChange={(o) => !o && !saving && setSheet(false)}
        actions={
          <>
            <Button disabled={saving} onPress={() => setSheet(false)}>
              Cancel
            </Button>
            <Button variant="primary" disabled={!!saving} onPress={() => void save(update)}>
              <Busy busy={!!saving} busyLabel="Saving…" label={saveError ? "Try again" : "Save"} />
            </Button>
          </>
        }
      >
        <div className="ie-sheet">
          <dl className="ie-facts">
            <dt>Name</dt>
            <dd className="md-mono ie-fact-name">{`${name.replace(/\.[^.]*$/, "")}-edited${EXT[format]}`}</dd>
            <dt>Where</dt>
            <dd>
              {target
                ? "Next to the original, in the same storage"
                : "Next to the original, committed to the publish branch like an upload"}
            </dd>
            <dt>Result</dt>
            <dd>
              {outDims ? `${outDims.w} × ${outDims.h}` : `${nat?.w ?? ""} × ${nat?.h ?? ""}`} ·{" "}
              {FORMATS.find(([f]) => f === format)?.[1]}
              {ops.quality ? `, quality ${ops.quality}` : ""}
              {checkedBytes !== null ? ` · ${formatSize(checkedBytes)}` : ""}
            </dd>
          </dl>
          {!target && users > 0 && (
            <RadioGroup<"copy" | "update">
              label="How to save"
              value={update ? "update" : "copy"}
              onChange={(v) => setUpdate(v === "update")}
              options={[
                {
                  value: "copy",
                  label: "Save a copy only",
                  description: "Entries keep using the original.",
                },
                {
                  value: "update" as const,
                  label: `Save a copy and update ${users} ${users === 1 ? "entry" : "entries"} that ${users === 1 ? "uses" : "use"} it`,
                  description:
                    "Each entry gets a draft pointing at the copy. Nothing is published, and the original is kept.",
                },
              ]}
            />
          )}
          {saveError && <Notice kind="error">{saveError}</Notice>}
        </div>
      </Dialog>
      <Dialog
        open={guard}
        alert
        title="Discard this edit?"
        description={`You've changed this image. If you close now, the edit is lost. ${
          file
            ? "The file you chose isn't affected either way."
            : "The original isn't affected either way."
        }`}
        onOpenChange={(o) => !o && setGuard(false)}
        actions={
          <>
            <Button onPress={() => setGuard(false)}>Keep editing</Button>
            <Button variant="danger" onPress={onClose}>
              Discard
            </Button>
          </>
        }
      />
    </EditorShell>
  );
}

/**
 * The editor's frame. In a dialog it is the full-size dialog; in the editor window it is the whole
 * window, with no scrim or panel, and Escape comes from the window's command instead.
 */
function EditorShell({
  inWindow,
  name,
  onEscape,
  children,
}: {
  inWindow: boolean;
  name: string;
  onEscape(): void;
  children: ReactNode;
}) {
  if (inWindow) return <div className="ie-window">{children}</div>;
  return (
    <Dialog
      open
      size="full"
      titleHidden
      title={`Edit ${name}`}
      onOpenChange={(o) => !o && onEscape()}
    >
      <div className="ie-window ie-in-dialog">{children}</div>
    </Dialog>
  );
}

/**
 * The picture, turned and flipped as asked, with the crop box over it; or the live edit, the
 * original, or the before and after compare.
 */
function Stage({
  mode,
  cropping,
  boxRef,
  src,
  preview,
  live,
  rot,
  rotate,
  flipH,
  flipV,
  crop,
  ratio,
  onCrop,
  busy,
}: {
  mode: Show;
  cropping: boolean;
  live: { img: HTMLImageElement; edit: LiveEdit; geo: Geometry } | null;
  boxRef: React.RefObject<HTMLElement>;
  src: string | null | undefined;
  preview: ImagePreview | null;
  rot: { w: number; h: number } | null;
  rotate: number;
  flipH: boolean;
  flipV: boolean;
  crop: CropFrac | null;
  /** The crop shape in pixels (width over height), or null for free. */
  ratio: number | null;
  onCrop(c: CropFrac | null): void;
  busy: boolean;
}) {
  const area = useRef<HTMLDivElement>(null);
  const [split, setSplit] = useState(50);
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

  // Drawing a new box: a press on the picture with no box yet, dragged out to a corner.
  const drawing = useRef<{ ox: number; oy: number } | null>(null);
  const point = (e: React.PointerEvent): { x: number; y: number } | null => {
    const r = (boxRef.current as HTMLElement | null)?.getBoundingClientRect();
    if (!r || !r.width || !r.height) return null;
    return { x: (e.clientX - r.left) / r.width, y: (e.clientY - r.top) / r.height };
  };
  const onDown = (e: React.PointerEvent) => {
    if (!cropping || crop || !rot) return;
    const p = point(e);
    if (!p) return;
    e.preventDefault();
    (e.currentTarget as HTMLElement).setPointerCapture?.(e.pointerId);
    drawing.current = { ox: p.x, oy: p.y };
  };
  const onMove = (e: React.PointerEvent) => {
    const d = drawing.current;
    const p = d && point(e);
    if (!d || !p || !rot) return;
    onCrop(cropBetween(d.ox, d.oy, p.x, p.y, rot, ratio));
  };
  const onUp = () => {
    drawing.current = null;
  };

  const sideways = rotate === 90 || rotate === 270;
  return (
    <div className="md-stage-area" ref={area}>
      <span
        ref={boxRef}
        className="md-stage"
        style={{ width: fit.w, height: fit.h }}
        onPointerDown={onDown}
        onPointerMove={onMove}
        onPointerUp={onUp}
        onPointerLeave={onUp}
      >
        {live ? (
          <LiveCanvas img={live.img} edit={live.edit} geo={live.geo} width={fit.w} height={fit.h} />
        ) : preview ? (
          <>
            <img
              className="md-stage-img"
              src={`data:${preview.mime};base64,${preview.data}`}
              alt="The edited picture"
              style={{ width: "100%", height: "100%", objectFit: "contain" }}
            />
            {src && (
              <img
                className="md-stage-img md-cmp-a"
                src={src}
                alt="The original picture"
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
            {src && (
              <>
                <span className="md-cmp-lab" style={{ left: 8 }}>
                  Original
                </span>
                <span className="md-cmp-lab" style={{ right: 8 }}>
                  Edited
                </span>
                <ComparisonHandle
                  label="Compare the original and the edited image"
                  value={split}
                  onChange={setSplit}
                />
              </>
            )}
          </>
        ) : src ? (
          mode === "original" ? (
            <img
              className="md-stage-img"
              src={src}
              alt="The original picture"
              style={{
                position: "absolute",
                inset: 0,
                width: "100%",
                height: "100%",
                objectFit: "contain",
              }}
            />
          ) : (
            <>
              <img
                className="md-stage-img"
                src={src}
                alt="The picture"
                style={{
                  position: "absolute",
                  left: "50%",
                  top: "50%",
                  width: sideways ? fit.h : fit.w,
                  height: sideways ? fit.w : fit.h,
                  transform: `translate(-50%, -50%) scale(${flipH ? -1 : 1}, ${flipV ? -1 : 1}) rotate(${rotate}deg)`,
                }}
              />
              {crop && rot && (
                <CropBox value={crop} picture={rot} ratio={ratio} onChange={onCrop} />
              )}
            </>
          )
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
