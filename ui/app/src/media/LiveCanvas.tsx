import { useEffect, useRef } from "react";
import { fillCss, type Fill } from "./fills";

/** What the picture is turned into, in the same order the core applies it. */
export interface LiveEdit {
  rotate: 0 | 90 | 180 | 270;
  flipH: boolean;
  flipV: boolean;
  crop: { x: number; y: number; w: number; h: number } | null;
  width: number | "";
  canvas: { w: number; h: number } | null;
  fill: Fill;
}

export interface Geometry {
  /** The size of the result. */
  out: { w: number; h: number };
  /** The picture's size inside it, once cropped and resized. */
  box: { w: number; h: number };
  /** The turned picture, and the cropped part of it, in the source's own pixels. */
  rot: { w: number; h: number };
  cut: { x: number; y: number; w: number; h: number };
}

/** The size of every step, so the screen and the core agree: crop, then width (never up), then canvas (never up). */
export function geometry(nat: { w: number; h: number }, e: LiveEdit): Geometry {
  const rot = e.rotate === 90 || e.rotate === 270 ? { w: nat.h, h: nat.w } : { ...nat };
  const cut = e.crop
    ? {
        x: Math.round(e.crop.x * rot.w),
        y: Math.round(e.crop.y * rot.h),
        w: Math.max(1, Math.round(e.crop.w * rot.w)),
        h: Math.max(1, Math.round(e.crop.h * rot.h)),
      }
    : { x: 0, y: 0, w: rot.w, h: rot.h };
  let box = { w: cut.w, h: cut.h };
  if (e.width && e.width < box.w) {
    box = { w: e.width, h: Math.max(1, Math.round((box.h * e.width) / box.w)) };
  }
  if (!e.canvas) return { out: box, box, rot, cut };
  if (box.w > e.canvas.w || box.h > e.canvas.h) {
    const k = Math.min(e.canvas.w / box.w, e.canvas.h / box.h);
    box = { w: Math.max(1, Math.floor(box.w * k)), h: Math.max(1, Math.floor(box.h * k)) };
  }
  return { out: { ...e.canvas }, box, rot, cut };
}

/** Draws the edited picture straight into a canvas, so a change shows at once. The core is only
 *  asked for the saved file and its size. */
export function LiveCanvas({
  img,
  edit,
  geo,
  width,
  height,
}: {
  img: HTMLImageElement;
  edit: LiveEdit;
  geo: Geometry;
  width: number;
  height: number;
}) {
  const ref = useRef<HTMLCanvasElement>(null);
  useEffect(() => {
    const cv = ref.current;
    if (!cv || !width || !height) return;
    const id = requestAnimationFrame(() => {
      const dpr = window.devicePixelRatio || 1;
      cv.width = Math.round(width * dpr);
      cv.height = Math.round(height * dpr);
      const ctx = cv.getContext("2d");
      if (!ctx) return;
      ctx.imageSmoothingQuality = "high";
      const k = cv.width / geo.out.w; // result pixels to canvas pixels
      const bw = geo.box.w * k;
      const bh = geo.box.h * k;
      const cx = cv.width / 2;
      const cy = cv.height / 2;
      ctx.save();
      ctx.beginPath();
      ctx.rect(cx - bw / 2, cy - bh / 2, bw, bh);
      ctx.clip();
      ctx.translate(cx, cy);
      ctx.scale(bw / geo.cut.w, bh / geo.cut.h);
      ctx.translate(-geo.cut.w / 2, -geo.cut.h / 2);
      ctx.translate(-geo.cut.x, -geo.cut.y);
      // The turned picture's centre; turn first, then flip, as the core does.
      ctx.translate(geo.rot.w / 2, geo.rot.h / 2);
      ctx.scale(edit.flipH ? -1 : 1, edit.flipV ? -1 : 1);
      ctx.rotate((edit.rotate * Math.PI) / 180);
      ctx.drawImage(img, -img.naturalWidth / 2, -img.naturalHeight / 2);
      ctx.restore();
    });
    return () => cancelAnimationFrame(id);
  }, [img, edit.rotate, edit.flipH, edit.flipV, geo, width, height]);
  return (
    <canvas
      ref={ref}
      role="img"
      aria-label="The edited image"
      style={{ width, height, display: "block", background: fillCss(edit.fill) }}
    />
  );
}
