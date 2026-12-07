import { useCallback, useMemo, useRef, useState, type ReactNode, type RefObject } from "react";
import { MapMinimap, type FrameListener } from "./MapMinimap";
import { MapCanvas, type MapCanvasHandle, type MapCanvasProps } from "./MapCanvas";
import { MapLegend } from "./MapLegend";
import { MapToolbox, type MapToolboxProps } from "./MapToolbox";

export interface MapStageProps extends Omit<MapCanvasProps, "fitSignal"> {
  canvas: RefObject<MapCanvasHandle | null>;
  fitSignal: number;
  /** A line over the canvas, such as what to do while a connection is being drawn. */
  banner?: string;
  /** Shown centred over an empty canvas, with its own actions. */
  empty?: ReactNode;
  /** What the toolbox does; the canvas handle is added here. */
  tools: Omit<MapToolboxProps, "canvas" | "zoom">;
}

/** The canvas with the toolbox floating at the top and the legend at the bottom left. */
export function MapStage({ canvas, tools, banner, empty, ...canvasProps }: MapStageProps) {
  const [zoom, setZoom] = useState(1);
  // The minimap follows the view through this listener, so panning never re-renders the stage.
  const listener = useRef<FrameListener | null>(null);
  const register = useCallback(
    (l: FrameListener | null) => {
      listener.current = l;
      const f = l && canvas.current?.frame();
      if (l && f) l(f.view, f.size);
    },
    [canvas],
  );
  const { nodes, display } = canvasProps;
  const miniNodes = useMemo(
    () => nodes.filter((n) => display.showTags || n.type !== "tag"),
    [nodes, display.showTags],
  );
  return (
    <div className="pr-map-stage">
      <MapCanvas
        ref={canvas}
        {...canvasProps}
        onZoomChange={setZoom}
        onFrame={(v, s) => listener.current?.(v, s)}
      />
      {tools.minimapShown && (
        <div className="pr-map-minimap">
          <MapMinimap
            nodes={miniNodes}
            positions={canvasProps.positions}
            register={register}
            onCenter={(p) => canvas.current?.centerAt(p)}
            onHide={() => tools.onDisplay({ minimap: "off" })}
          />
        </div>
      )}
      <div className="pr-map-toolbox">
        <MapToolbox canvas={canvas} zoom={zoom} {...tools} />
      </div>
      {empty && <div className="pr-map-empty">{empty}</div>}
      {banner && (
        <p className="pr-map-banner" role="status">
          {banner}
        </p>
      )}
      <div className="pr-map-legend-pill">
        <MapLegend />
      </div>
    </div>
  );
}
