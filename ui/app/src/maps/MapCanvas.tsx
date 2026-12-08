import type { MapGraphEdge, MapGraphNode } from "@omasiv/bridge";
import {
  forwardRef,
  useEffect,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
  useState,
  type CSSProperties,
  type KeyboardEvent,
  type PointerEvent,
} from "react";
import type { MapDisplay } from "./mapDisplay";
import { NODE_H, NodeShape, nodeBox, nodeScale, validColor } from "./MapShapes";
import { MAP_WORDS as W } from "./words";
import {
  boundsOf,
  centerOn,
  fitView,
  panBy,
  transformOf,
  wheelKind,
  wheelPixels,
  zoomAt,
  zoomFactor,
  type CanvasView,
} from "./viewport";
import { useCanvasView } from "./useCanvasView";
import { componentsOf, coreKeys } from "./packLayout";
import { convexHull } from "./hull";
import { CORE_FIT_ZOOM, MIN_ZOOM } from "./viewport";
import { declutter, degrees, isStub, labelBudget, SELECTED, type LabelBox } from "./labelLayout";
import { nodeLabel } from "./nodeLabel";

import { EDGE_KINDS, edgeId, focusOf, type MapSelection } from "./mapFocus";

export { edgeId, type MapSelection };

type Point = { x: number; y: number };

/** The colours cluster tints take in turn. */
const TINTS = [
  "var(--map-entry)",
  "var(--map-note)",
  "var(--map-saved)",
  "var(--map-tag)",
  "var(--map-plan)",
];

/** A pointer that moves less than this from where it went down is still a click. */
const DRAG_THRESHOLD = 4;

/** Cuts a label to n characters with an ellipsis. */
export function truncate(s: string, n: number): string {
  const chars = [...s.trim()];
  return chars.length > n ? `${chars.slice(0, n - 1).join("")}…` : chars.join("");
}

/** The canvas size assumed before it has been measured (and where nothing is laid out). */
const FALLBACK_SIZE = { width: 800, height: 600 };
/** One step of the zoom buttons. */
const ZOOM_STEP = 1.25;

/** What the toolbox can ask of the canvas. */
export interface MapCanvasHandle {
  zoomIn(): void;
  zoomOut(): void;
  /** Eases to a fit of the whole graph, and keeps it fitted as the window resizes. */
  fit(): void;
  /** Eases to 100%: nodes and text at their own size, around the middle of the canvas. */
  actualSize(): void;
  /** Eases to a node at a readable zoom (100% at least), so it sits in the middle. */
  focusOn(key: string): void;
  /** Eases so a node is in the middle, one step in from the map's fit zoom (never past 100%). */
  centerOnNode(key: string): void;
  /** Pans, at once, so a map point is in the middle (the minimap drags this). */
  centerAt(p: { x: number; y: number }): void;
  /** The view and canvas size now. */
  frame(): { view: CanvasView; size: { width: number; height: number } };
}

/** The zoom a jump to a node settles at, at least. */
export const JUMP_ZOOM = 1;

/** Labels are never drawn smaller than this on screen, so zoomed-out text stays legible. */
export const MIN_LABEL_PX = 10;
/** Below this zoom, labels are cut short so more of them fit. */
const SHORT_LABEL_ZOOM = 0.6;
const SHORT_LABEL_CHARS = 14;

/** Where the segment from `from` toward `to` leaves the box around `from`. */
function boundary(from: Point, to: Point, hw: number, hh: number): Point {
  const dx = to.x - from.x;
  const dy = to.y - from.y;
  if (dx === 0 && dy === 0) return from;
  const t = Math.min(
    dx !== 0 ? hw / Math.abs(dx) : Infinity,
    dy !== 0 ? hh / Math.abs(dy) : Infinity,
  );
  return { x: from.x + dx * t, y: from.y + dy * t };
}

