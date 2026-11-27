import { Button, Checkbox, Switch } from "@pressroom/components";
import { EDGE_KINDS } from "./mapFocus";
import { isFiltering, NODE_KINDS, toggleKind, type MapFilter } from "./mapFilter";
import { EdgeSwatch, Swatch } from "./MapLegend";
import { MAP_WORDS as W } from "./words";

export interface MapFilterPanelProps {
  filter: MapFilter;
  onChange(patch: Partial<MapFilter>): void;
}

/** What to show: orphans, and each kind of node and edge, with its colour and shape. */
export function MapFilterPanel({ filter, onChange }: MapFilterPanelProps) {
  return (
    <div className="pr-map-display" role="dialog" aria-label={W.filterTitle}>
      <Switch
        label={W.hideOrphans}
        checked={filter.hideOrphans}
        onChange={(hideOrphans) => onChange({ hideOrphans })}
      />
      <fieldset className="pr-map-filter-group">
        <legend>{W.filterNodes}</legend>
        {NODE_KINDS.map((type) => (
          <Checkbox
            key={type}
            checked={!filter.hiddenNodes.includes(type)}
            onChange={(on) => onChange({ hiddenNodes: toggleKind(filter.hiddenNodes, type, on) })}
            label={
              <span className="pr-map-filter-label">
                <Swatch type={type} w={20} h={12} />
                {W.typeNames[type]}
              </span>
            }
          />
        ))}
      </fieldset>
      <fieldset className="pr-map-filter-group">
        <legend>{W.filterEdges}</legend>
        {EDGE_KINDS.map((kind) => (
          <Checkbox
            key={kind}
            checked={!filter.hiddenEdges.includes(kind)}
            onChange={(on) => onChange({ hiddenEdges: toggleKind(filter.hiddenEdges, kind, on) })}
            label={
              <span className="pr-map-filter-label">
                <EdgeSwatch kind={kind} />
                {W.kindNames[kind]}
              </span>
            }
          />
        ))}
      </fieldset>
      <p className="pr-map-help">{W.filterNote}</p>
      <div className="pr-map-display-reset">
        <Button
          variant="link"
          disabled={!isFiltering(filter)}
          onPress={() => onChange({ hideOrphans: false, hiddenNodes: [], hiddenEdges: [] })}
        >
          {W.resetFilter}
        </Button>
      </div>
    </div>
  );
}
