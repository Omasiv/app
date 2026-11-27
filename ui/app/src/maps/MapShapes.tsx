import type { MapNodeType } from "@pressroom/bridge";
import type { CSSProperties } from "react";

/** Node box size in map units. A link is a circle of radius URL_R. */
export const NODE_W = 132;
export const NODE_H = 40;

/** A node is never drawn smaller than this many pixels tall on screen. */
export const MIN_NODE_PX = 6;

/**
 * The size multiple of one node: the Node size setting, grown for hubs (up to 1.8 times, at 20
 * links or more), and never so small that it is under MIN_NODE_PX tall on screen at this zoom.
 */
export function nodeScale(base: number, degree: number, zoom: number): number {
  const hub = 1 + 0.8 * Math.min(1, Math.log1p(degree) / Math.log1p(20));
  return Math.max(base * hub, MIN_NODE_PX / (NODE_H * Math.max(zoom, 1e-3)));
}

/** The half-size of a node's box at a size multiple: a link's circle, or the box the others share. */
export function nodeBox(type: MapNodeType, scale = 1) {
  const h = NODE_H * scale;
  return type === "url"
    ? { w: h, h, hw: h / 2, hh: h / 2 }
    : { w: NODE_W * scale, h, hw: (NODE_W * scale) / 2, hh: h / 2 };
}

/** A node's colour, when it is a hex colour the stylesheet can use. */
export const validColor = (c: string) => (/^#[0-9a-f]{3,8}$/i.test(c) ? c : undefined);

/**
 * One node's outline, centred on 0,0. Each kind has its own shape so the kinds read apart
 * without colour: entry a rounded box, note a page, saved item a bookmark ribbon, link a circle,
 * tag a pill, reader item a square box and plan a dashed box.
 */
export function NodeShape({
  type,
  w = NODE_W,
  h = NODE_H,
  stroke,
  dashed = false,
  className,
}: {
  type: MapNodeType;
  w?: number;
  h?: number;
  /** A node's own colour, when it has a valid one. */
  stroke?: string;
  dashed?: boolean;
  className?: string;
}) {
  const hw = w / 2;
  const hh = h / 2;
  // The node's own colour goes in a custom property, so the stylesheet decides the stroke.
  const style = stroke ? ({ "--node-stroke": stroke } as CSSProperties) : undefined;
  // pr-map-k-<type> carries the kind's colour, so the canvas and the legend colour alike.
  const cls = [
    "pr-map-shape",
    `pr-map-k-${type}`,
    dashed || type === "plan" ? "pr-map-dashed" : "",
    className ?? "",
  ]
    .filter(Boolean)
    .join(" ");
  switch (type) {
    case "url":
      return <circle r={hh} style={style} className={cls} />;
    case "tag":
      return <rect x={-hw} y={-hh} width={w} height={h} rx={hh} style={style} className={cls} />;
    case "note":
      return (
        <path
          d={`M${-hw} ${-hh} H${hw - 12} L${hw} ${-hh + 12} V${hh} H${-hw} Z`}
          style={style}
          className={cls}
        />
      );
    case "saved":
      return (
        <path
          d={`M${-hw} ${-hh} H${hw} V${hh} L0 ${hh - 12} L${-hw} ${hh} Z`}
          style={style}
          className={cls}
        />
      );
    case "plan":
      return <rect x={-hw} y={-hh} width={w} height={h} rx={4} style={style} className={cls} />;
    case "reader":
      return <rect x={-hw} y={-hh} width={w} height={h} rx={2} style={style} className={cls} />;
    default:
      return <rect x={-hw} y={-hh} width={w} height={h} rx={10} style={style} className={cls} />;
  }
}
