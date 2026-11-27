import { ExpandPill } from "@pressroom/components";
import type { MapNodeType } from "@pressroom/bridge";
import { EDGE_KINDS } from "./mapFocus";
import { NodeShape } from "./MapShapes";
import { MAP_WORDS as W } from "./words";

const KINDS: (keyof typeof W.legend)[] = ["entry", "note", "saved", "url", "tag", "plan"];

/** One node kind's swatch: its shape in its colour. */
export function Swatch({
  type,
  w,
  h,
  missing,
}: {
  type: MapNodeType;
  w: number;
  h: number;
  missing?: boolean;
}) {
  return (
    <svg
      width={w + 4}
      height={h + 4}
      viewBox={`${-(w + 4) / 2} ${-(h + 4) / 2} ${w + 4} ${h + 4}`}
      className={missing ? "pr-map-missing" : undefined}
      aria-hidden="true"
    >
      <NodeShape type={type} w={w} h={h} dashed={missing} />
    </svg>
  );
}

/** An edge kind's line sample: its colour and dash. */
export function EdgeSwatch({ kind }: { kind: (typeof EDGE_KINDS)[number] }) {
  return (
    <svg width={28} height={18} viewBox="-14 -9 28 18" aria-hidden="true">
      <g className={`pr-map-edge pr-map-edge-${kind}`}>
        <line x1={-12} y1={0} x2={12} y2={0} className="pr-map-edge-line" />
      </g>
    </svg>
  );
}

/**
 * The legend as a floating pill over the canvas: a row of the kinds' swatches, and on hover (or
 * pinned open) every kind and edge with its name. The same shapes and colours as the canvas.
 */
export function MapLegend() {
  return (
    <ExpandPill
      label={W.legendTitle}
      summary={
        <span className="pr-map-legend-row">
          {KINDS.map((type) => (
            <Swatch key={type} type={type} w={16} h={10} />
          ))}
        </span>
      }
    >
      <ul className="pr-map-legend">
        {KINDS.map((type) => (
          <li key={type}>
            <Swatch type={type} w={24} h={14} />
            <span>{W.legend[type]}</span>
          </li>
        ))}
        <li>
          <Swatch type="entry" w={24} h={14} missing />
          <span>{W.legendMissing}</span>
        </li>
        {EDGE_KINDS.map((kind) => (
          <li key={kind}>
            <svg width={28} height={18} viewBox="-14 -9 28 18" aria-hidden="true">
              <g className={`pr-map-edge pr-map-edge-${kind}`}>
                <line x1={-12} y1={0} x2={12} y2={0} className="pr-map-edge-line" />
              </g>
            </svg>
            <span>{W.edgeLegend[kind]}</span>
          </li>
        ))}
      </ul>
    </ExpandPill>
  );
}
