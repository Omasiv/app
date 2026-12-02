import { useRef, type KeyboardEvent, type PointerEvent } from "react";

/** A rectangle as fractions (0 to 1) of the picture it sits on. */
export interface CropFrac {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** The picture's size in pixels: the box's size label, and the arrow-key step, come from it. */
export interface CropPixels {
  w: number;
  h: number;
}

/** A corner of the box: the top or bottom edge, then the left or right. */
export type CropCorner = "tl" | "tr" | "bl" | "br";

/** The smallest a crop box can be, as a fraction of the picture. */
export const CROP_MIN = 0.02;

const clamp = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v));

/**
 * The box spanned by a drag from one point to another, both fractions of the picture. A `ratio`
 * (width over height, in pixels) keeps the shape by growing the height from the width.
 */
export function cropBetween(
  ax: number,
  ay: number,
  px: number,
  py: number,
  picture: CropPixels,
  ratio: number | null,
): CropFrac {
  const x = Math.min(ax, px),
    y = Math.min(ay, py);
  let w = clamp(Math.abs(px - ax), 0, 1 - x),
    h = clamp(Math.abs(py - ay), 0, 1 - y);
  if (ratio) {
    h = (w * picture.w) / (ratio * picture.h);
    if (y + h > 1) {
      h = 1 - y;
      w = (h * ratio * picture.h) / picture.w;
    }
  }
  return { x, y, w, h };
}

/**
 * The box after one of its corners is dragged by (dx, dy), the opposite corner staying put. A
 * `ratio` keeps the shape: the width leads and the height follows, within the picture.
 */
export function cropResize(
  start: CropFrac,
  corner: CropCorner,
  dx: number,
  dy: number,
  picture: CropPixels,
  ratio: number | null,
): CropFrac {
  let x0 = start.x,
    y0 = start.y,
    x1 = start.x + start.w,
    y1 = start.y + start.h;
  if (corner[1] === "l") x0 = clamp(x0 + dx, 0, x1 - CROP_MIN);
  else x1 = clamp(x1 + dx, x0 + CROP_MIN, 1);
  if (corner[0] === "t") y0 = clamp(y0 + dy, 0, y1 - CROP_MIN);
  else y1 = clamp(y1 + dy, y0 + CROP_MIN, 1);
  let w = x1 - x0,
    h = y1 - y0;
  if (ratio) {
    const room = corner[0] === "t" ? y1 : 1 - y0;
    h = Math.min((w * picture.w) / (ratio * picture.h), room);
    w = (h * ratio * picture.h) / picture.w;
  }
  if (corner[1] === "l") x0 = x1 - w;
  else x1 = x0 + w;
  if (corner[0] === "t") y0 = y1 - h;
  else y1 = y0 + h;
  return { x: x0, y: y0, w, h };
}

export interface CropBoxProps {
  /** The box, over the picture it is placed in (its parent is the picture, sized to it). */
  value: CropFrac;
  /** The picture's size in pixels. */
  picture: CropPixels;
  /** The shape to keep (width over height, in pixels), or null for free. */
  ratio?: number | null;
  onChange(next: CropFrac): void;
}

/**
 * A crop box over a picture: four corner handles, shading outside it, thirds, and a size label.
 * Drag inside it to move it and a corner to resize it. Focused, the arrow keys move it by one pixel
 * of the picture (Shift: ten), and Option with an arrow key resizes it from the bottom-right.
 */
export function CropBox({ value, picture, ratio = null, onChange }: CropBoxProps) {
  const drag = useRef<{
    mode: "move" | CropCorner;
    ox: number;
    oy: number;
    start: CropFrac;
  } | null>(null);
  const root = useRef<HTMLSpanElement>(null);
  // Fractions of the picture, which is the box's parent (a corner's own parent is the box).
  const at = (e: PointerEvent<HTMLElement>) => {
    const r = root.current?.parentElement?.getBoundingClientRect();
    if (!r || !r.width || !r.height) return null;
    return { x: (e.clientX - r.left) / r.width, y: (e.clientY - r.top) / r.height };
  };
  const begin = (mode: "move" | CropCorner) => (e: PointerEvent<HTMLElement>) => {
    const p = at(e);
    if (!p) return;
    e.preventDefault();
    e.stopPropagation();
    e.currentTarget.setPointerCapture?.(e.pointerId);
    drag.current = { mode, ox: p.x, oy: p.y, start: value };
  };
  const move = (e: PointerEvent<HTMLElement>) => {
    const d = drag.current;
    const p = d && at(e);
    if (!d || !p) return;
    const dx = p.x - d.ox,
      dy = p.y - d.oy;
    const s = d.start;
    if (d.mode === "move") {
      onChange({ ...s, x: clamp(s.x + dx, 0, 1 - s.w), y: clamp(s.y + dy, 0, 1 - s.h) });
    } else {
      onChange(cropResize(s, d.mode, dx, dy, picture, ratio));
    }
  };
  const end = () => {
    drag.current = null;
  };
  const onKey = (e: KeyboardEvent<HTMLElement>) => {
    const dir = (
      { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] } as Record<
        string,
        [number, number]
      >
    )[e.key];
    if (!dir) return;
    e.preventDefault();
    const step = e.shiftKey ? 10 : 1;
    const dx = (dir[0] * step) / picture.w,
      dy = (dir[1] * step) / picture.h;
    if (e.altKey) onChange(cropResize(value, "br", dx, dy, picture, ratio));
    else
      onChange({
        ...value,
        x: clamp(value.x + dx, 0, 1 - value.w),
        y: clamp(value.y + dy, 0, 1 - value.h),
      });
  };

  const px = { w: Math.round(value.w * picture.w), h: Math.round(value.h * picture.h) };
  return (
    <span
      ref={root}
      className="ctl-cropbox"
      role="group"
      tabIndex={0}
      aria-label={`Crop box, ${px.w} by ${px.h} pixels. Arrow keys move it; Option with arrow keys resizes it.`}
      style={{
        left: `${value.x * 100}%`,
        top: `${value.y * 100}%`,
        width: `${value.w * 100}%`,
        height: `${value.h * 100}%`,
      }}
      onPointerDown={begin("move")}
      onPointerMove={move}
      onPointerUp={end}
      onPointerCancel={end}
      onKeyDown={onKey}
    >
      <span
        className="ctl-cropbox-third ctl-cropbox-third-v"
        aria-hidden="true"
        style={{ left: "33.33%" }}
      />
      <span
        className="ctl-cropbox-third ctl-cropbox-third-v"
        aria-hidden="true"
        style={{ left: "66.66%" }}
      />
      <span
        className="ctl-cropbox-third ctl-cropbox-third-h"
        aria-hidden="true"
        style={{ top: "33.33%" }}
      />
      <span
        className="ctl-cropbox-third ctl-cropbox-third-h"
        aria-hidden="true"
        style={{ top: "66.66%" }}
      />
      {(["tl", "tr", "bl", "br"] as CropCorner[]).map((c) => (
        <span
          key={c}
          className={`ctl-cropbox-corner ctl-cropbox-corner-${c}`}
          aria-hidden="true"
          onPointerDown={begin(c)}
        />
      ))}
      <span className="ctl-cropbox-size" aria-hidden="true">
        {px.w} × {px.h}
      </span>
    </span>
  );
}
