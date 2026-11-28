import type { MapNodeType } from "@pressroom/bridge";
import { NodeShape } from "./MapShapes";

/** A node kind's outline in its colour, small enough to sit before a label. Decorative. */
export function KindGlyph({ type, missing = false }: { type: MapNodeType; missing?: boolean }) {
  return (
    <svg
      className={`pr-map-glyph ${missing ? "pr-map-missing" : ""}`}
      viewBox="-12 -8 24 16"
      width="20"
      height="13"
      aria-hidden="true"
    >
      <NodeShape type={type} w={20} h={12} />
    </svg>
  );
}