export interface MapCanvasProps {
  nodes: MapGraphNode[];
  edges: MapGraphEdge[];
  /** Where each node is drawn, in map units. */
  positions: Record<string, Point>;
  selection: MapSelection | null;
  onSelect(selection: MapSelection | null): void;
  /** Reports pan and zoom the author made (not the first fit). */
  onViewChange?(view: CanvasView): void;
  /** Reports where a node is dragged to, in map units, as the pointer moves. */
  onMoveNode?(key: string, x: number, y: number): void;
  /** The node a connection starts from, marked while the author picks the other end. */
  connectFrom?: string | null;
  /** How the map is drawn: node and text size, link thickness, labels, arrows, tags. */
  display: MapDisplay;
  /** Fits the graph in view again each time this changes (a new layout was made). */
  fitSignal?: number;
  /** Reports the zoom (1 is 100%) once the view has settled. */
  onZoomChange?(zoom: number): void;
  /** Nodes a search found: they stand out and every other node and edge steps back. */
  highlight?: Set<string> | null;
  /** Told the view a frame at a time as it moves (for the minimap), with no React render. */
  onFrame?(view: CanvasView, size: { width: number; height: number }): void;
}

/**
 * Pan, zoom and node-drag canvas of a map. It draws the nodes and edges and reports gestures.
 * On open it fits the whole graph in view, and keeps it fitted as the window resizes until the
 * author pans or zooms.
 */
