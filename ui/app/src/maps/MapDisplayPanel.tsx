import { Button, Slider, Switch } from "@pressroom/components";
import { MAP_DISPLAY_RANGE, type MapDisplay } from "./mapDisplay";
import { MAP_WORDS as W } from "./words";

type Numeric = keyof typeof MAP_DISPLAY_RANGE;

/** What a screen reader says for a number: the value with its unit. */
const TEXT: Record<Numeric, (v: number) => string> = {
  nodeSize: (v) => `${v.toFixed(1)} times`,
  textSize: (v) => `${v} pixels`,
  linkWidth: (v) => `${v.toFixed(1)} pixels`,
  linkDistance: (v) => `${v} units`,
  repel: (v) => `${v.toFixed(1)} times`,
  centre: (v) => W.percent(v),
  hideLabelsBelow: (v) => (v === 0 ? "never hidden" : `below ${W.percent(v)} zoom`),
};

const SLIDERS: { key: Numeric; label: string }[] = [
  { key: "nodeSize", label: W.nodeSize },
  { key: "textSize", label: W.textSize },
  { key: "linkWidth", label: W.linkWidth },
  { key: "linkDistance", label: W.linkDistance },
  { key: "repel", label: W.repel },
  { key: "centre", label: W.centre },
  { key: "hideLabelsBelow", label: W.hideLabelsBelow },
];

export interface MapDisplayPanelProps {
  display: MapDisplay;
  onChange(patch: Partial<MapDisplay>): void;
  onReset(): void;
  /** Opens the scope dialog: what discovery scans. */
  onEditScope(): void;
  /** Whether the minimap is showing now (it follows the map's size until the author chooses). */
  minimapShown: boolean;
}

/** The display settings: how nodes, text and links are drawn, and the forces of the layout. */
export function MapDisplayPanel({
  display,
  onChange,
  onReset,
  onEditScope,
  minimapShown,
}: MapDisplayPanelProps) {
  return (
    <div className="pr-map-display">
      <div>
        <Button variant="link" onPress={onEditScope}>
          {W.editScope}
        </Button>
      </div>
      <div className="pr-map-display-toggles">
        <Switch
          label={W.showLabels}
          checked={display.showLabels}
          onChange={(showLabels) => onChange({ showLabels })}
        />
        <Switch
          label={W.showArrows}
          checked={display.showArrows}
          onChange={(showArrows) => onChange({ showArrows })}
        />
        <Switch
          label={W.showTags}
          checked={display.showTags}
          onChange={(showTags) => onChange({ showTags })}
        />
        <Switch
          label={W.tintClusters}
          checked={display.tintClusters}
          onChange={(tintClusters) => onChange({ tintClusters })}
        />
        <Switch
          label={W.showMinimap}
          checked={minimapShown}
          onChange={(on) => onChange({ minimap: on ? "on" : "off" })}
        />
      </div>
      {SLIDERS.map(({ key, label }) => (
        <div key={key} className="pr-map-display-row">
          <span className="pr-map-display-label" aria-hidden="true">
            {label}
          </span>
          <span className="pr-map-display-value" aria-hidden="true">
            {TEXT[key](display[key])}
          </span>
          <div className="pr-map-display-slider">
            <Slider
              label={label}
              value={display[key]}
              {...MAP_DISPLAY_RANGE[key]}
              valueText={TEXT[key](display[key])}
              onChange={(v) => onChange({ [key]: v })}
            />
          </div>
        </div>
      ))}
      <div className="pr-map-display-reset">
        <Button variant="link" onPress={onReset}>
          {W.resetDisplay}
        </Button>
      </div>
    </div>
  );
}
