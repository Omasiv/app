import type { RefObject } from "react";
import { MapCanvas, type MapCanvasHandle, type MapCanvasProps } from "./MapCanvas";
import { MapLegend } from "./MapLegend";
import { MapToolbox, type MapToolboxProps } from "./MapToolbox";

export interface MapStageProps extends Omit<MapCanvasProps, "fitSignal"> {
  canvas: RefObject<MapCanvasHandle | null>;
  fitSignal: number;
  /** What the toolbox does; the canvas handle is added here. */
  tools: Omit<MapToolboxProps, "canvas">;
}

/** The canvas with the toolbox floating at the top and the legend at the bottom left. */
export function MapStage({ canvas, tools, ...canvasProps }: MapStageProps) {
  return (
    <div className="pr-map-stage">
      <MapCanvas ref={canvas} {...canvasProps} />
      <div className="pr-map-toolbox">
        <MapToolbox canvas={canvas} {...tools} />
      </div>
      <div className="pr-map-legend-pill">
        <MapLegend />
      </div>
    </div>
  );
}
