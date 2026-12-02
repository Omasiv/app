import {
  Button,
  Checkbox,
  ComparisonHandle,
  Dialog,
  IconButton,
  Notice,
  RadioGroup,
  Segmented,
  Slider,
  TextField,
} from "@omasiv/components";
import { useEffect, useLayoutEffect, useMemo, useRef, useState } from "react";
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
import { CANVASES, fillOps, type Fill } from "./fills";
import { Busy, Spinner } from "../loading";
import { LiveCanvas, geometry, type Geometry, type LiveEdit } from "./LiveCanvas";
import { EditorToolbar, ToolCard, toolLabel, type ToolId } from "./editor";
import { useCommands } from "@omasiv/commands";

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
    im.onload = () => {
      setNat({ w: im.naturalWidth, h: im.naturalHeight });
      setSrcImg(im);
    };
    im.src = src;
  }, [src]);

  const rot = nat ? rotated(nat.w, nat.h, rotate) : null;
  // The size after cropping, shown as the width box's placeholder.
  const afterCrop = rot && {
    w: Math.round(rot.w * (crop?.w ?? 1)),
    h: Math.round(rot.h * (crop?.h ?? 1)),
  };
  const canvas = canvasSize;
  // The size step: what the picture is before resizing (after any crop), and the size it ends at.
  const baseW = afterCrop?.w ?? 0;
  const baseH = afterCrop?.h ?? 0;
  const curW = width ? Math.min(Number(width), baseW) : baseW;
  const curH = baseW ? Math.max(1, Math.round((baseH * curW) / baseW)) : 0;
  const pct = baseW ? Math.max(5, Math.min(100, Math.round((curW / baseW) * 100))) : 100;
  const sizeNote = baseW ? `${baseW} × ${baseH}${curW < baseW ? ` → ${curW} × ${curH}` : ""}` : "";
  const setScale = (p: number) =>
    setWidth(p >= 100 ? "" : Math.max(1, Math.round((baseW * p) / 100)));
  // What is on screen is drawn here, in the page; the core only makes the saved file.
  const liveEdit: LiveEdit = { rotate, flipH, flipV, crop, width, canvas, fill };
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
      canvasW: canvas?.w,
      canvasH: canvas?.h,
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
      canvas?.w,
      canvas?.h,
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
  const previewNow = () => preview;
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
    setKeep(true);
  };

  const dirty =
    rotate !== 0 ||
    flipH ||
    flipV ||
    !!crop ||
    width !== "" ||
    !!canvasSize ||
    fill.mode !== "none" ||
    !keep;
  useEffect(() => onDirtyChange?.(dirty), [dirty, onDirtyChange]);
  const [guard, setGuard] = useState(false);
  const [show, setShow] = useState<"edited" | "original" | "split">("edited");
  // Side by side only makes sense when the edit keeps the picture's shape (compression, format).
  const sameShape =
    fresh &&
    !!nat &&
    preview.width === nat.w &&
    preview.height === nat.h &&
    rotate === 0 &&
    !flipH &&
    !flipV &&
    !crop;
  const mode = show === "split" && !sameShape ? "edited" : show;
  // The edited picture is drawn live; the core's file is only shown for the compression compare.
  const live = view === "result" && mode === "edited";
  const [sheet, setSheet] = useState(false);
  const [update, setUpdate] = useState(false);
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
        setUpdate(false);
        setSheet(true);
      },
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

  return (
    <Dialog
      open
      size="full"
      titleHidden
      title={`Edit ${name}`}
      onOpenChange={(o) => !o && escape()}
    >
      <div className="md-ed">
        <div className="md-ed-head">
          <Segmented
            compact
            label="Show"
            value={mode}
            onChange={(m) => {
              setShow(m);
              setView("result");
            }}
            options={[
              { value: "edited" as const, label: "Edited" },
              { value: "original" as const, label: "Original" },
            ]}
          />
          <span className="md-ed-title">
            <b>Edit {name}</b>
          </span>
          <span className="md-sizes md-sizes-head" role="status">
            {curSize !== null && (
              <b className={tooBig ? "bad" : undefined}>{formatSize(curSize)}</b>
            )}
            {nat ? ` · ${nat.w}×${nat.h}` : ""}
          </span>
          <IconButton label="Close" disabled={saving} onPress={close}>
            ✕
          </IconButton>
        </div>
        <div className="md-ed-body">
          <div className="md-stagewrap">
            <Stage
              boxRef={box as React.RefObject<HTMLElement>}
              src={src}
              preview={view === "result" && mode === "split" && fresh ? preview : null}
              live={live && srcImg && geo ? { img: srcImg, edit: liveEdit, geo } : null}
              compare={mode === "split"}
              rot={
                live && geo
                  ? geo.out
                  : view === "result" && preview && mode === "split"
                    ? { w: preview.width, h: preview.height }
                    : rot
              }
              rotate={rotate}
              flipH={flipH}
              flipV={flipV}
              crop={view === "edit" ? crop : null}
              ratio={ratio}
              onCrop={setCrop}
              busy={busy && !live}
            />
            <div className="md-stage-pill" role="toolbar" aria-label="Rotate and flip">
              <Button aria-label="Rotate left" onPress={() => turn(-90)}>
                ⟲ Left
              </Button>
              <Button aria-label="Rotate right" onPress={() => turn(90)}>
                ⟳ Right
              </Button>
              <Button
                aria-label="Flip horizontally"
                aria-pressed={flipH}
                onPress={() => setFlipH(!flipH)}
              >
                ⇋ Flip
              </Button>
              <Button
                aria-label="Flip vertically"
                aria-pressed={flipV}
                onPress={() => setFlipV(!flipV)}
              >
                ⇅ Flip
              </Button>
            </div>
            <div className="ie-float">
              <EditorToolbar value={tool} onChange={setTool} />
              {tool === "crop" && (
                <ToolCard title={toolLabel("crop")} onClose={() => setTool(null)}>
                  <section aria-label="Crop">
                    <h4>
                      {crop && (
                        <Button
                          variant="link"
                          onPress={() => {
                            setCrop(null);
                            setRatio(null);
                          }}
                        >
                          Clear
                        </Button>
                      )}
                    </h4>
                    <div className="md-folders" role="group" aria-label="Crop shape">
                      {RATIOS.map(([label, r]) => (
                        <Button
                          key={label}
                          aria-pressed={ratio === r && (r !== null || crop !== null)}
                          onPress={() => pickRatio(r)}
                        >
                          {label}
                        </Button>
                      ))}
                    </div>
                    <div className="md-cropbtn">
                      <Button
                        size="small"
                        aria-pressed={view === "edit"}
                        onPress={() => {
                          if (view === "edit") setView("result");
                          else {
                            setView("edit");
                            if (!crop && rot) setCrop({ x: 0.1, y: 0.1, w: 0.8, h: 0.8 });
                          }
                        }}
                      >
                        {view === "edit" ? "Done cropping" : "Crop on the picture"}
                      </Button>
                    </div>
                    <p className="md-hint">
                      {view === "edit"
                        ? "Drag the box on the picture to move it, and its corner to resize."
                        : "Switch to Original or Compare (when available) at the top."}
                    </p>
                  </section>
                </ToolCard>
              )}
              {tool === "size" && (
                <ToolCard title={toolLabel("size")} onClose={() => setTool(null)}>
                  <section aria-label="Size">
                    <h4>
                      Size <span className="md-muted">{sizeNote}</span>
                    </h4>
                    <label className="md-slide">
                      Scale <b>{pct}%</b>
                      <Slider
                        label="Scale"
                        min={5}
                        max={100}
                        step={1}
                        value={pct}
                        disabled={!baseW}
                        onChange={setScale}
                      />
                    </label>
                    <div className="md-folders" role="group" aria-label="Size presets">
                      {[100, 75, 50, 25].map((p) => (
                        <Button key={p} aria-pressed={pct === p} onPress={() => setScale(p)}>
                          {p === 100 ? "Original" : `${p}%`}
                        </Button>
                      ))}
                    </div>
                    <div className="md-folders" role="group" aria-label="Width presets">
                      {[2400, 1600, 1200, 800]
                        .filter((w) => baseW && w < baseW)
                        .map((w) => (
                          <Button key={w} aria-pressed={curW === w} onPress={() => setWidth(w)}>
                            {w} px
                          </Button>
                        ))}
                    </div>
                    <div className="md-angle">
                      <span className="md-num">
                        <TextField
                          label="Width"
                          hideLabel
                          type="number"
                          input={{ min: 1, max: baseW || undefined }}
                          value={baseW ? String(curW) : ""}
                          onChange={(t) => {
                            const v = Number(t);
                            setWidth(!v || v >= baseW ? "" : Math.max(1, v));
                          }}
                        />
                      </span>
                      <span className="md-muted">×</span>
                      <span className="md-num">
                        <TextField
                          label="Height"
                          hideLabel
                          type="number"
                          input={{ min: 1, max: baseH || undefined }}
                          value={baseW ? String(curH) : ""}
                          onChange={(t) => {
                            const v = Number(t);
                            setWidth(
                              !v || v >= baseH ? "" : Math.max(1, Math.round((v * baseW) / baseH)),
                            );
                          }}
                        />
                      </span>
                      <span className="md-muted">px</span>
                    </div>
                    <p className="md-hint">Keeps the shape. Never made larger than the picture.</p>
                  </section>
                </ToolCard>
              )}
              {tool === "frame" && (
                <ToolCard title={toolLabel("frame")} onClose={() => setTool(null)}>
                  <section aria-label="Canvas">
                    <h4>
                      Canvas{" "}
                      <span className="md-muted">
                        {canvas ? `${canvas.w} × ${canvas.h}` : "original size"}
                      </span>
                    </h4>
                    <Segmented
                      compact
                      label="Canvas presets"
                      value={
                        CANVASES.find((c) =>
                          c.size
                            ? canvas?.w === c.size.w && canvas?.h === c.size.h
                            : canvas === null,
                        )?.name ?? ""
                      }
                      onChange={(name) => {
                        const c = CANVASES.find((x) => x.name === name);
                        if (c) setCanvasSize(c.size);
                      }}
                      options={CANVASES.map((c) => ({
                        value: c.name,
                        label: c.name,
                        suffix: c.hint,
                      }))}
                    />
                    <div className="md-angle">
                      <span className="md-num">
                        <TextField
                          label="Canvas width"
                          hideLabel
                          type="number"
                          input={{ min: 1, max: 8000 }}
                          value={canvas ? String(canvas.w) : ""}
                          placeholder={nat ? String(nat.w) : ""}
                          onChange={(t) =>
                            setCanvasSize(
                              t || canvas
                                ? {
                                    w: Math.min(8000, Number(t) || 1),
                                    h: canvas?.h ?? nat?.h ?? 1000,
                                  }
                                : null,
                            )
                          }
                        />
                      </span>
                      <span className="md-muted">×</span>
                      <span className="md-num">
                        <TextField
                          label="Canvas height"
                          hideLabel
                          type="number"
                          input={{ min: 1, max: 8000 }}
                          value={canvas ? String(canvas.h) : ""}
                          placeholder={nat ? String(nat.h) : ""}
                          onChange={(t) =>
                            setCanvasSize(
                              t || canvas
                                ? {
                                    w: canvas?.w ?? nat?.w ?? 1000,
                                    h: Math.min(8000, Number(t) || 1),
                                  }
                                : null,
                            )
                          }
                        />
                      </span>
                      <span className="md-muted">px, up to 8000</span>
                    </div>
                    <p className="md-hint">
                      Centres the image on a canvas this size. Never scaled up; typing a size
                      switches to custom.
                    </p>
                  </section>
                </ToolCard>
              )}
              {tool === "background" && (
                <ToolCard title={toolLabel("background")} onClose={() => setTool(null)}>
                  <BackgroundControl
                    fill={fill}
                    onChange={(next) => {
                      // A first background needs room to show: add a canvas the size of the picture
                      // and shrink the picture to 80% inside it. An existing canvas is kept, and so
                      // is a width the person already set.
                      if (fill.mode === "none" && next.mode !== "none" && !canvasSize && baseW) {
                        setCanvasSize({ w: baseW, h: baseH });
                        if (!width) setWidth(Math.max(1, Math.round(baseW * 0.8)));
                      }
                      setFill(next);
                    }}
                  />
                </ToolCard>
              )}
              {tool === "output" && (
                <ToolCard title={toolLabel("output")} onClose={() => setTool(null)}>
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
                        ? `Saved as ${FORMATS.find(([f]) => f === sourceFormat)?.[1] ?? sourceFormat} at high quality (92), so only your edits change it. The file can still end up larger than a heavily compressed original. Turn this off to convert or compress.`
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
                          <label className="md-slide">
                            Quality <b>{quality}</b>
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
                  </section>
                </ToolCard>
              )}
            </div>
          </div>
        </div>
        {error && <Notice kind="error">{error}</Notice>}
        {!error && tooBig && curSize !== null && (
          <Notice kind="warn">
            <b>{formatSize(curSize)}.</b> This is over {formatSize(LARGE_BYTES)}, which is slow to
            load. Make it smaller by resizing it.{" "}
            <Button variant="link" onPress={() => setTool("size")}>
              Go to Size
            </Button>
          </Notice>
        )}
        <div className="md-ed-foot">
          <span className="md-foot-note">
            {file
              ? "The edited image is what gets uploaded."
              : "The original stays. Saving makes a copy."}
          </span>
          <span style={{ flex: 1 }} />
          <Button disabled={saving} onPress={reset}>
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
              disabled={!!busy || !!saving || !online || !!error}
              title={
                online
                  ? "The original is kept"
                  : "You're offline. This comes back when you reconnect."
              }
              onPress={() => {
                setUpdate(false);
                setSheet(true);
              }}
            >
              Save…
            </Button>
          )}
        </div>
        <Dialog
          open={sheet}
          title="Save the edited image"
          description={
            <>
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
              {target ? " in the same storage" : ", committed to the publish branch like an upload"}
              . The name is chosen for you; a number is added if it's taken.
            </>
          }
          onOpenChange={(o) => !o && !saving && setSheet(false)}
          actions={
            <>
              <Button disabled={saving} onPress={() => setSheet(false)}>
                Cancel
              </Button>
              <Button variant="primary" disabled={!!saving} onPress={() => void save(update)}>
                <Busy busy={!!saving} busyLabel="Saving…" label="Save" />
              </Button>
            </>
          }
        >
          <RadioGroup<"copy" | "update">
            label="How to save"
            value={update && !target && users > 0 ? "update" : "copy"}
            onChange={(v) => setUpdate(v === "update")}
            options={[
              {
                value: "copy",
                label: "Save a copy only",
                description: "Entries keep using the original.",
              },
              ...(!target && users > 0
                ? [
                    {
                      value: "update" as const,
                      label: `Save a copy and update ${users} ${users === 1 ? "entry" : "entries"} that ${users === 1 ? "uses" : "use"} it`,
                      description:
                        "Each entry gets a draft pointing at the copy. Nothing is published, and the original is kept.",
                    },
                  ]
                : []),
            ]}
          />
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
      </div>
    </Dialog>
  );
}

/** The picture, turned and flipped as asked, with a crop box over it; or the result the core made. */
function Stage({
  compare,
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
  live: { img: HTMLImageElement; edit: LiveEdit; geo: Geometry } | null;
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
        {live ? (
          <LiveCanvas img={live.img} edit={live.edit} geo={live.geo} width={fit.w} height={fit.h} />
        ) : preview ? (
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
                <ComparisonHandle
                  label="Compare the original and the edited image"
                  value={split}
                  onChange={setSplit}
                />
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
              <div className="md-crop-start">
                <Button onPress={startCrop}>Crop</Button>
              </div>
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