export const MapCanvas = forwardRef<MapCanvasHandle, MapCanvasProps>(function MapCanvas(
  {
    nodes,
    edges,
    positions,
    selection,
    onSelect,
    onViewChange,
    onMoveNode,
    connectFrom,
    display,
    fitSignal = 0,
    onZoomChange,
    highlight = null,
    onFrame,
  },
  handle,
) {
  /** Set by the author's own pan or zoom, so the view is reported only for those. */
  const moved = useRef(false);
  // The view lives outside React state while it changes; React hears of it once it is still.
  const cv = useCanvasView(
    (v) => {
      onZoomChange?.(v.zoom);
      if (!moved.current) return;
      moved.current = false;
      onViewChange?.(v);
    },
    (v) => onFrame?.(v, sizeRef.current ?? FALLBACK_SIZE),
  );
  const { view, viewRef } = cv;
  const svgRef = useRef<SVGSVGElement>(null);
  const sizeRef = useRef<{ width: number; height: number } | null>(null);
  /** The view follows the graph (fit on open and on resize) until the author moves it. */
  const autoFit = useRef(true);
  const latest = useRef({ nodes, positions, display, edges });
  latest.current = { nodes, positions, display, edges };
  const drag = useRef<{ x: number; y: number; sx: number; sy: number } | null>(null);
  /** A node being dragged: its key, where the pointer went down, and where the node was. */
  const nodeDrag = useRef<{ key: string; sx: number; sy: number; ox: number; oy: number } | null>(
    null,
  );
  /** Set when the current pointer gesture has moved past the threshold: it is not a click. */
  const dragged = useRef(false);

  const visible = (n: MapGraphNode) => display.showTags || n.type !== "tag";
  const byKey = new Map(nodes.map((n) => [n.key, n]));
  const titleOf = (key: string) => byKey.get(key)?.title ?? key;

  /** Fits every shown node in the canvas as it is now measured (or a default size before). */
  const lastFit = useRef<{ view: CanvasView; all: boolean } | null>(null);
  /**
   * Frames the core cluster (the largest group of linked nodes, at no less than CORE_FIT_ZOOM), or
   * with `all` every node. Far-off small groups and orphans are left out of the core fit.
   */
  const fitOf = (all = false) => {
    const { nodes: ns, positions: ps, display: d, edges: es } = latest.current;
    const shown = ns.filter((n) => ps[n.key] && (d.showTags || n.type !== "tag"));
    const keys = new Set(
      all
        ? shown.map((n) => n.key)
        : coreKeys(
            shown.map((n) => n.key),
            es.filter((e) => !e.vanished),
          ),
    );
    const pts: Point[] = [];
    let hw = 0;
    let hh = 0;
    for (const n of shown) {
      if (!keys.has(n.key)) continue;
      // Hubs are drawn up to 1.8 times the size.
      const b = nodeBox(n.type, d.nodeSize * 1.8);
      pts.push(ps[n.key]!);
      hw = Math.max(hw, b.hw);
      // A link's label sits below its circle.
      hh = Math.max(hh, n.type === "url" ? b.hh + d.textSize * 1.4 : b.hh);
    }
    const v = fitView(
      boundsOf(pts, hw, hh),
      sizeRef.current ?? FALLBACK_SIZE,
      60,
      all ? MIN_ZOOM : CORE_FIT_ZOOM,
    );
    return { view: v, all: all || keys.size === shown.length };
  };
  const fit = (ease = false, all = false) => {
    const f = fitOf(all);
    lastFit.current = f;
    if (ease) cv.animateTo(f.view);
    else cv.jump(f.view);
  };

  // The canvas is measured before the first paint, so the graph opens fitted, centred and whole;
  // a resize keeps it that way until the author moves the view.
  useLayoutEffect(() => {
    const el = svgRef.current;
    if (!el) return;
    const measure = () => {
      const r = el.getBoundingClientRect();
      if (r.width > 0 && r.height > 0) sizeRef.current = { width: r.width, height: r.height };
    };
    measure();
    fit();
    if (typeof ResizeObserver === "undefined") return;
    const watch = new ResizeObserver(() => {
      measure();
      if (autoFit.current) fit();
    });
    watch.observe(el);
    return () => watch.disconnect();
    // Measures once; later fits read the latest nodes, positions and display from a ref.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // A new layout (the forces settled, or Re-arrange) fits the graph again.
  const lastSignal = useRef(fitSignal);
  useEffect(() => {
    if (lastSignal.current === fitSignal) return;
    lastSignal.current = fitSignal;
    autoFit.current = true;
    fit(true);
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [fitSignal]);

  /** Eases to a zoom about the middle of the canvas (a button, not the pointer). */
  const zoomTo = (next: (v: CanvasView) => CanvasView) => {
    autoFit.current = false;
    moved.current = true;
    cv.animateTo(next(viewRef.current));
  };
  const middle = () => {
    const s = sizeRef.current ?? FALLBACK_SIZE;
    return { x: s.width / 2, y: s.height / 2 };
  };
  /** Eases so a node is in the middle, at the zoom `zoomFor` gives (asked only if the node exists). */
  const glideTo = (key: string, zoomFor: () => number) => {
    const p = latest.current.positions[key];
    if (!p) return;
    autoFit.current = false;
    moved.current = true;
    cv.animateTo(centerOn(p, sizeRef.current ?? FALLBACK_SIZE, zoomFor()));
  };
  useImperativeHandle(handle, () => ({
    zoomIn: () => zoomTo((v) => zoomAt(v, middle(), ZOOM_STEP)),
    zoomOut: () => zoomTo((v) => zoomAt(v, middle(), 1 / ZOOM_STEP)),
    actualSize: () => zoomTo((v) => zoomAt(v, middle(), 1 / v.zoom)),
    centerAt: (p) => {
      autoFit.current = false;
      moved.current = true;
      cv.stop();
      cv.live(centerOn(p, sizeRef.current ?? FALLBACK_SIZE, viewRef.current.zoom));
    },
    frame: () => ({ view: viewRef.current, size: sizeRef.current ?? FALLBACK_SIZE }),
    focusOn: (key) => glideTo(key, () => Math.max(viewRef.current.zoom, JUMP_ZOOM)),
    centerOnNode: (key) =>
      // A step in from the fit, never past 100%.
      glideTo(key, () => Math.min(JUMP_ZOOM, fitOf().view.zoom * 1.5)),
    // Fit frames the core cluster; pressed again while there, it shows everything.
    fit: () => {
      const last = lastFit.current;
      const v = viewRef.current;
      const there =
        last &&
        !last.all &&
        Math.abs(v.zoom - last.view.zoom) < 0.02 * last.view.zoom &&
        Math.abs(v.x - last.view.x) < 4 &&
        Math.abs(v.y - last.view.y) < 4;
      autoFit.current = !there;
      fit(true, !!there);
    },
    // zoomBy and fit only read refs and set state.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }));

  // A mouse wheel and a trackpad pinch (a wheel with ctrlKey) zoom exponentially about the
  // pointer; a two-finger scroll pans. Each writes the transform on the next frame, with no React
  // render. React attaches wheel listeners as passive, so this one is added directly to keep
  // the page from scrolling under the canvas.
  useEffect(() => {
    const el = svgRef.current;
    if (!el) return;
    const onWheel = (e: WheelEvent) => {
      e.preventDefault();
      const kind = wheelKind(e);
      moved.current = true;
      autoFit.current = false;
      cv.stop();
      if (kind === "scroll") {
        cv.live(panBy(viewRef.current, -e.deltaX, -e.deltaY));
        return;
      }
      const r = el.getBoundingClientRect();
      const p = { x: e.clientX - r.left, y: e.clientY - r.top };
      cv.live(zoomAt(viewRef.current, p, zoomFactor(kind, wheelPixels(e))));
    };
    el.addEventListener("wheel", onWheel, { passive: false });
    return () => el.removeEventListener("wheel", onWheel);
    // cv's methods are stable.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, []);

  // Panning starts on the background at once. The pointer is captured only once the gesture is
  // a drag, so a plain click still reaches the background and clears the selection.
  const onPointerDown = (e: PointerEvent<SVGSVGElement>) => {
    if (!(e.target as Element).hasAttribute("data-bg")) return;
    drag.current = { x: e.clientX, y: e.clientY, sx: e.clientX, sy: e.clientY };
    dragged.current = false;
  };
  // A node press starts a drag only if the canvas can move nodes; either way it is not a pan.
  const onNodePointerDown = (e: PointerEvent<SVGGElement>, key: string, at: Point) => {
    e.stopPropagation();
    dragged.current = false;
    if (!onMoveNode) return;
    nodeDrag.current = { key, sx: e.clientX, sy: e.clientY, ox: at.x, oy: at.y };
  };
  const onPointerMove = (e: PointerEvent<SVGSVGElement>) => {
    const nd = nodeDrag.current;
    if (nd) {
      if (
        !dragged.current &&
        Math.abs(e.clientX - nd.sx) + Math.abs(e.clientY - nd.sy) > DRAG_THRESHOLD
      ) {
        dragged.current = true;
        try {
          e.currentTarget.setPointerCapture(e.pointerId);
        } catch {
          // Not every host supports capture; the node follows while the pointer stays over the canvas.
        }
      }
      if (dragged.current) {
        autoFit.current = false;
        onMoveNode?.(
          nd.key,
          nd.ox + (e.clientX - nd.sx) / viewRef.current.zoom,
          nd.oy + (e.clientY - nd.sy) / viewRef.current.zoom,
        );
      }
      return;
    }
    const d = drag.current;
    if (!d) return;
    const dx = e.clientX - d.x;
    const dy = e.clientY - d.y;
    if (
      !dragged.current &&
      Math.abs(e.clientX - d.sx) + Math.abs(e.clientY - d.sy) > DRAG_THRESHOLD
    ) {
      dragged.current = true;
      try {
        e.currentTarget.setPointerCapture(e.pointerId);
      } catch {
        // Not every host supports capture; the pan still works while the pointer stays over the canvas.
      }
    }
    d.x = e.clientX;
    d.y = e.clientY;
    if (dragged.current && (dx || dy)) {
      moved.current = true;
      autoFit.current = false;
      cv.stop();
      cv.live(panBy(viewRef.current, dx, dy));
    }
  };
  const endDrag = () => {
    drag.current = null;
    nodeDrag.current = null;
  };
  const onBackgroundClick = () => {
    if (dragged.current) return;
    onSelect(null);
  };
  const onNodeClick = (sel: MapSelection) => {
    if (!dragged.current) onSelect(sel);
  };

  const activate = (e: KeyboardEvent, sel: MapSelection) => {
    if (e.key === "Enter" || e.key === " ") {
      e.preventDefault();
      onSelect(sel);
    }
  };

  // A soft shape behind each group of two or more linked nodes: the hull of its nodes, grown by a
  // round stroke. Each group takes the next colour of the kinds' palette.
  const tints = display.tintClusters
    ? componentsOf(
        nodes.filter((n) => positions[n.key] && visible(n)).map((n) => n.key),
        edges.filter((e) => !e.vanished),
      )
        .filter((c) => c.length > 1)
        .map((c, i) => ({
          key: c[0]!,
          points: convexHull(c.map((k) => positions[k]!))
            .map((p) => `${p.x},${p.y}`)
            .join(" "),
          colour: TINTS[i % TINTS.length]!,
          pad: NODE_H * display.nodeSize * 1.2,
        }))
    : [];

  const idBase = "pr-map-arrow";
  const focus = focusOf(selection, edges);
  const [hover, setHover] = useState<string | null>(null);
  const showLabels = display.showLabels && view.zoom >= display.hideLabelsBelow;
  // Text is at least MIN_LABEL_PX on screen, and grows with the zoom above that.
  const fontPx = Math.max(display.textSize, MIN_LABEL_PX / view.zoom);
  const labelChars = view.zoom < SHORT_LABEL_ZOOM ? SHORT_LABEL_CHARS : 60;
  // Which labels have room: hubs and the selection's neighbourhood first, a label dropped only
  // where it would cover one already kept. Worked out from the committed view, so a wheel event
  // does not redo it.
  const deg = degrees(edges);
  /** A node's size multiple: the setting, grown for hubs, floored so it never shrinks to a dot. */
  const scaleOf = (n: MapGraphNode) => nodeScale(display.nodeSize, deg.get(n.key) ?? 0, view.zoom);
  // What each label says, cut to fit: a derived name, never a bare id, and none that would be a
  // stub of a few letters and an ellipsis.
  const texts = new Map<string, string>();
  const shown = (() => {
    if (!showLabels) return new Set<string>();
    const boxes: LabelBox[] = [];
    for (const n of nodes) {
      const p = positions[n.key];
      if (!p || !visible(n)) continue;
      const b = nodeBox(n.type, scaleOf(n));
      const room = Math.max(6, Math.floor((b.w - 16) / (fontPx * 0.56)));
      const text = truncate(nodeLabel(n), Math.min(labelChars, room));
      if (isStub(text)) continue;
      texts.set(n.key, text);
      boxes.push({
        key: n.key,
        x: p.x * view.zoom + view.x,
        y: (p.y + (n.type === "url" ? b.hh + fontPx * 1.2 : 0)) * view.zoom + view.y,
        w: [...text].length * fontPx * 0.56 * view.zoom,
        h: fontPx * 1.2 * view.zoom,
        priority:
          (focus?.nodes.has(n.key) || highlight?.has(n.key) ? SELECTED : 0) +
          (selection?.kind === "node" && selection.key === n.key ? SELECTED : 0) +
          (deg.get(n.key) ?? 0),
      });
    }
    // Few labels when zoomed out (the selection's always among them), more as it opens up.
    return declutter(boxes, 2, labelBudget(view.zoom));
  })();

  return (
    <svg
      ref={svgRef}
      className="pr-map-canvas"
      role="group"
      aria-label={W.canvasLabel}
      style={{ "--link-w": display.linkWidth } as CSSProperties}
      onPointerDown={onPointerDown}
      onPointerMove={onPointerMove}
      onPointerUp={endDrag}
      onPointerCancel={endDrag}
    >
      <defs>
        {EDGE_KINDS.map((kind) => (
          <marker
            key={kind}
            id={`${idBase}-${kind}`}
            viewBox="0 0 10 10"
            refX="9"
            refY="5"
            markerWidth="5"
            markerHeight="5"
            orient="auto-start-reverse"
          >
            <path d="M0 0 L10 5 L0 10 Z" className={`pr-map-arrowhead pr-map-arrow-${kind}`} />
          </marker>
        ))}
      </defs>
      <rect
        data-bg=""
        x={0}
        y={0}
        width="100%"
        height="100%"
        fill="transparent"
        onClick={onBackgroundClick}
      />
      <g ref={cv.worldRef} transform={transformOf(viewRef.current)}>
        {tints.map((t) => (
          <polygon
            key={t.key}
            data-tint=""
            className="pr-map-tint"
            points={t.points}
            style={{ "--kind": t.colour, strokeWidth: t.pad * 2 } as CSSProperties}
          />
        ))}
        {edges.map((e) => {
          const a = positions[e.from];
          const b = positions[e.to];
          const fa = byKey.get(e.from);
          const fb = byKey.get(e.to);
          if (!a || !b || !fa || !fb || !visible(fa) || !visible(fb)) return null;
          const sa = nodeBox(fa.type, scaleOf(fa));
          const sb = nodeBox(fb.type, scaleOf(fb));
          const p1 = boundary(a, b, sa.hw, sa.hh);
          const p2 = boundary(b, a, sb.hw, sb.hh);
          const id = edgeId(e);
          const selected = selection?.kind === "edge" && selection.id === id;
          const name = `${W.kindNames[e.kind]}: ${titleOf(e.from)} to ${titleOf(e.to)}`;
          const cls = [
            "pr-map-edge",
            `pr-map-edge-${e.kind}`,
            e.manual ? "pr-map-edge-manual" : "",
            e.vanished ? "pr-map-edge-vanished" : "",
            selected ? "pr-map-selected" : "",
            (
              highlight
                ? !(highlight.has(e.from) && highlight.has(e.to))
                : focus && !focus.edges.has(id)
            )
              ? "pr-map-dim"
              : "",
          ]
            .filter(Boolean)
            .join(" ");
          return (
            <g
              key={id}
              role="button"
              tabIndex={0}
              aria-label={name}
              aria-pressed={selected}
              data-edge={e.kind}
              className={cls}
              onClick={() => onSelect({ kind: "edge", id })}
              onKeyDown={(ev) => activate(ev, { kind: "edge", id })}
            >
              <line x1={p1.x} y1={p1.y} x2={p2.x} y2={p2.y} className="pr-map-edge-hit" />
              <line
                x1={p1.x}
                y1={p1.y}
                x2={p2.x}
                y2={p2.y}
                className="pr-map-edge-line"
                markerEnd={display.showArrows ? `url(#${idBase}-${e.kind})` : undefined}
              />
            </g>
          );
        })}
        {nodes.map((n) => {
          const p = positions[n.key];
          if (!p || !visible(n)) return null;
          const selected = selection?.kind === "node" && selection.key === n.key;
          const dashed = n.missing;
          const box = nodeBox(n.type, scaleOf(n));
          const { hh } = box;
          const hovered = hover === n.key;
          // The hovered node says its whole label; the others as much as they have room for.
          const text = hovered ? nodeLabel(n) : (texts.get(n.key) ?? "");
          const textStyle = { fontSize: fontPx } as CSSProperties;
          const labelCls = [
            "pr-map-label",
            shown.has(n.key) || hovered ? "" : "pr-map-label-off",
            hovered ? "pr-map-label-hover" : "",
          ]
            .filter(Boolean)
            .join(" ");
          const cls = [
            "pr-map-node",
            `pr-map-node-${n.type}`,
            n.missing ? "pr-map-missing" : "",
            selected ? "pr-map-selected" : "",
            (highlight ? !highlight.has(n.key) && !selected : focus && !focus.nodes.has(n.key))
              ? "pr-map-dim"
              : "",
            highlight?.has(n.key) ? "pr-map-match" : "",
            connectFrom === n.key ? "pr-map-connect-from" : "",
            connectFrom && connectFrom !== n.key ? "pr-map-connect-target" : "",
          ]
            .filter(Boolean)
            .join(" ");
          const label = `${W.typeNames[n.type]}: ${n.title}${n.missing ? `, ${W.missingNode}` : ""}`;
          return (
            <g
              key={n.key}
              role="button"
              tabIndex={0}
              aria-label={label}
              aria-pressed={selected}
              data-type={n.type}
              transform={`translate(${p.x} ${p.y})`}
              className={cls}
              onPointerEnter={() => setHover(n.key)}
              onPointerLeave={() => setHover((h) => (h === n.key ? null : h))}
              onPointerDown={(ev) => onNodePointerDown(ev, n.key, p)}
              onClick={() => onNodeClick({ kind: "node", key: n.key })}
              onKeyDown={(ev) => activate(ev, { kind: "node", key: n.key })}
            >
              <NodeShape
                type={n.type}
                w={box.w}
                h={box.h}
                stroke={validColor(n.color)}
                dashed={dashed}
              />
              {showLabels &&
                (n.type === "url" ? (
                  <text
                    y={hh + fontPx * 1.2}
                    style={textStyle}
                    className={labelCls}
                    textAnchor="middle"
                  >
                    {text}
                  </text>
                ) : (
                  <text dy="0.35em" style={textStyle} className={labelCls} textAnchor="middle">
                    {text}
                  </text>
                ))}
              {n.missing && showLabels && (
                <text
                  y={-hh - 6}
                  style={{ fontSize: Math.max(9, fontPx * 0.75) } as CSSProperties}
                  className="pr-map-missing-label"
                  textAnchor="middle"
                >
                  {W.missingNode}
                </text>
              )}
            </g>
          );
        })}
      </g>
    </svg>
  );
});
