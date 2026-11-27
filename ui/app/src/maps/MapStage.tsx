import { useState, type RefObject } from "react";
import { MapCanvas, type MapCanvasHandle, type MapCanvasProps } from "./MapCanvas";
import { MapLegend } from "./MapLegend";
import { MapToolbox, type MapToolboxProps } from "./MapToolbox";

export interface MapStageProps extends Omit<MapCanvasProps, "fitSignal"> {
  canvas: RefObject<MapCanvasHandle | null>;
  fitSignal: number;
  /** What the toolbox does; the canvas handle is added here. */
  tools: Omit<MapToolboxProps, "canvas" | "zoom">;
}

/** The canvas with the toolbox floating at the top and the legend at the bottom left. */
export function MapStage({ canvas, tools, ...canvasProps }: MapStageProps) {
  const [zoom, setZoom] = useState(1);
  return (
    <div className="pr-map-stage">
      <MapCanvas ref={canvas} {...canvasProps} onZoomChange={setZoom} />
      <div className="pr-map-toolbox">
        <MapToolbox canvas={canvas} zoom={zoom} {...tools} />
      </div>
      <div className="pr-map-legend-pill">
        <MapLegend />
      </div>
    </div>
  );
}
